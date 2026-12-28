package accounts

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/http"

	"app/internal/audit"
	"app/models"
)

type PreferencesInput struct {
	Locale   string `json:"locale"`
	Timezone string `json:"timezone"`
}

func (f *PreferencesInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In("en", "de", "fr", "it")),
		rule.Field(&f.Timezone, rule.Required, rule.Max(64)),
	)
}

func Profile(r *web.Request) *web.Response {
	user := r.User[models.User]()
	return inertia.Render("Accounts/Profile", inertia.Props{"user": user})
}

func Preferences(r *web.Request) *web.Response {
	user := r.User[models.User]()
	preference, err := preferenceFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounts/Preferences", inertia.Props{"preferences": preference})
}

func UpdatePreferences(r *web.Request) *web.Response {
	input, err := r.Validate[PreferencesInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	preference, err := preferenceFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &preference, db.Values{"locale": input.Locale, "timezone": input.Timezone}); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "preferences.updated", "user_preferences", preference.ID); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("status", "Preferences updated.")
	return web.Back()
}

func Privacy(*web.Request) *web.Response {
	return inertia.Render("Accounts/Privacy", inertia.Props{})
}

type DeletionRequestInput struct {
	Reason string `json:"reason"`
}

func (f *DeletionRequestInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(1000)))
}

func Export(r *web.Request) *web.Response {
	user := r.User[models.User]()
	identities, err := model.Query[models.Identity]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	preference, err := model.Query[models.UserPreference]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		preference = models.UserPreference{UserID: user.ID, Locale: "en", Timezone: "UTC"}
	}
	memberships, err := model.Query[models.OrganizationMembership]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"profile":    map[string]any{"name": user.Name, "email": user.Email, "email_verified": user.EmailVerifiedAt != nil},
		"identities": identities, "preferences": preference, "organization_memberships": memberships,
	}).WithHeader("Cache-Control", "no-store").WithHeader("Content-Disposition", "attachment; filename=dartsbox-platform-export.json")
}

func RequestDeletion(r *web.Request) *web.Response {
	input, err := r.Validate[DeletionRequestInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	pending, err := model.Query[models.PrivacyRequest]().WhereEq("user_id", user.ID).WhereEq("kind", "deletion").WhereEq("status", "pending_review").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending {
		return web.JSON(map[string]string{"status": "pending_review"}).WithStatus(http.StatusAccepted)
	}
	request := models.PrivacyRequest{UserID: user.ID, Kind: "deletion", Status: "pending_review", Reason: input.Reason}
	if err := model.Create(r, &request); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, &user.ID, "privacy.deletion_requested", "privacy_request", request.ID); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"status": "pending_review"}).WithStatus(http.StatusAccepted).WithHeader("Cache-Control", "no-store")
}

func ConnectedApps(*web.Request) *web.Response {
	return inertia.Render("Accounts/ConnectedApps", inertia.Props{})
}

func preferenceFor(ctx context.Context, userID int64) (models.UserPreference, error) {
	preference, _, err := model.FirstOrCreate[models.UserPreference](ctx,
		db.Values{"user_id": userID}, db.Values{"locale": "en", "timezone": "UTC"})
	return preference, err
}
