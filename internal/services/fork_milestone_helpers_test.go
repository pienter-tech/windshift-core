package services

import (
	"path/filepath"
	"testing"

	"windshift/internal/database"
)

// Fork-local milestone fixtures. Named distinctly so they cannot collide with
// helpers in tests overlaid from the private core-tests repository.

func newForkMilestoneTestService(t *testing.T) (*PlanningService, database.Database) {
	t.Helper()
	db, err := database.NewSQLiteDBWithPoolSizes(filepath.Join(t.TempDir(), "windshift.db"), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Initialize(); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	return NewPlanningService(db), db
}

func insertForkGlobalMilestone(t *testing.T, db database.Database, name string) int {
	t.Helper()
	var id int
	if err := db.QueryRowWrite(`INSERT INTO milestones(name, description, status, is_global) VALUES (?, '', 'planning', true) RETURNING id`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
