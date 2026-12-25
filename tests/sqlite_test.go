package sqlxkit_test

import (
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/munenari/sqlxkit"
	"github.com/munenari/sqlxkit/sqlxtest"
)

func TestSQLite(t *testing.T) {
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	sqliteQueries := sqlxkit.NewRegistry()
	qCreateUser = sqliteQueries.One[User]("CreateUser", `
		INSERT INTO users (id, email, name, created_at)
		VALUES (:id, :email, :name, :created_at)
		RETURNING id, email, name, created_at`,
		User{ID: "u-dummy", Email: "dummy@example.com", Name: "Dummy", CreatedAt: 1},
	)
	sqlxtest.AssertExplain(t, db, sqliteQueries)
}
