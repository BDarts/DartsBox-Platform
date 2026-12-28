package accounts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type AccountProps struct {
	Name          string                `json:"name"`
	Email         string                `json:"email"`
	EmailVerified bool                  `json:"email_verified"`
	Preferences   models.UserPreference `json:"preferences"`
}

// AccountPage is a page of the panel that the Account component of the
// asset module renders. List it with
// `.CustomPages(halogen.NewCustomPage(AccountPage{}))` on the panel.
type AccountPage struct{}

// Component returns the name that the asset module registers the page's
// component under.
func (AccountPage) Component() string { return "Account" }

// Slug returns the page's path under the panel.
func (AccountPage) Slug() string { return "account" }

// Title returns the page's heading and the title of its browser tab.
func (AccountPage) Title(context.Context) string { return "Account" }

// Authorize lets in the users whom the panel lets in.
func (AccountPage) Authorize(ctx context.Context, user *models.User) error {
	return viewPanel()(ctx, user)
}

// Props returns what the page's component receives for user.
func (AccountPage) Props(ctx context.Context, user *models.User, _ struct{}) (AccountProps, error) {
	preference, err := model.Query[models.UserPreference]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		if _, notFound := err.(*db.NotFoundError); !notFound {
			return AccountProps{}, err
		}
		preference = models.UserPreference{UserID: user.ID, Locale: "en", Timezone: "UTC"}
	}
	return AccountProps{Name: user.Name, Email: user.Email, EmailVerified: user.EmailVerifiedAt != nil, Preferences: preference}, nil
}
