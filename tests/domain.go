package sqlxkit_test

import "github.com/google/uuid"

type User struct {
	ID        string     `db:"id"`
	Email     string     `db:"email"`
	Name      string     `db:"name"`
	CreatedAt int64      `db:"created_at"`
	RefID     *uuid.UUID `db:"ref_id"`
}

type AuthCode struct {
	Code      string `db:"code"`
	UserID    string `db:"user_id"`
	ExpiresAt int64  `db:"expires_at"`
}

type emailArg struct {
	Email string `db:"email"`
}

type refIDArg struct {
	RefID *uuid.UUID `db:"ref_id"`
}

type codeNowArg struct {
	Code string `db:"code"`
	Now  int64  `db:"now"`
}

type nowArg struct {
	Now int64 `db:"now"`
}

type UserSort string

const (
	SortCreatedDesc UserSort = "created_desc"
	SortCreatedAsc  UserSort = "created_asc"
	SortEmailAsc    UserSort = "email_asc"
)

type UserFilter struct {
	Email string   `db:"email"`
	IDs   []string `db:"ids"`
	Sort  UserSort `db:"-"`
	Limit int      `db:"limit"`
}
