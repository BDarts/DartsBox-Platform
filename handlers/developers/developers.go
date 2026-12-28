package developers

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/organizations"
	"app/models"
)

var slugInvalid = regexp.MustCompile(`[^a-z0-9-]+`)

type CreateOrganizationInput struct {
	Name string `json:"name"`
}

func (f *CreateOrganizationInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(80)))
}

type CreateApplicationInput struct {
	OrganizationID int64    `json:"organization_id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	WebsiteURL     string   `json:"website_url"`
	PrivacyURL     string   `json:"privacy_url"`
	ContactEmail   string   `json:"contact_email"`
	ClientType     string   `json:"client_type"`
	RedirectURIs   []string `json:"redirect_uris"`
	Scopes         []string `json:"scopes"`
}

type UpdateMembershipInput struct {
	OrganizationID int64  `json:"organization_id"`
	UserID         int64  `json:"user_id"`
	Role           string `json:"role"`
}

func (f *UpdateMembershipInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrganizationID, rule.Required, rule.Min(1)),
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.Role, rule.Required, rule.In("admin", "developer", "viewer")),
	)
}

type TransferOwnershipInput struct {
	OrganizationID int64 `json:"organization_id"`
	UserID         int64 `json:"user_id"`
}

type MemberTargetInput struct {
	OrganizationID int64 `json:"organization_id"`
	UserID         int64 `json:"user_id"`
}

func (f *MemberTargetInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrganizationID, rule.Required, rule.Min(1)),
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
	)
}

func (f *TransferOwnershipInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrganizationID, rule.Required, rule.Min(1)),
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
	)
}

func (f *CreateApplicationInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrganizationID, rule.Required, rule.Min(1)),
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&f.Description, rule.Required, rule.Max(2000)),
		rule.Field(&f.WebsiteURL, rule.Required, rule.URL),
		rule.Field(&f.PrivacyURL, rule.Required, rule.URL),
		rule.Field(&f.ContactEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.ClientType, rule.Required, rule.In("web")),
		rule.Field(&f.RedirectURIs, rule.Required, rule.Min(1), rule.Max(10)),
		rule.Field(&f.Scopes, rule.Max(16)),
	)
}

type appDraftResponse struct {
	Application models.Application               `json:"application"`
	Redirects   []models.ApplicationRedirectURI  `json:"redirect_uris"`
	Scopes      []models.ApplicationScopeRequest `json:"scope_requests"`
}

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	memberships, err := model.Query[models.OrganizationMembership]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	orgs := make([]map[string]any, 0, len(memberships))
	for _, membership := range memberships {
		organization, err := model.Find[models.Organization](r, membership.OrganizationID)
		if err != nil {
			continue
		}
		apps, err := model.Query[models.Application]().WhereEq("organization_id", organization.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		orgs = append(orgs, map[string]any{"organization": organization, "role": membership.Role, "applications": apps})
	}
	return inertia.Render("Developers/Organizations", inertia.Props{"organizations": orgs})
}

func CreateOrganization(r *web.Request) *web.Response {
	input, err := r.Validate[CreateOrganizationInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	slug := makeSlug(input.Name)
	if slug == "" {
		return web.JSON(map[string]string{"error": "Organization name needs letters or numbers."}).WithStatus(422)
	}
	var organization models.Organization
	err = db.Transaction(r, func(ctx context.Context) error {
		organization = models.Organization{Name: strings.TrimSpace(input.Name), Slug: slug, Status: "active"}
		if err := model.Create(ctx, &organization); err != nil {
			return err
		}
		membership := models.OrganizationMembership{OrganizationID: organization.ID, UserID: user.ID, Role: "owner"}
		return model.Create(ctx, &membership)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "organization.created", "organization", organization.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func CreateApplication(r *web.Request) *web.Response {
	input, err := r.Validate[CreateApplicationInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, input.OrganizationID, user.ID)
	if err != nil {
		return web.Abort(404)
	}
	if !organizations.CanCreateApplication(role) {
		return web.Abort(403)
	}
	redirects, err := validateRedirectURIs(input.RedirectURIs)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(422)
	}
	requestedScopes, err := validateScopes(input.Scopes)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(422)
	}
	var application models.Application
	err = db.Transaction(r, func(ctx context.Context) error {
		application = models.Application{
			OrganizationID: input.OrganizationID, Name: strings.TrimSpace(input.Name), Description: strings.TrimSpace(input.Description),
			WebsiteURL: input.WebsiteURL, PrivacyURL: input.PrivacyURL, ContactEmail: strings.TrimSpace(input.ContactEmail),
			ClientType: input.ClientType, Status: "draft",
		}
		if err := model.Create(ctx, &application); err != nil {
			return err
		}
		for _, uri := range redirects {
			redirect := models.ApplicationRedirectURI{ApplicationID: application.ID, URI: uri}
			if err := model.Create(ctx, &redirect); err != nil {
				return err
			}
		}
		for _, scope := range requestedScopes {
			request := models.ApplicationScopeRequest{ApplicationID: application.ID, Scope: scope, Status: "requested"}
			if err := model.Create(ctx, &request); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "application.draft_created", "application", application.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func SubmitApplication(r *web.Request) *web.Response {
	applicationID, err := r.Validate[struct {
		ApplicationID int64 `json:"application_id"`
	}]()
	if err != nil || applicationID.ApplicationID < 1 {
		return web.Abort(404)
	}
	application, err := model.Find[models.Application](r, applicationID.ApplicationID)
	if err != nil {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, application.OrganizationID, user.ID)
	if err != nil {
		return web.Abort(404)
	}
	if !organizations.CanCreateApplication(role) || application.Status != "draft" {
		return web.Abort(403)
	}
	if err := model.Update(r, &application, db.Values{"status": "pending_review"}); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "application.submitted", "application", application.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func UpdateMembership(r *web.Request) *web.Response {
	input, err := r.Validate[UpdateMembershipInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, input.OrganizationID, user.ID)
	if err != nil || !organizations.CanManageMembers(role) {
		return web.Abort(404)
	}
	membership, err := model.Query[models.OrganizationMembership]().WhereEq("organization_id", input.OrganizationID).WhereEq("user_id", input.UserID).First(r)
	if err != nil || membership.Role == "owner" {
		return web.Abort(404)
	}
	if err := model.Update(r, &membership, db.Values{"role": input.Role}); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "organization.member_role_changed", "organization_membership", membership.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func TransferOwnership(r *web.Request) *web.Response {
	input, err := r.Validate[TransferOwnershipInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, input.OrganizationID, user.ID)
	if err != nil || !organizations.CanTransferOwnership(role) || user.ID == input.UserID {
		return web.Abort(404)
	}
	var currentOwner, newOwner models.OrganizationMembership
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		currentOwner, err = model.Query[models.OrganizationMembership]().WhereEq("organization_id", input.OrganizationID).WhereEq("user_id", user.ID).First(ctx)
		if err != nil || currentOwner.Role != "owner" {
			return fmt.Errorf("current organization owner was not found")
		}
		newOwner, err = model.Query[models.OrganizationMembership]().WhereEq("organization_id", input.OrganizationID).WhereEq("user_id", input.UserID).First(ctx)
		if err != nil {
			return fmt.Errorf("new organization owner must already be a member")
		}
		if err := model.Update(ctx, &currentOwner, db.Values{"role": "admin"}); err != nil {
			return err
		}
		return model.Update(ctx, &newOwner, db.Values{"role": "owner"})
	})
	if err != nil {
		return web.Abort(422)
	}
	if err := audit.Record(r, &user.ID, "organization.ownership_transferred", "organization", input.OrganizationID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func RemoveMembership(r *web.Request) *web.Response {
	input, err := r.Validate[MemberTargetInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, input.OrganizationID, user.ID)
	if err != nil || !organizations.CanManageMembers(role) || input.UserID == user.ID {
		return web.Abort(404)
	}
	membership, err := model.Query[models.OrganizationMembership]().WhereEq("organization_id", input.OrganizationID).WhereEq("user_id", input.UserID).First(r)
	if err != nil || membership.Role == "owner" {
		return web.Abort(404)
	}
	if err := model.Delete(r, &membership); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "organization.member_removed", "organization_membership", membership.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func DeleteApplication(r *web.Request) *web.Response {
	input, err := r.Validate[struct {
		ApplicationID  int64 `json:"application_id"`
		OrganizationID int64 `json:"organization_id"`
	}]()
	if err != nil || input.ApplicationID < 1 || input.OrganizationID < 1 {
		return web.Abort(404)
	}
	application, err := model.Find[models.Application](r, input.ApplicationID)
	if err != nil || application.OrganizationID != input.OrganizationID || (application.Status != "draft" && application.Status != "rejected") {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	role, err := membershipRole(r, input.OrganizationID, user.ID)
	if err != nil || (role != "owner" && role != "admin") {
		return web.Abort(404)
	}
	if err := model.Delete(r, &application); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "application.deleted", "application", application.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func membershipRole(ctx context.Context, organizationID, userID int64) (string, error) {
	membership, err := model.Query[models.OrganizationMembership]().WhereEq("organization_id", organizationID).WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return "", err
	}
	return membership.Role, nil
}

func makeSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = slugInvalid.ReplaceAllString(slug, "-")
	return strings.Trim(slug, "-")
}

func validateRedirectURIs(values []string) ([]string, error) {
	if len(values) == 0 || len(values) > 10 {
		return nil, fmt.Errorf("Provide between one and ten redirect URLs.")
	}
	seen := map[string]struct{}{}
	for _, raw := range values {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" {
			return nil, fmt.Errorf("Redirect URLs must be absolute HTTPS URLs without user information or fragments.")
		}
		if _, duplicate := seen[raw]; duplicate {
			return nil, fmt.Errorf("Redirect URLs must be unique.")
		}
		seen[raw] = struct{}{}
	}
	return values, nil
}

func validateScopes(values []string) ([]string, error) {
	allowed := map[string]struct{}{
		"dartsbox.identity.read": {}, "dartsbox.profile.read": {},
		"dartsbox.preferences.read": {}, "dartsbox.organizations.read": {},
	}
	seen := map[string]struct{}{}
	for _, value := range values {
		if _, ok := allowed[value]; !ok {
			return nil, fmt.Errorf("The requested scope %q is not available for review.", value)
		}
		if _, duplicate := seen[value]; duplicate {
			return nil, fmt.Errorf("Requested scopes must be unique.")
		}
		seen[value] = struct{}{}
	}
	return values, nil
}
