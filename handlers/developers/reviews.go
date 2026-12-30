package developers

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/models"
)

type ApproveApplicationInput struct {
	ApplicationID  int64    `json:"application_id"`
	RauthyClientID string   `json:"rauthy_client_id"`
	ApprovedScopes []string `json:"approved_scopes"`
}

func (f *ApproveApplicationInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ApplicationID, rule.Required, rule.Min(1)),
		rule.Field(&f.RauthyClientID, rule.Required, rule.Min(1), rule.Max(255)),
		rule.Field(&f.ApprovedScopes, rule.Required, rule.Min(1)),
	)
}

func ApproveApplication(r *web.Request) *web.Response {
	input, err := r.Validate[ApproveApplicationInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	clientID := strings.TrimSpace(input.RauthyClientID)
	if clientID == "" {
		return web.JSON(map[string]string{"error": "Enter the Rauthy client ID."}).WithStatus(422)
	}
	approved := make(map[string]struct{}, len(input.ApprovedScopes))
	for _, scope := range input.ApprovedScopes {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		if _, exists := approved[scope]; exists {
			return web.JSON(map[string]string{"error": "Duplicate approved scope."}).WithStatus(422)
		}
		approved[scope] = struct{}{}
	}
	if len(approved) == 0 {
		return web.JSON(map[string]string{"error": "Approve at least one scope."}).WithStatus(422)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		application, err := model.Find[models.Application](ctx, input.ApplicationID)
		if err != nil {
			return err
		}
		if application.Status != "pending_review" || application.RauthyClientID != nil {
			return errors.New("application is no longer pending review")
		}
		scopes, err := model.Query[models.ApplicationScopeRequest]().WhereEq("application_id", application.ID).Get(ctx)
		if err != nil {
			return err
		}
		requested := make(map[string]struct{}, len(scopes))
		for _, scope := range scopes {
			requested[scope.Scope] = struct{}{}
		}
		for scope := range approved {
			if _, ok := requested[scope]; !ok {
				return errors.New("approved scope was not requested")
			}
		}
		reviewerID, reviewedAt := user.ID, time.Now().UTC()
		if err := model.Update(ctx, &application, db.Values{"status": "active", "rauthy_client_id": &clientID, "reviewer_id": &reviewerID, "reviewed_at": &reviewedAt}); err != nil {
			return err
		}
		for _, scope := range scopes {
			status := "rejected"
			if _, ok := approved[scope.Scope]; ok {
				status = "approved"
			}
			if err := model.Update(ctx, &scope, db.Values{"status": status, "reviewer_id": &reviewerID, "reviewed_at": &reviewedAt}); err != nil {
				return err
			}
		}
		return audit.Record(ctx, &reviewerID, "application.activated", "application", application.ID)
	})
	if err != nil {
		return web.JSON(map[string]string{"error": "The application could not be approved. Refresh the page and check that it is still pending review."}).WithStatus(422)
	}
	return web.Back()
}

func RejectApplication(r *web.Request) *web.Response {
	input, err := r.Validate[struct {
		ApplicationID int64 `json:"application_id"`
	}]()
	if err != nil || input.ApplicationID < 1 {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	err = db.Transaction(r, func(ctx context.Context) error {
		application, err := model.Find[models.Application](ctx, input.ApplicationID)
		if err != nil {
			return err
		}
		if application.Status != "pending_review" {
			return errors.New("application is no longer pending review")
		}
		reviewerID, reviewedAt := user.ID, time.Now().UTC()
		if err := model.Update(ctx, &application, db.Values{"status": "rejected", "reviewer_id": &reviewerID, "reviewed_at": &reviewedAt}); err != nil {
			return err
		}
		scopes, err := model.Query[models.ApplicationScopeRequest]().WhereEq("application_id", application.ID).Get(ctx)
		if err != nil {
			return err
		}
		for _, scope := range scopes {
			if err := model.Update(ctx, &scope, db.Values{"status": "rejected", "reviewer_id": &reviewerID, "reviewed_at": &reviewedAt}); err != nil {
				return err
			}
		}
		return audit.Record(ctx, &reviewerID, "application.rejected", "application", application.ID)
	})
	if err != nil {
		return web.JSON(map[string]string{"error": "The application could not be rejected. Refresh the page and check that it is still pending review."}).WithStatus(422)
	}
	return web.Back()
}
