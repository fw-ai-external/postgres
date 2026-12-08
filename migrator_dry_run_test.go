package postgres

import (
	"sort"
	"strings"
	"testing"

	"gorm.io/gorm"
)

type nullableNameModel struct {
	Id   string `gorm:"primaryKey"`
	Name *string
	Note string `gorm:"not null"`
}

func (nullableNameModel) TableName() string { return "DryRunNotNulls" }

// gorm v1.25 migrates only SET NOT NULL and v1.31 only DROP NOT NULL,
// so each version alters one of these columns.
type notNullNameModel struct {
	Id   string `gorm:"primaryKey"`
	Name string `gorm:"not null"`
	Note *string
}

func (notNullNameModel) TableName() string { return "DryRunNotNulls" }

type addedTableModel struct {
	Id string `gorm:"primaryKey"`
}

func (addedTableModel) TableName() string { return "DryRunAddedTables" }

// Callers use a dry run as the migration plan, so it must print every statement
// the real run executes, ALTERs of existing columns included.
func TestAutoMigrate_DryRunPlansExistingColumnAlters(t *testing.T) {
	cases := []struct {
		name   string
		models []interface{}
		want   []string
	}{
		{"column change alone", []interface{}{&notNullNameModel{}}, []string{`ALTER TABLE "DryRunNotNulls" ALTER COLUMN`}},
		{
			"column change with a new table",
			[]interface{}{&addedTableModel{}, &notNullNameModel{}},
			[]string{`CREATE TABLE "DryRunAddedTables"`, `ALTER TABLE "DryRunNotNulls" ALTER COLUMN`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openSequenceTestDB(t)
			drop := `DROP TABLE IF EXISTS "DryRunNotNulls", "DryRunAddedTables"`
			execAll(t, db, drop)
			t.Cleanup(func() { db.Exec(drop) })
			if err := db.AutoMigrate(&nullableNameModel{}); err != nil {
				t.Fatal(err)
			}

			ddl := recordDDL(t, db)
			if err := db.Session(&gorm.Session{DryRun: true}).AutoMigrate(tc.models...); err != nil {
				t.Fatalf("dry-run AutoMigrate: %v", err)
			}
			planned := append([]string(nil), *ddl...)
			*ddl = nil
			if err := db.AutoMigrate(tc.models...); err != nil {
				t.Fatalf("AutoMigrate: %v", err)
			}
			sort.Strings(planned)
			sort.Strings(*ddl)
			if strings.Join(planned, "\n") != strings.Join(*ddl, "\n") {
				t.Fatalf("dry run planned %q, real run executed %q", planned, *ddl)
			}
			for _, fragment := range tc.want {
				if !strings.Contains(strings.Join(planned, "\n"), fragment) {
					t.Fatalf("dry run planned %q, want a statement containing %q", planned, fragment)
				}
			}
		})
	}
}
