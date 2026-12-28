package sqlxtest

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/munenari/sqlxkit"
)

func AssertExplain(t *testing.T, tx sqlx.ExtContext, reg *sqlxkit.Registry) {
	t.Helper()
	for _, res := range reg.ExplainAll(t.Context(), tx) {
		t.Run(res.Name, func(t *testing.T) {
			if res.Err != nil {
				t.Fatalf("explain failed: %v\nsql: %s\nargs: %#v", res.Err, res.ReboundSQL, res.Args)
			}
		})
	}
}

func WithRollbackTx(t *testing.T, db *sqlx.DB, fn func(ctx context.Context, tx *sqlx.Tx)) {
	t.Helper()
	ctx := t.Context()
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()
	fn(ctx, tx)
}
