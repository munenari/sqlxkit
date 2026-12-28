package sqlxkit

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"reflect"
	"sync"

	"github.com/jmoiron/sqlx"
)

type Registry struct {
	mu    sync.RWMutex
	cases []explainCase
}

var (
	NoArg = struct{}{}
)

func NewRegistry() *Registry { return &Registry{} }

type explainCase struct {
	name  string
	build func() (string, any)
}

func (r *Registry) addCases[A any](name string, build func(A) string, first A, rest []A) {
	if r == nil {
		return
	}
	all := append([]A{first}, rest...)
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, c := range all {
		arg := c
		r.cases = append(r.cases, explainCase{
			name:  fmt.Sprintf("%s/case_%d", name, i),
			build: func() (string, any) { return build(arg), arg },
		})
	}
}

func (r *Registry) One[R, A any](name, sqlStr string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) (R, error) {
	return r.BuildOne[R](name, func(A) string { return sqlStr }, first, rest...)
}

func (r *Registry) BuildOne[R, A any](name string, build func(A) string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) (R, error) {
	r.addCases(name, build, first, rest)
	return func(ctx context.Context, ext sqlx.ExtContext, arg A) (R, error) {
		var dest R
		q, args, err := Bind(ext, build(arg), arg)
		if err != nil {
			return dest, err
		}
		err = sqlx.GetContext(ctx, ext, &dest, q, args...)
		return dest, err
	}
}

func (r *Registry) All[R, A any](name, sqlStr string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) ([]R, error) {
	return r.BuildAll[R](name, func(A) string { return sqlStr }, first, rest...)
}

func (r *Registry) BuildAll[R, A any](name string, build func(A) string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) ([]R, error) {
	r.addCases(name, build, first, rest)
	return func(ctx context.Context, ext sqlx.ExtContext, arg A) ([]R, error) {
		q, args, err := Bind(ext, build(arg), arg)
		if err != nil {
			return nil, err
		}
		dest := make([]R, 0)
		if err = sqlx.SelectContext(ctx, ext, &dest, q, args...); err != nil {
			return nil, err
		}
		return dest, nil
	}
}

func (r *Registry) Exec[A any](name, sqlStr string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) (sql.Result, error) {
	return r.BuildExec(name, func(A) string { return sqlStr }, first, rest...)
}

func (r *Registry) BuildExec[A any](name string, build func(A) string, first A, rest ...A) func(context.Context, sqlx.ExtContext, A) (sql.Result, error) {
	r.addCases(name, build, first, rest)
	return func(ctx context.Context, ext sqlx.ExtContext, arg A) (sql.Result, error) {
		q, args, err := Bind(ext, build(arg), arg)
		if err != nil {
			return nil, err
		}
		return ext.ExecContext(ctx, q, args...)
	}
}

func Bind(ext sqlx.ExtContext, query string, arg any) (string, []any, error) {
	if arg == nil {
		arg = NoArg
	}
	q, args, err := sqlx.Named(query, arg)
	if err != nil {
		return "", nil, err
	}
	if len(args) > 0 {
		normalizeNilValuers(args)
		q, args, err = sqlx.In(q, args...)
		if err != nil {
			return "", nil, err
		}
	}
	return ext.Rebind(q), args, nil
}

func Transaction(ctx context.Context, db *sqlx.DB, opts *sql.TxOptions, fn func(tx *sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, opts)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = fn(tx)
	if err != nil {
		return err
	}
	return tx.Commit()
}

var valuerType = reflect.TypeFor[driver.Valuer]()

func normalizeNilValuers(args []any) {
	for i, arg := range args {
		if arg == nil {
			continue
		}
		rv := reflect.ValueOf(arg)
		if rv.Kind() == reflect.Pointer && rv.IsNil() && rv.Type().Elem().Implements(valuerType) {
			args[i] = nil
		}
	}
}
