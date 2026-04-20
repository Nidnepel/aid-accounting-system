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
SELECT id, login, password_hash, role, headquarters_id, vk_peer_id, is_active
FROM user_account
WHERE login = $1
`

	var account UserAccount
	var vkPeerID sql.NullInt64
	err := r.db.QueryRowContext(ctx, query, login).Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&vkPeerID,
		&account.IsActive,
	)
	if err != nil {
		return UserAccount{}, err
	}
	if vkPeerID.Valid {
		account.VKPeerID = &vkPeerID.Int64
	}

	return account, nil
}

func (r *Repository) ListCentralAdminsByHeadquarters(ctx context.Context, headquartersID int64) ([]UserAccount, error) {
	const query = `
SELECT id, login, role, headquarters_id, vk_peer_id, is_active
FROM user_account
WHERE headquarters_id = $1
  AND role = 'central_admin'
  AND is_active = TRUE
ORDER BY id ASC
`

	rows, err := r.db.QueryContext(ctx, query, headquartersID)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	accounts := make([]UserAccount, 0)
	for rows.Next() {
		var account UserAccount
		var vkPeerID sql.NullInt64
		if err := rows.Scan(
			&account.ID,
			&account.Login,
			&account.Role,
			&account.HeadquartersID,
			&vkPeerID,
			&account.IsActive,
		); err != nil {
			return nil, err
		}
		if vkPeerID.Valid {
			account.VKPeerID = &vkPeerID.Int64
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *Repository) ListCentralAdminsAtCentralHeadquarters(ctx context.Context) ([]UserAccount, error) {
	const query = `
SELECT ua.id, ua.login, ua.role, ua.headquarters_id, ua.vk_peer_id, ua.is_active
FROM user_account ua
JOIN headquarters h ON h.id = ua.headquarters_id
WHERE h.kind = 'central'
  AND ua.role = 'central_admin'
  AND ua.is_active = TRUE
ORDER BY ua.id ASC
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	accounts := make([]UserAccount, 0)
	for rows.Next() {
		var account UserAccount
		var vkPeerID sql.NullInt64
		if err := rows.Scan(
			&account.ID,
			&account.Login,
			&account.Role,
			&account.HeadquartersID,
			&vkPeerID,
			&account.IsActive,
		); err != nil {
			return nil, err
		}
		if vkPeerID.Valid {
			account.VKPeerID = &vkPeerID.Int64
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *Repository) ListRegionalAdminsByHeadquarters(ctx context.Context, headquartersID int64) ([]UserAccount, error) {
	const query = `
SELECT id, login, role, headquarters_id, vk_peer_id, is_active
FROM user_account
WHERE headquarters_id = $1
  AND role = 'regional_admin'
  AND is_active = TRUE
ORDER BY id ASC
`

	rows, err := r.db.QueryContext(ctx, query, headquartersID)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	accounts := make([]UserAccount, 0)
	for rows.Next() {
		var account UserAccount
		var vkPeerID sql.NullInt64
		if err := rows.Scan(
			&account.ID,
			&account.Login,
			&account.Role,
			&account.HeadquartersID,
			&vkPeerID,
			&account.IsActive,
		); err != nil {
			return nil, err
		}
		if vkPeerID.Valid {
			account.VKPeerID = &vkPeerID.Int64
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}
