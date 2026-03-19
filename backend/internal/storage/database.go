// Package storage provides database initialization and connection management.
package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB represents the database connection.
var DB *sql.DB

// Init initializes the SQLite database with the schema.
func Init(dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	DB = db

	if err := createSchema(); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// Close closes the database connection.
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// createSchema creates all the required tables.
func createSchema() error {
	schemas := []string{
		// projects table - 项目表
		`CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT,
			status TEXT DEFAULT 'active',
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now'))
		)`,

		// features table - 功能点表
		`CREATE TABLE IF NOT EXISTS features (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			priority TEXT DEFAULT 'medium',
			status TEXT DEFAULT 'pending',
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now')),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
		)`,

		// testcases table - 测试用例表
		`CREATE TABLE IF NOT EXISTS testcases (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			feature_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			preconditions TEXT,
			test_steps TEXT,
			expected_result TEXT,
			priority TEXT DEFAULT 'medium',
			status TEXT DEFAULT 'draft',
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now')),
			FOREIGN KEY (feature_id) REFERENCES features(id) ON DELETE CASCADE
		)`,

		// defects table - 缺陷表
		`CREATE TABLE IF NOT EXISTS defects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			testcase_id INTEGER,
			title TEXT NOT NULL,
			description TEXT,
			severity TEXT DEFAULT 'normal',
			priority TEXT DEFAULT 'medium',
			status TEXT DEFAULT 'open',
			assigned_to TEXT,
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now')),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
			FOREIGN KEY (testcase_id) REFERENCES testcases(id) ON DELETE SET NULL
		)`,

		// environments table - 环境配置表
		`CREATE TABLE IF NOT EXISTS environments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			config TEXT,
			description TEXT,
			is_active INTEGER DEFAULT 1,
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now')),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
		)`,

		// test_results table - 测试结果表
		`CREATE TABLE IF NOT EXISTS test_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			testcase_id INTEGER NOT NULL,
			environment_id INTEGER NOT NULL,
			exec_status TEXT NOT NULL,
			exec_time INTEGER,
			actual_result TEXT,
			notes TEXT,
			executed_by TEXT,
			executed_at TEXT DEFAULT (datetime('now')),
			FOREIGN KEY (testcase_id) REFERENCES testcases(id) ON DELETE CASCADE,
			FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE
		)`,

		// sessions table - 会话表
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			messages TEXT,
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
	}

	for _, schema := range schemas {
		if _, err := DB.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}
