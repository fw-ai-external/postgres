package postgres

import (
	"strings"
	"testing"

	"gorm.io/gorm"
)

func TestColumnTypes_ReadsKeysInOneQuery(t *testing.T) {
	db := openSequenceTestDB(t)
	execAll(t, db,
		`DROP TABLE IF EXISTS "KeyedColumns"`,
		`CREATE TABLE "KeyedColumns" ("ID" bigserial PRIMARY KEY, "Code" text UNIQUE, "AccountId" text, "Name" text, UNIQUE ("AccountId", "Name"))`,
	)
	t.Cleanup(func() { db.Exec(`DROP TABLE IF EXISTS "KeyedColumns"`) })

	var queries []string
	if err := db.Callback().Row().Before("gorm:row").Register("test:column_type_queries", func(tx *gorm.DB) {
		queries = append(queries, tx.Statement.SQL.String())
	}); err != nil {
		t.Fatal(err)
	}
	columnTypes, err := db.Migrator().ColumnTypes("KeyedColumns")
	if err != nil {
		t.Fatal(err)
	}

	type keys struct{ primary, unique bool }
	got := map[string]keys{}
	for _, columnType := range columnTypes {
		primary, _ := columnType.PrimaryKey()
		unique, _ := columnType.Unique()
		got[columnType.Name()] = keys{primary, unique}
	}
	want := map[string]keys{"ID": {primary: true}, "Code": {unique: true}, "AccountId": {}, "Name": {}}
	if len(got) != len(want) {
		t.Fatalf("columns = %v, want %v", got, want)
	}
	for name, keys := range want {
		if got[name] != keys {
			t.Fatalf("columns = %v, want %v", got, want)
		}
	}

	keyQueries, databaseQueries := 0, 0
	for _, query := range queries {
		if strings.Contains(query, "information_schema.table_constraints") {
			keyQueries++
		}
		if strings.EqualFold(query, "SELECT CURRENT_DATABASE()") {
			databaseQueries++
		}
	}
	if keyQueries != 1 || databaseQueries != 0 {
		t.Fatalf("got %d key and %d current-database queries, want 1 and 0: %q", keyQueries, databaseQueries, queries)
	}
}
