sqlxkit
====

sqlxの軽量ラッパー

## 特徴

- `Named → In → Rebind` の強制
- クエリ事前登録
- 登録クエリの一括 `EXPLAIN` 検証
- 外部依存は `github.com/jmoiron/sqlx` のみ

## クイックスタート

### 1. クエリの登録

`sqlxkit.NewRegistry()` でレジストリを作成し、静的クエリ（`One` / `All` / `Exec`）や動的クエリ（`BuildOne` / `BuildAll` / `BuildExec`）を登録します。

```go
var Queries = sqlxkit.NewRegistry()

type User struct {
	ID        string `db:"id"`
	Email     string `db:"email"`
	Name      string `db:"name"`
	CreatedAt int64  `db:"created_at"`
}

type (
	emailArg struct {
		Email string `db:"email"`
	}
	UserFilter struct {
		IDs   []string `db:"ids"`
	}
)

var (
	qFindUserByEmail = Queries.One[User]("FindUserByEmail",
		`SELECT id, email, name, created_at FROM users WHERE email = :email`,
		emailArg{Email: "dummy@example.com"},
	)

	qCreateUser = Queries.One[User]("CreateUser", `
		INSERT INTO users (id, email, name, created_at)
		VALUES (:id, :email, :name, :created_at)
		RETURNING id, email, name, created_at`,
		User{ID: "user-1", Email: "dummy@example.com", Name: "Dummy", CreatedAt: 1},
	)

	qDeleteUser = Queries.Exec("DeleteUser",
		`DELETE FROM users WHERE email = :email`,
		emailArg{Email: "dummy@example.com"},
	)

	qSearchUsers = Queries.BuildAll[User]("SearchUsers",
		func(f UserFilter) string {
			var conds []string
			if len(f.IDs) > 0 {
				conds = append(conds, "id IN (:ids)")
			}
			where := ""
			if len(conds) > 0 {
				where = " WHERE " + strings.Join(conds, " AND ")
			}
			return "SELECT id, email, name, created_at FROM users" + where
		},
		UserFilter{},
		UserFilter{IDs: []string{"u-1", "u-2"}},
	)
)
```

### 2. クエリの実行

登録時に返された関数を、通常の Go 関数としてそのまま呼び出します。単発クエリには `*sqlx.DB`、トランザクション内では `*sqlx.Tx` を渡します。

```go
user, err := qFindUserByEmail(ctx, db, emailArg{Email: "alice@example.com"})
```

```go
tx, err := db.BeginTxx(ctx, nil)
if err != nil {
	return err
}
defer tx.Rollback()

created, err := qCreateUser(ctx, tx, User{
	ID: "u-1", Email: "alice@example.com", Name: "Alice", CreatedAt: 1700000000,
})
if err != nil {
	return err
}
return tx.Commit()
```

## テスト（`sqlxtest`）

`sqlxtest` サブパッケージを使うと、登録済み全クエリの `EXPLAIN` 検証を行います。

```go
func TestQueries_Explain(t *testing.T) {
	sqlxtest.AssertExplain(t, testDB, Queries)
}
```

### 結合テスト（`tests/`）の実行

Docker が起動している環境で以下を実行すると、`testcontainers-go` により PostgreSQL が自動起動し、`EXPLAIN` 検証およびロールバック実行テストが走ります。

```bash
cd tests
go test -v -race ./...
```

## License

MIT
