package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_drop_unique_user_email", Run: dropUniqueUserEmail},
	{Name: "0001_01_01_000005_create_identities_table", Run: createIdentitiesTable},
	{Name: "0001_01_01_000006_create_user_preferences_table", Run: createUserPreferencesTable},
	{Name: "0001_01_01_000007_create_organizations_table", Run: createOrganizationsTable},
	{Name: "0001_01_01_000008_create_organization_memberships_table", Run: createOrganizationMembershipsTable},
	{Name: "0001_01_01_000009_create_applications_table", Run: createApplicationsTable},
	{Name: "0001_01_01_000010_create_application_redirect_uris_table", Run: createApplicationRedirectURIsTable},
	{Name: "0001_01_01_000011_create_application_scope_requests_table", Run: createApplicationScopeRequestsTable},
	{Name: "0001_01_01_000012_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "0001_01_01_000013_create_privacy_requests_table", Run: createPrivacyRequestsTable},
	{Name: "0001_01_01_000014_add_rauthy_roles_and_application_review_fields", Run: addRauthyRolesAndApplicationReviewFields},
}
