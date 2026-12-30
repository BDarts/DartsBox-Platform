package developers

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

type ApplicationReview struct {
	Application  models.Application               `json:"application"`
	Organization models.Organization              `json:"organization"`
	RedirectURIs []models.ApplicationRedirectURI  `json:"redirect_uris"`
	Scopes       []models.ApplicationScopeRequest `json:"scopes"`
}

type ApplicationReviewsProps struct {
	Reviews []ApplicationReview `json:"reviews"`
}

type ApplicationReviewsPage struct{}

func (ApplicationReviewsPage) Component() string            { return "ApplicationReviews" }
func (ApplicationReviewsPage) Slug() string                 { return "application-reviews" }
func (ApplicationReviewsPage) Title(context.Context) string { return "Application reviews" }
func (ApplicationReviewsPage) Authorize(_ context.Context, user *models.User) error {
	for _, role := range strings.Fields(user.RauthyRoles) {
		if role == "rauthy_admin" {
			return nil
		}
	}
	return errors.New("Rauthy administrator role required")
}
func (ApplicationReviewsPage) Props(ctx context.Context, _ *models.User, _ struct{}) (ApplicationReviewsProps, error) {
	applications, err := model.Query[models.Application]().WhereEq("status", "pending_review").Get(ctx)
	if err != nil {
		return ApplicationReviewsProps{}, err
	}
	reviews := make([]ApplicationReview, 0, len(applications))
	for _, application := range applications {
		organization, err := model.Find[models.Organization](ctx, application.OrganizationID)
		if err != nil {
			return ApplicationReviewsProps{}, err
		}
		redirects, err := model.Query[models.ApplicationRedirectURI]().WhereEq("application_id", application.ID).Get(ctx)
		if err != nil {
			return ApplicationReviewsProps{}, err
		}
		scopes, err := model.Query[models.ApplicationScopeRequest]().WhereEq("application_id", application.ID).Get(ctx)
		if err != nil {
			return ApplicationReviewsProps{}, err
		}
		reviews = append(reviews, ApplicationReview{Application: application, Organization: organization, RedirectURIs: redirects, Scopes: scopes})
	}
	return ApplicationReviewsProps{Reviews: reviews}, nil
}
