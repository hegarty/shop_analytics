// Package migrations embeds shop_analytics's schema migration files.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

// Table records which of these migrations are applied. It is this
// service's own table: shop_ingestor shares the database and also numbers
// its migrations from 0001, so a shared schema_migrations would make the
// second service skip the first's versions (shop_platform db.MigrateTable).
const Table = "shop_analytics_schema_migrations"
