package postgres

import (
	"strings"
	"testing"

	"gorm.io/gorm"
)

type commentProbe struct {
	Id    string `gorm:"primaryKey"`
	Note  string
	Label string `gorm:"comment:current"`
}

func (commentProbe) TableName() string { return "CommentProbes" }

func TestAutoMigrate_OnlyProbesDeclaredComments(t *testing.T) {
	db := openSequenceTestDB(t)
	model := &commentProbe{}
	if err := db.Migrator().DropTable(model); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Migrator().DropTable(model) })
	if err := db.AutoMigrate(model); err != nil {
		t.Fatal(err)
	}
	execAll(t, db,
		`COMMENT ON COLUMN "CommentProbes"."Note" IS 'manual'`,
		`COMMENT ON COLUMN "CommentProbes"."Label" IS 'old'`,
	)
	probes := 0
	if err := db.Callback().Row().Before("gorm:row").Register("test:comment_probes", func(tx *gorm.DB) {
		if strings.HasPrefix(tx.Statement.SQL.String(), "SELECT description FROM pg_catalog.pg_description") {
			probes++
		}
	}); err != nil {
		t.Fatal(err)
	}
	ddl := recordDDL(t, db)
	for _, wantDDL := range []int{1, 0} {
		probes = 0
		*ddl = nil
		if err := db.AutoMigrate(model); err != nil {
			t.Fatal(err)
		}
		if probes != 1 || len(*ddl) != wantDDL {
			t.Fatalf("got %d probes and DDL %q, want one probe and %d changes", probes, *ddl, wantDDL)
		}
	}
	var note, label string
	if err := db.Raw(`SELECT col_description('"CommentProbes"'::regclass, 2),
        col_description('"CommentProbes"'::regclass, 3)`).Row().Scan(&note, &label); err != nil {
		t.Fatal(err)
	}
	if note != "manual" || label != "current" {
		t.Fatalf("unexpected comments: Note=%q Label=%q", note, label)
	}
}
