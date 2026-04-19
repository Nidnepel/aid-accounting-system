package access

import (
	"context"
	"database/sql"
)

// Repository loads persisted user accounts from PostgreSQL via database/sql.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByLogin(ctx context.Context, login string) (UserAccount, error) {
	const query = `
SELECT id, login, password_hash, role, headquarters_id, is_active
FROM user_account
WHERE login = $1
`

	var account UserAccount
	err := r.db.QueryRowContext(ctx, query, login).Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&account.IsActive,
	)
	if err != nil {
		return UserAccount{}, err
	}

	return account, nil
}
