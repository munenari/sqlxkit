package sqlxkit

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type ExplainResult struct {
	Name       string
	ReboundSQL string
	Args       []any
	Err        error
}

func (r *Registry) ExplainAll(ctx context.Context, ext sqlx.ExtContext) []ExplainResult {
	r.mu.RLock()
	snapshot := append([]explainCase{}, r.cases...)
	r.mu.RUnlock()

	results := make([]ExplainResult, 0, len(snapshot))
	for _, tc := range snapshot {
		rawSQL, arg := tc.build()
		rebound, args, err := Bind(ext, rawSQL, arg)
		if err != nil {
			results = append(results, ExplainResult{Name: tc.name, ReboundSQL: rawSQL, Err: fmt.Errorf("bind: %w", err)})
			continue
		}
		rows, err := ext.QueryContext(ctx, explainPrefix(ext.DriverName())+rebound, args...)
		if err == nil {
			_ = rows.Close()
		}
		results = append(results, ExplainResult{Name: tc.name, ReboundSQL: rebound, Args: args, Err: err})
	}
	return results
}

func explainPrefix(driverName string) string {
	switch driverName {
	case "sqlite", "sqlite3":
		return "EXPLAIN QUERY PLAN "
	default:
		return "EXPLAIN "
	}
}
