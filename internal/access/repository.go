package access

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) ListAccounts(ctx context.Context) ([]UserAccount, error) {
	const query = `
SELECT id, login, password_hash, role, headquarters_id, vk_peer_id, is_active
FROM user_account
ORDER BY CASE role WHEN 'central_admin' THEN 0 ELSE 1 END, id ASC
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
		account, err := scanUserAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *Repository) GetAccount(ctx context.Context, id int64) (UserAccount, error) {
	const query = `
SELECT id, login, password_hash, role, headquarters_id, vk_peer_id, is_active
FROM user_account
WHERE id = $1
`

	var (
		account  UserAccount
		vkPeerID sql.NullInt64
	)
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&vkPeerID,
		&account.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserAccount{}, ErrAccountNotFound
		}
		return UserAccount{}, err
	}
	if vkPeerID.Valid {
		account.VKPeerID = &vkPeerID.Int64
	}

	return account, nil
}

func (r *Repository) CreateAccount(ctx context.Context, login, passwordHash string, role Role, headquartersID int64, vkPeerID *int64) (UserAccount, error) {
	const query = `
INSERT INTO user_account (login, password_hash, role, headquarters_id, vk_peer_id, is_active)
VALUES ($1, $2, $3, $4, $5, TRUE)
RETURNING id, login, password_hash, role, headquarters_id, vk_peer_id, is_active
`

	var (
		account  UserAccount
		dbPeerID sql.NullInt64
	)
	if err := r.db.QueryRowContext(ctx, query, login, passwordHash, role, headquartersID, vkPeerID).Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&dbPeerID,
		&account.IsActive,
	); err != nil {
		if isAccessUniqueViolation(err) {
			return UserAccount{}, ErrAccountLoginExists
		}
		return UserAccount{}, err
	}
	if dbPeerID.Valid {
		account.VKPeerID = &dbPeerID.Int64
	}

	return account, nil
}

func (r *Repository) UpdateAccount(ctx context.Context, id int64, login string, passwordHash *string, vkPeerID *int64, isActive bool) (UserAccount, error) {
	const query = `
UPDATE user_account
SET login = $2,
    password_hash = COALESCE($3, password_hash),
    vk_peer_id = $4,
    is_active = $5
WHERE id = $1
RETURNING id, login, password_hash, role, headquarters_id, vk_peer_id, is_active
`

	var (
		account  UserAccount
		dbPeerID sql.NullInt64
	)
	if err := r.db.QueryRowContext(ctx, query, id, login, passwordHash, vkPeerID, isActive).Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&dbPeerID,
		&account.IsActive,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserAccount{}, ErrAccountNotFound
		}
		if isAccessUniqueViolation(err) {
			return UserAccount{}, ErrAccountLoginExists
		}
		return UserAccount{}, err
	}
	if dbPeerID.Valid {
		account.VKPeerID = &dbPeerID.Int64
	}

	return account, nil
}

func (r *Repository) CountActiveCentralAdmins(ctx context.Context) (int, error) {
	const query = `
SELECT COUNT(*)
FROM user_account ua
JOIN headquarters h ON h.id = ua.headquarters_id
WHERE ua.role = 'central_admin'
  AND ua.is_active = TRUE
  AND h.kind = 'central'
`

	var count int
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *Repository) FindCentralHeadquartersID(ctx context.Context) (int64, error) {
	const query = `
SELECT id
FROM headquarters
WHERE kind = 'central'
LIMIT 1
`

	var headquartersID int64
	if err := r.db.QueryRowContext(ctx, query).Scan(&headquartersID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidAccount
		}
		return 0, err
	}

	return headquartersID, nil
}

func (r *Repository) RegionalHeadquartersExists(ctx context.Context, headquartersID int64) (bool, error) {
	const query = `
SELECT EXISTS(
    SELECT 1
    FROM headquarters
    WHERE id = $1
      AND kind = 'regional'
)
`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, headquartersID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *Repository) GetHeadquartersName(ctx context.Context, headquartersID int64) (string, error) {
	const query = `
SELECT name
FROM headquarters
WHERE id = $1
`

	var name string
	if err := r.db.QueryRowContext(ctx, query, headquartersID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrInvalidAccount
		}
		return "", err
	}

	return name, nil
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
		account, err := scanActiveUserAccount(rows)
		if err != nil {
			return nil, err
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
		account, err := scanActiveUserAccount(rows)
		if err != nil {
			return nil, err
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
		account, err := scanActiveUserAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

type activeUserAccountScanner interface {
	Scan(dest ...any) error
}

func scanActiveUserAccount(scanner activeUserAccountScanner) (UserAccount, error) {
	var (
		account  UserAccount
		vkPeerID sql.NullInt64
	)
	if err := scanner.Scan(
		&account.ID,
		&account.Login,
		&account.Role,
		&account.HeadquartersID,
		&vkPeerID,
		&account.IsActive,
	); err != nil {
		return UserAccount{}, err
	}
	if vkPeerID.Valid {
		account.VKPeerID = &vkPeerID.Int64
	}

	return account, nil
}

func scanUserAccount(scanner activeUserAccountScanner) (UserAccount, error) {
	var (
		account  UserAccount
		vkPeerID sql.NullInt64
	)
	if err := scanner.Scan(
		&account.ID,
		&account.Login,
		&account.PasswordHash,
		&account.Role,
		&account.HeadquartersID,
		&vkPeerID,
		&account.IsActive,
	); err != nil {
		return UserAccount{}, err
	}
	if vkPeerID.Valid {
		account.VKPeerID = &vkPeerID.Int64
	}

	return account, nil
}

func isAccessUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
