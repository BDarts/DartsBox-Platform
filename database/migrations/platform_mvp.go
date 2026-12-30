package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserPreferencesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Unique("user_id")
		table.String("locale").Default("en")
		table.String("timezone").Default("UTC")
		table.Timestamps()
	})
}

func createOrganizationsTable(ctx context.Context) error {
	return schema.Create(ctx, "organizations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("status").Default("active")
		table.Timestamps()
	})
}

func createOrganizationMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "organization_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.Unique("organization_id", "user_id").Name("organization_memberships_org_user_unique")
		table.Index("user_id", "role")
		table.Timestamps()
	})
}

func createApplicationsTable(ctx context.Context) error {
	return schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description")
		table.String("website_url")
		table.String("privacy_url")
		table.String("contact_email")
		table.String("client_type")
		table.String("status").Default("draft")
		table.String("rauthy_client_id").Nullable().Unique()
		table.Index("organization_id", "status")
		table.Timestamps()
	})
}

func createApplicationRedirectURIsTable(ctx context.Context) error {
	return schema.Create(ctx, "application_redirect_uris", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.String("uri").Length(2048)
		table.Unique("application_id", "uri").Name("application_redirect_uris_app_uri_unique")
		table.Timestamps()
	})
}

func createApplicationScopeRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "application_scope_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.String("scope")
		table.String("status").Default("requested")
		table.ForeignID("reviewer_id").Nullable().Constrained().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Unique("application_id", "scope").Name("application_scope_requests_app_scope_unique")
		table.Timestamps()
	})
}

func createAuditEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_id").Nullable().Constrained().References("users").NullOnDelete()
		table.String("action")
		table.String("resource_type")
		table.String("resource_id")
		table.String("outcome")
		table.String("request_id").Nullable()
		table.Text("metadata")
		table.Index("resource_type", "resource_id")
		table.Index("actor_id", "created_at")
		table.Timestamps()
	})
}

func createPrivacyRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "privacy_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("status").Default("pending_review")
		table.Text("reason")
		table.Timestamp("reviewed_at").Nullable()
		table.Index("user_id", "status")
		table.Timestamps()
	})
}

func addRauthyRolesAndApplicationReviewFields(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("rauthy_roles").Default("")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.ForeignID("reviewer_id").Nullable().Constrained().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
	})
}
