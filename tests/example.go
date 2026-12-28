package sqlxkit_test

import (
	"strings"

	"github.com/google/uuid"
	"github.com/munenari/sqlxkit"
)

var Queries = sqlxkit.NewRegistry()

var (
	qAllUser = Queries.All[User]("AllUser", `
		SELECT * FROM users`,
		sqlxkit.NoArg,
	)

	qCreateUser = Queries.One[User]("CreateUser", `
		INSERT INTO users (id, email, name, created_at, ref_id)
		VALUES (:id, :email, :name, :created_at, :ref_id)
		RETURNING id, email, name, created_at, ref_id`,
		User{ID: "u-dummy", Email: "dummy@example.com", Name: "Dummy", CreatedAt: 1, RefID: nil},
		User{ID: "u-dummy", Email: "dummy@example.com", Name: "Dummy", CreatedAt: 1, RefID: new(uuid.New())},
	)

	qFindUserByEmail = Queries.One[User]("FindUserByEmail",
		`SELECT id, email, name, created_at, ref_id FROM users WHERE email = :email`,
		emailArg{Email: "dummy@example.com"},
	)

	qFindUserByRefID = Queries.One[User]("FindUserByRefID",
		`SELECT id, email, name, created_at, ref_id FROM users WHERE ref_id = :ref_id`,
		refIDArg{RefID: nil},
		refIDArg{RefID: new(uuid.New())},
	)

	qSearchUsers = Queries.BuildAll[User]("SearchUsers",
		func(f UserFilter) string {
			var conds []string
			if f.Email != "" {
				conds = append(conds, "email = :email")
			}
			if len(f.IDs) > 0 {
				conds = append(conds, "id IN (:ids)")
			}
			where := ""
			if len(conds) > 0 {
				where = "WHERE " + strings.Join(conds, " AND ")
			}

			orderBy := "ORDER BY created_at DESC"
			switch f.Sort {
			case SortCreatedAsc:
				orderBy = "ORDER BY created_at ASC"
			case SortEmailAsc:
				orderBy = "ORDER BY email ASC"
			}

			limit := ""
			if f.Limit > 0 {
				limit = "LIMIT :limit"
			}
			return strings.Join([]string{
				"SELECT id, email, name, created_at, ref_id",
				"FROM users",
				where,
				orderBy,
				limit,
			}, "\n")
		},
		UserFilter{},
		UserFilter{Email: "a@example.com", IDs: []string{"u-1", "u-2"}, Sort: SortCreatedAsc, Limit: 10},
		UserFilter{Sort: SortEmailAsc},
	)

	qSaveAuthCode = Queries.Exec("SaveAuthCode",
		`INSERT INTO auth_codes (code, user_id, expires_at) VALUES (:code, :user_id, :expires_at)`,
		AuthCode{Code: "c-dummy", UserID: "u-dummy", ExpiresAt: 1},
	)

	qLockAuthCode = Queries.One[AuthCode]("LockAuthCode", `
		SELECT code, user_id, expires_at
		FROM auth_codes
		WHERE code = :code AND expires_at > :now
		FOR UPDATE`,
		codeNowArg{Code: "c-dummy", Now: 1},
	)

	qConsumeAuthCode = Queries.One[AuthCode]("ConsumeAuthCode", `
		DELETE FROM auth_codes
		WHERE code = :code AND expires_at > :now
		RETURNING code, user_id, expires_at`,
		codeNowArg{Code: "c-dummy", Now: 1},
	)

	qDeleteExpiredCodes = Queries.All[string]("DeleteExpiredCodes",
		`DELETE FROM auth_codes WHERE expires_at <= :now RETURNING code`,
		nowArg{Now: 1},
	)
)
