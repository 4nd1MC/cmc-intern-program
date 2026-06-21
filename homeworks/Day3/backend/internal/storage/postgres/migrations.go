package postgres

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FindMigrationsDir searches for the migrations directory in common relative paths
func FindMigrationsDir() string {
	dirs := []string{
		"migrations",
		"../migrations",
		"../../migrations",
		"backend/migrations",
		"../backend/migrations",
	}

	for _, dir := range dirs {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			// Double check if there are sql files
			files, _ := ioutil.ReadDir(dir)
			for _, f := range files {
				if strings.HasSuffix(f.Name(), ".sql") {
					return dir
				}
			}
		}
	}
	return ""
}

// RunMigrations applies all migrations in the specified directory
func RunMigrations(db *sql.DB, migrationsDir string) error {
	// Create migration tracking table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var upFiles []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".up.sql") {
			upFiles = append(upFiles, f.Name())
		}
	}
	sort.Strings(upFiles)

	for _, file := range upFiles {
		// Check if already applied
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", file).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check migration state: %w", err)
		}

		if exists {
			continue
		}

		log.Printf("⏳ Applying migration: %s...\n", file)
		filePath := filepath.Join(migrationsDir, file)
		content, err := ioutil.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		// Run query
		_, err = db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}

		// Mark as applied
		_, err = db.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", file)
		if err != nil {
			return fmt.Errorf("failed to mark migration %s as applied: %w", file, err)
		}
		log.Printf("✅ Migration successfully applied: %s\n", file)
	}

	return nil
}
