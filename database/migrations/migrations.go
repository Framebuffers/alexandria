package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "2026_12_16_000000_create_key_wraps_table", Run: createKeyWrapsTable},
	{Name: "2026_12_16_000001_create_credentials_table", Run: createCredentialsTable},
	{Name: "2026_12_17_000000_create_access_tokens_table", Run: createAccessTokensTable},
	{Name: "2026_12_17_000001_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_17_000004_create_api_requests_table", Run: createAPIRequestsTable},
	{Name: "2026_12_17_000005_create_credential_usage_table", Run: createCredentialUsageTable},
	{Name: "2026_12_17_000006_create_catalog_norms_table", Run: createCatalogNormsTable},
	{Name: "2026_12_17_000007_add_catalog_filters", Run: addCatalogFilters},
	{Name: "2026_12_17_000008_add_catalog_status", Run: addCatalogStatus},
}
