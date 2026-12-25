package sqlxkit_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/munenari/sqlxkit/sqlxtest"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testDB *sqlx.DB

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	ctr, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("sqlxkit_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.WithInitScripts("schema.sql"),
		postgres.BasicWaitStrategies(),
	)
	defer testcontainers.TerminateContainer(ctr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)
		return 1
	}

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "connection string: %v\n", err)
		return 1
	}

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect pgx: %v\n", err)
		return 1
	}
	defer db.Close()

	testDB = db
	return m.Run()
}

func TestPGX_ExplainAll(t *testing.T) {
	sqlxtest.AssertExplain(t, testDB, Queries)
}

func TestPGX_Execution(t *testing.T) {
	t.Run("Returning_ForUpdate_And_Consume", func(t *testing.T) {
		t.Parallel()
		sqlxtest.WithRollbackTx(t, testDB, func(ctx context.Context, tx *sqlx.Tx) {
			const now int64 = 1_700_000_000

			created, err := qCreateUser(ctx, tx, User{
				ID: "u-1", Email: "alice@example.com", Name: "Alice", CreatedAt: now,
			})
			if err != nil || created.ID != "u-1" {
				t.Fatalf("qCreateUser: got (%+v, %v)", created, err)
			}

			found, err := qFindUserByEmail(ctx, tx, emailArg{Email: "alice@example.com"})
			if err != nil || found != created {
				t.Fatalf("qFindUserByEmail: got (%+v, %v)", found, err)
			}

			if _, err := qSaveAuthCode(ctx, tx, AuthCode{Code: "valid", UserID: created.ID, ExpiresAt: now + 180}); err != nil {
				t.Fatalf("qSaveAuthCode: %v", err)
			}
			locked, err := qLockAuthCode(ctx, tx, codeNowArg{Code: "valid", Now: now})
			if err != nil || locked.Code != "valid" {
				t.Fatalf("qLockAuthCode: got (%+v, %v)", locked, err)
			}
			consumed, err := qConsumeAuthCode(ctx, tx, codeNowArg{Code: "valid", Now: now})
			if err != nil || consumed.Code != "valid" {
				t.Fatalf("qConsumeAuthCode(1st): got (%+v, %v)", consumed, err)
			}
			if _, err := qConsumeAuthCode(ctx, tx, codeNowArg{Code: "valid", Now: now}); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("qConsumeAuthCode(2nd): want sql.ErrNoRows, got %v", err)
			}

			_, _ = qSaveAuthCode(ctx, tx, AuthCode{Code: "exp-1", UserID: created.ID, ExpiresAt: now - 10})
			_, _ = qSaveAuthCode(ctx, tx, AuthCode{Code: "exp-2", UserID: created.ID, ExpiresAt: now - 5})
			deleted, err := qDeleteExpiredCodes(ctx, tx, nowArg{Now: now})
			if err != nil || len(deleted) != 2 || !slices.Contains(deleted, "exp-1") || !slices.Contains(deleted, "exp-2") {
				t.Fatalf("qDeleteExpiredCodes: got (%v, %v)", deleted, err)
			}
		})
	})

	t.Run("DynamicSearch_Where_In_Order_Limit", func(t *testing.T) {
		t.Parallel()
		sqlxtest.WithRollbackTx(t, testDB, func(ctx context.Context, tx *sqlx.Tx) {
			const now int64 = 1_700_000_000
			_, _ = qCreateUser(ctx, tx, User{ID: "u-1", Email: "b@example.com", Name: "Bob", CreatedAt: now - 10})
			_, _ = qCreateUser(ctx, tx, User{ID: "u-2", Email: "a@example.com", Name: "Alice", CreatedAt: now})

			asc, err := qSearchUsers(ctx, tx, UserFilter{
				IDs:  []string{"u-1", "u-2"},
				Sort: SortCreatedAsc,
			})
			if err != nil || len(asc) != 2 || asc[0].ID != "u-1" {
				t.Fatalf("SortCreatedAsc: got (%+v, %v)", asc, err)
			}

			desc, err := qSearchUsers(ctx, tx, UserFilter{Limit: 1})
			if err != nil || len(desc) != 1 || desc[0].ID != "u-2" {
				t.Fatalf("SortCreatedDesc+Limit: got (%+v, %v)", desc, err)
			}

			filtered, err := qSearchUsers(ctx, tx, UserFilter{Email: "a@example.com", Sort: SortEmailAsc})
			if err != nil || len(filtered) != 1 || filtered[0].Name != "Alice" {
				t.Fatalf("EmailFilter: got (%+v, %v)", filtered, err)
			}
		})
	})
}
