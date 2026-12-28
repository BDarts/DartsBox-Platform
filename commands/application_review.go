package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/audit"
	"app/models"
)

type ActivateApplication struct {
	id             int64
	clientID       string
	approvedScopes string
	reviewerID     int64
}

func (*ActivateApplication) Name() string { return "developers:activate-application" }
func (*ActivateApplication) Description() string {
	return "Activate a manually provisioned and reviewed Rauthy application client"
}

func (c *ActivateApplication) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&c.id, "id", 0, "Pending application ID")
	flags.StringVar(&c.clientID, "client-id", "", "Exact client ID already created in Rauthy")
	flags.StringVar(&c.approvedScopes, "approved-scopes", "", "Comma-separated subset of requested scopes approved for this client")
	flags.Int64Var(&c.reviewerID, "reviewer-user-id", 0, "Local user ID of the authenticated reviewer")
}

func (c *ActivateApplication) Run(ctx context.Context, out *console.Console) error {
	if c.id < 1 || strings.TrimSpace(c.clientID) == "" || c.reviewerID < 1 {
		return errors.New("--id, --client-id, and --reviewer-user-id are required")
	}
	approved := splitScopes(c.approvedScopes)
	if len(approved) == 0 {
		return errors.New("--approved-scopes must approve at least one requested scope")
	}
	if len(approved) != len(uniqueScopes(approved)) {
		return errors.New("--approved-scopes contains a duplicate")
	}
	if _, err := model.Find[models.User](ctx, c.reviewerID); err != nil {
		return fmt.Errorf("reviewer user was not found: %w", err)
	}
	approvedSet := make(map[string]struct{}, len(approved))
	for _, scope := range approved {
		approvedSet[scope] = struct{}{}
	}
	var application models.Application
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		application, err = model.Find[models.Application](ctx, c.id)
		if err != nil {
			return err
		}
		if application.Status != "pending_review" || application.RauthyClientID != nil {
			return errors.New("application must be pending review and have no Rauthy client ID")
		}
		requested, err := model.Query[models.ApplicationScopeRequest]().WhereEq("application_id", application.ID).Get(ctx)
		if err != nil {
			return err
		}
		requestedSet := make(map[string]struct{}, len(requested))
		for _, scope := range requested {
			requestedSet[scope.Scope] = struct{}{}
		}
		for _, scope := range approved {
			if _, ok := requestedSet[scope]; !ok {
				return fmt.Errorf("scope %q was not requested by this application", scope)
			}
		}
		clientID := strings.TrimSpace(c.clientID)
		application.RauthyClientID = &clientID
		if err := model.Update(ctx, &application, db.Values{"rauthy_client_id": &clientID, "status": "active"}); err != nil {
			return err
		}
		reviewerID := c.reviewerID
		reviewedAt := time.Now().UTC()
		for _, scope := range requested {
			status := "rejected"
			if _, ok := approvedSet[scope.Scope]; ok {
				status = "approved"
			}
			if err := model.Update(ctx, &scope, db.Values{"status": status, "reviewer_id": &reviewerID, "reviewed_at": &reviewedAt}); err != nil {
				return err
			}
		}
		return audit.Record(ctx, &reviewerID, "application.activated", "application", application.ID)
	})
	if err != nil {
		return fmt.Errorf("activate application: %w", err)
	}
	out.Successf("Activated application %d with %d approved scopes.", application.ID, len(approved))
	return nil
}

type SuspendApplication struct {
	id         int64
	reviewerID int64
}

func (*SuspendApplication) Name() string { return "developers:suspend-application" }
func (*SuspendApplication) Description() string {
	return "Block an application's API access pending Rauthy client suspension"
}

func (c *SuspendApplication) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&c.id, "id", 0, "Application ID")
	flags.Int64Var(&c.reviewerID, "reviewer-user-id", 0, "Local user ID of the authenticated reviewer")
}

func (c *SuspendApplication) Run(ctx context.Context, out *console.Console) error {
	if c.id < 1 || c.reviewerID < 1 {
		return errors.New("--id and --reviewer-user-id are required")
	}
	if _, err := model.Find[models.User](ctx, c.reviewerID); err != nil {
		return fmt.Errorf("reviewer user was not found: %w", err)
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		application, err := model.Find[models.Application](ctx, c.id)
		if err != nil {
			return err
		}
		if application.Status != "active" {
			return errors.New("only an active application can be suspended")
		}
		if err := model.Update(ctx, &application, db.Values{"status": "suspended"}); err != nil {
			return err
		}
		return audit.Record(ctx, &c.reviewerID, "application.suspended", "application", application.ID)
	})
	if err != nil {
		return fmt.Errorf("suspend application: %w", err)
	}
	out.Successf("Suspended application %d for API authorization. Disable its Rauthy client separately.", c.id)
	return nil
}

func splitScopes(raw string) []string {
	var scopes []string
	for _, scope := range strings.Split(raw, ",") {
		if scope = strings.TrimSpace(scope); scope != "" {
			scopes = append(scopes, scope)
		}
	}
	return scopes
}

func uniqueScopes(scopes []string) []string {
	unique := make([]string, 0, len(scopes))
	seen := make(map[string]struct{}, len(scopes))
	for _, scope := range scopes {
		if _, exists := seen[scope]; exists {
			continue
		}
		seen[scope] = struct{}{}
		unique = append(unique, scope)
	}
	return unique
}

var _ laravel.Command = (*ActivateApplication)(nil)
