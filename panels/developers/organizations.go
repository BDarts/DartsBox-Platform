package developers

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type OrganizationSummary struct {
	Organization models.Organization  `json:"organization"`
	Role         string               `json:"role"`
	Applications []models.Application `json:"applications"`
	Members      []MemberSummary      `json:"members"`
}

type MemberSummary struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type OrganizationsProps struct {
	Organizations []OrganizationSummary `json:"organizations"`
}

// OrganizationsPage is a page of the panel that the Organizations component of the
// asset module renders. List it with
// `.CustomPages(halogen.NewCustomPage(OrganizationsPage{}))` on the panel.
type OrganizationsPage struct{}

// Component returns the name that the asset module registers the page's
// component under.
func (OrganizationsPage) Component() string { return "Organizations" }

// Slug returns the page's path under the panel.
func (OrganizationsPage) Slug() string { return "organizations" }

// Title returns the page's heading and the title of its browser tab.
func (OrganizationsPage) Title(context.Context) string { return "Organizations" }

// Authorize lets in the users whom the panel lets in.
func (OrganizationsPage) Authorize(ctx context.Context, user *models.User) error {
	return viewPanel()(ctx, user)
}

// Props returns what the page's component receives for user.
func (OrganizationsPage) Props(ctx context.Context, user *models.User, _ struct{}) (OrganizationsProps, error) {
	memberships, err := model.Query[models.OrganizationMembership]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return OrganizationsProps{}, err
	}
	organizations := make([]OrganizationSummary, 0, len(memberships))
	for _, membership := range memberships {
		organization, err := model.Find[models.Organization](ctx, membership.OrganizationID)
		if err != nil {
			return OrganizationsProps{}, err
		}
		applications, err := model.Query[models.Application]().WhereEq("organization_id", organization.ID).Get(ctx)
		if err != nil {
			return OrganizationsProps{}, err
		}
		memberships, err := model.Query[models.OrganizationMembership]().WhereEq("organization_id", organization.ID).Get(ctx)
		if err != nil {
			return OrganizationsProps{}, err
		}
		members := make([]MemberSummary, 0, len(memberships))
		for _, member := range memberships {
			memberUser, err := model.Find[models.User](ctx, member.UserID)
			if err != nil {
				return OrganizationsProps{}, err
			}
			members = append(members, MemberSummary{UserID: member.UserID, Name: memberUser.Name, Email: memberUser.Email, Role: member.Role})
		}
		organizations = append(organizations, OrganizationSummary{Organization: organization, Role: membership.Role, Applications: applications, Members: members})
	}
	return OrganizationsProps{Organizations: organizations}, nil
}
