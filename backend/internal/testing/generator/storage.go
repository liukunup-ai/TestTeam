// Package generator provides test case generation functionality.
package generator

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/storage"
)

// TestCaseStorage provides operations for test case persistence.
type TestCaseStorage struct{}

// NewTestCaseStorage creates a new TestCaseStorage instance.
func NewTestCaseStorage() *TestCaseStorage {
	return &TestCaseStorage{}
}

// Save saves a test case to the database.
func (s *TestCaseStorage) Save(tc *TestCase) error {
	query := `
		INSERT INTO testcases (feature_id, title, description, preconditions, test_steps, expected_result, priority, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := storage.DB.Exec(query,
		tc.FeatureID,
		tc.Title,
		tc.Description,
		tc.Preconditions,
		tc.TestSteps,
		tc.ExpectedResult,
		tc.Priority,
		tc.Status,
		time.Now().Format(time.RFC3339),
		time.Now().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("failed to save test case: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	tc.ID = id
	tc.CreatedAt = time.Now()
	tc.UpdatedAt = time.Now()

	return nil
}

// GetByID retrieves a test case by its ID.
func (s *TestCaseStorage) GetByID(id int64) (*TestCase, error) {
	query := `SELECT id, feature_id, title, description, preconditions, test_steps, expected_result, priority, status, created_at, updated_at FROM testcases WHERE id = ?`
	row := storage.DB.QueryRow(query, id)

	var tc TestCase
	var createdAtStr, updatedAtStr string

	err := row.Scan(&tc.ID, &tc.FeatureID, &tc.Title, &tc.Description, &tc.Preconditions, &tc.TestSteps, &tc.ExpectedResult, &tc.Priority, &tc.Status, &createdAtStr, &updatedAtStr)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get test case: %w", err)
	}

	tc.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	tc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

	return &tc, nil
}

// GetByFeatureID retrieves all test cases for a feature.
func (s *TestCaseStorage) GetByFeatureID(featureID int64) ([]*TestCase, error) {
	query := `SELECT id, feature_id, title, description, preconditions, test_steps, expected_result, priority, status, created_at, updated_at FROM testcases WHERE feature_id = ? ORDER BY created_at DESC`
	rows, err := storage.DB.Query(query, featureID)
	if err != nil {
		return nil, fmt.Errorf("failed to query test cases: %w", err)
	}
	defer rows.Close()

	var testCases []*TestCase
	for rows.Next() {
		var tc TestCase
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(&tc.ID, &tc.FeatureID, &tc.Title, &tc.Description, &tc.Preconditions, &tc.TestSteps, &tc.ExpectedResult, &tc.Priority, &tc.Status, &createdAtStr, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan test case: %w", err)
		}

		tc.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		tc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)
		testCases = append(testCases, &tc)
	}

	return testCases, nil
}

// List retrieves all test cases.
func (s *TestCaseStorage) List() ([]*TestCase, error) {
	query := `SELECT id, feature_id, title, description, preconditions, test_steps, expected_result, priority, status, created_at, updated_at FROM testcases ORDER BY created_at DESC`
	rows, err := storage.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query test cases: %w", err)
	}
	defer rows.Close()

	var testCases []*TestCase
	for rows.Next() {
		var tc TestCase
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(&tc.ID, &tc.FeatureID, &tc.Title, &tc.Description, &tc.Preconditions, &tc.TestSteps, &tc.ExpectedResult, &tc.Priority, &tc.Status, &createdAtStr, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan test case: %w", err)
		}

		tc.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		tc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)
		testCases = append(testCases, &tc)
	}

	return testCases, nil
}

// Update updates an existing test case.
func (s *TestCaseStorage) Update(tc *TestCase) error {
	query := `
		UPDATE testcases
		SET title = ?, description = ?, preconditions = ?, test_steps = ?, expected_result = ?, priority = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := storage.DB.Exec(query,
		tc.Title,
		tc.Description,
		tc.Preconditions,
		tc.TestSteps,
		tc.ExpectedResult,
		tc.Priority,
		tc.Status,
		time.Now().Format(time.RFC3339),
		tc.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update test case: %w", err)
	}
	tc.UpdatedAt = time.Now()
	return nil
}

// Delete deletes a test case by its ID.
func (s *TestCaseStorage) Delete(id int64) error {
	query := `DELETE FROM testcases WHERE id = ?`
	result, err := storage.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete test case: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
