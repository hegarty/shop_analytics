package migrations

import (
	"testing"

	"github.com/hegarty/shop_platform/db"
)

// TestMigrations_OwnTableAndLoadable: this service records its migrations
// in its own table (never the shared schema_migrations, which shop_ingestor
// would also use) and every migration has a down file.
func TestMigrations_OwnTableAndLoadable(t *testing.T) {
	if Table == db.DefaultMigrationsTable {
		t.Fatalf("migrations must not be recorded in the shared %s table", db.DefaultMigrationsTable)
	}
	if _, err := db.LoadMigrations(FS); err != nil {
		t.Fatal(err)
	}
}
