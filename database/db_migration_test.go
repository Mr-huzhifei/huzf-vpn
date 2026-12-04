package database

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMigrateLegacyDBCopiesDataAndRetainsSource(t *testing.T) {
	dir := t.TempDir()
	legacyPath := filepath.Join(dir, "x-ui.db")
	newPath := filepath.Join(dir, "huzf.db")

	legacyDB, err := gorm.Open(sqlite.Open(legacyPath), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	if err := legacyDB.Exec("CREATE TABLE migration_test_records (id INTEGER PRIMARY KEY, value TEXT NOT NULL)").Error; err != nil {
		t.Fatalf("create test table: %v", err)
	}
	if err := legacyDB.Exec("INSERT INTO migration_test_records (value) VALUES (?)", "preserve me").Error; err != nil {
		t.Fatalf("insert test row: %v", err)
	}
	if err := legacyDB.Exec("PRAGMA journal_mode=WAL").Error; err != nil {
		t.Fatalf("enable WAL mode: %v", err)
	}
	// Commit a row to the WAL after switching journal mode; the snapshot must include it.
	if err := legacyDB.Exec("INSERT INTO migration_test_records (value) VALUES (?)", "WAL data").Error; err != nil {
		t.Fatalf("insert WAL row: %v", err)
	}

	if err := migrateLegacyDB(newPath); err != nil {
		t.Fatalf("migrate legacy database: %v", err)
	}

	if _, err := legacyDB.DB(); err != nil {
		t.Fatalf("get legacy SQL database: %v", err)
	}
	var legacyCount int
	if err := legacyDB.Raw("SELECT COUNT(*) FROM migration_test_records").Scan(&legacyCount).Error; err != nil {
		t.Fatalf("verify legacy database remains readable: %v", err)
	}
	if legacyCount != 2 {
		t.Fatalf("legacy row count = %d, want 2", legacyCount)
	}

	migratedDB, err := gorm.Open(sqlite.Open(newPath), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("open migrated database: %v", err)
	}
	var values []string
	if err := migratedDB.Raw("SELECT value FROM migration_test_records ORDER BY id").Scan(&values).Error; err != nil {
		t.Fatalf("read migrated rows: %v", err)
	}
	if len(values) != 2 || values[0] != "preserve me" || values[1] != "WAL data" {
		t.Fatalf("migrated values = %#v, want both original rows", values)
	}

	if err := migratedDB.Exec("INSERT INTO migration_test_records (value) VALUES (?)", "new database wins").Error; err != nil {
		t.Fatalf("add row to migrated database: %v", err)
	}
	if err := migrateLegacyDB(newPath); err != nil {
		t.Fatalf("second migration call: %v", err)
	}
	var migratedCount int
	if err := migratedDB.Raw("SELECT COUNT(*) FROM migration_test_records").Scan(&migratedCount).Error; err != nil {
		t.Fatalf("verify existing target is unchanged: %v", err)
	}
	if migratedCount != 3 {
		t.Fatalf("migrated row count after second call = %d, want 3", migratedCount)
	}

	legacySQLDB, err := legacyDB.DB()
	if err != nil {
		t.Fatalf("get legacy SQL database for cleanup: %v", err)
	}
	if err := legacyDB.Exec("PRAGMA wal_checkpoint(TRUNCATE)").Error; err != nil {
		t.Fatalf("checkpoint legacy WAL: %v", err)
	}
	if err := legacySQLDB.Close(); err != nil {
		t.Fatalf("close legacy database: %v", err)
	}
	migratedSQLDB, err := migratedDB.DB()
	if err != nil {
		t.Fatalf("get migrated SQL database for cleanup: %v", err)
	}
	if err := migratedSQLDB.Close(); err != nil {
		t.Fatalf("close migrated database: %v", err)
	}
}

func TestMigrateLegacyDBDoesNotCreateDatabaseWithoutLegacyFile(t *testing.T) {
	newPath := filepath.Join(t.TempDir(), "huzf.db")
	if err := migrateLegacyDB(newPath); err != nil {
		t.Fatalf("migration without legacy database: %v", err)
	}
	if _, err := os.Stat(newPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new database unexpectedly exists, stat error = %v", err)
	}
}
