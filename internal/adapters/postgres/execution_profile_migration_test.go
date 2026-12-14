package postgres

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/josemiguelmelo/orkest/db/migrations"
	"github.com/josemiguelmelo/orkest/internal/platform/ids"
	"github.com/pressly/goose/v3"
)

// TestExecutionProfileMigration isolates this migration from unrelated historical migrations.
func TestExecutionProfileMigration(t *testing.T) {
	dsn, err := connectionStringFromEnvironment()
	if err != nil {
		t.Skip("PostgreSQL connection settings required")
	}
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	base, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	id, err := ids.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"test_profiles_" + strings.ReplaceAll(id, "-", "")}.Sanitize()
	if _, err = base.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = base.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") }()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// Existing tables required by this additive migration, without unrelated product data.
	if _, err = pool.Exec(ctx, `CREATE TABLE workspaces(id text PRIMARY KEY); CREATE TABLE agents(id text PRIMARY KEY,workspace_id text NOT NULL REFERENCES workspaces(id)); CREATE TABLE agent_launches(run_id text PRIMARY KEY); INSERT INTO workspaces VALUES ('workspace');`); err != nil {
		t.Fatal(err)
	}
	source, err := migrations.FS.ReadFile("0025_execution_profiles.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(source), "-- +goose Down")
	if !ok {
		t.Fatal("missing rollback")
	}
	if _, err = pool.Exec(ctx, up); err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO execution_profiles(id,workspace_id,name,description,runtime,toolchain_image,execution_image)
		VALUES ('legacy','workspace','Legacy','','opencode','example.com/legacy:1','example.com/output@sha256:old');
		INSERT INTO execution_profile_builds(id,workspace_id,profile_id,generation,runtime,toolchain_image,base_image,destination,runtime_version)
		VALUES ('legacy-build','workspace','legacy',1,'opencode','example.com/legacy:1','base','destination','version');
	`)
	if err != nil {
		t.Fatal(err)
	}
	source, err = migrations.FS.ReadFile("0062_prebuilt_execution_images.sql")
	if err != nil {
		t.Fatal(err)
	}
	prebuiltUp, prebuiltDown, ok := strings.Cut(string(source), "-- +goose Down")
	if !ok {
		t.Fatal("missing prebuilt rollback")
	}
	migrationDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = migrationDB.Close() }()
	// Reproduce a database whose Goose history includes another branch's version 57 and 58.
	placeholder := []byte("-- +goose Up\nSELECT 1;")
	earlier, err := goose.NewProvider(goose.DialectPostgres, migrationDB, fstest.MapFS{
		"0057_runtime_usage.sql":            {Data: placeholder},
		"0058_runtime_usage_projection.sql": {Data: placeholder},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := earlier.Up(ctx); err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, fstest.MapFS{
		"0062_prebuilt_execution_images.sql": {Data: source},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results, err := provider.Up(ctx); err != nil || len(results) != 1 {
		t.Fatalf("prebuilt migration after other branch: %v, %v", results, err)
	}
	runtimeSource, err := migrations.FS.ReadFile("0063_execution_image_runtimes.sql")
	if err != nil {
		t.Fatal(err)
	}
	runtimeUp, _, ok := strings.Cut(string(runtimeSource), "-- +goose Down")
	if !ok {
		t.Fatal("missing runtime detection rollback")
	}
	if _, err := pool.Exec(ctx, runtimeUp); err != nil {
		t.Fatal(err)
	}
	db := &PostgresDatabase{pool: pool}
	repo := NewExecutionProfileRepository(db)
	legacy, err := repo.Get(ctx, "workspace", "legacy")
	if err != nil || legacy.ImageSource != "toolchain" || legacy.ExecutionImage != "example.com/output@sha256:old" || len(legacy.ExecutionRuntimes) != 1 || legacy.ExecutionRuntimes[0] != "opencode" {
		t.Fatalf("legacy profile changed: %+v, %v", legacy, err)
	}
	attempt, claimed, err := repo.Claim(ctx, "legacy-reader", true, false)
	if err != nil || !claimed || attempt.ID != "legacy-build" || attempt.ImageSource != "toolchain" {
		t.Fatalf("legacy attempt not claimable: %+v, %v", attempt, err)
	}
	testExecutionProfiles(t, db, "workspace")
	// Reapplying the DDL must preserve data from installations that ran the original version.
	if _, err := pool.Exec(ctx, prebuiltUp); err != nil {
		t.Fatal(err)
	}
	profiles, err := repo.List(ctx, "workspace")
	if err != nil || len(profiles) != 2 || profiles[0].PrebuiltImage != "example.com/java-agentctl:21" {
		t.Fatalf("prebuilt profile data after reapplying DDL: %+v, %v", profiles, err)
	}
	if _, err = pool.Exec(ctx, prebuiltDown); err == nil {
		t.Fatal("prebuilt rollback accepted with prebuilt history")
	}
	if _, err = pool.Exec(ctx, down); err != nil {
		t.Fatal("rollback", err)
	}
}
