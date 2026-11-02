package chdb

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Migrate applies every schema file that has not been applied yet, in file
// name order. Schema files are forward-only: a released file is never edited,
// a change ships as a new file.
func (db *DB) Migrate(ctx context.Context) error {
	const createLedger = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    name String,
    applied_at DateTime64(3, 'UTC') DEFAULT now64(3)
) ENGINE = MergeTree ORDER BY name`
	if err := db.Exec(ctx, createLedger); err != nil {
		return fmt.Errorf("migrate: create ledger: %w", err)
	}

	var applied []struct {
		Name string `ch:"name"`
	}
	if err := db.Select(ctx, &applied, "SELECT name FROM schema_migrations"); err != nil {
		return fmt.Errorf("migrate: read ledger: %w", err)
	}
	done := make(map[string]bool, len(applied))
	for _, row := range applied {
		done[row.Name] = true
	}

	names, err := fs.Glob(schemaFiles, "schema/*.sql")
	if err != nil {
		return fmt.Errorf("migrate: list schema files: %w", err)
	}
	sort.Strings(names)

	for _, name := range names {
		if done[name] {
			continue
		}
		content, readErr := schemaFiles.ReadFile(name)
		if readErr != nil {
			return fmt.Errorf("migrate: read %s: %w", name, readErr)
		}
		for _, statement := range SplitStatements(string(content)) {
			if err = db.Exec(ctx, statement); err != nil {
				return fmt.Errorf("migrate: apply %s: %w", name, err)
			}
		}
		if err = db.Exec(ctx, "INSERT INTO schema_migrations (name) VALUES (?)", name); err != nil {
			return fmt.Errorf("migrate: record %s: %w", name, err)
		}
	}
	return nil
}

// SplitStatements splits a SQL file on semicolons that end a line. DDL in
// schema files never contains such a semicolon inside a statement.
func SplitStatements(content string) []string {
	var statements []string
	var current strings.Builder
	for line := range strings.SplitSeq(content, "\n") {
		if body, ends := strings.CutSuffix(strings.TrimSpace(line), ";"); ends {
			current.WriteString(body)
			if statement := strings.TrimSpace(current.String()); statement != "" {
				statements = append(statements, statement)
			}
			current.Reset()
			continue
		}
		current.WriteString(line)
		current.WriteString("\n")
	}
	if statement := strings.TrimSpace(current.String()); statement != "" {
		statements = append(statements, statement)
	}
	return statements
}
