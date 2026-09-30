package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, u *User) error {
	query := `
	INSERT INTO users (first_name, last_name, email, phone, password_hash)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at`
	return r.db.QueryRow(ctx, query,
		u.FirstName, u.LastName, u.Email, u.Phone, u.PasswordHash,
	).Scan(&u.ID, &u.CreatedAt)
}

func (r *Repository) GetByIdentifier(ctx context.Context, identifier string) (*User, error) {
	query := `
	SELECT u.id, u.first_name, u.last_name, u.email, u.phone, u.password_hash,
	       u.company_id, c.name, c.owner_user_id, u.role, u.is_active, u.created_at
	FROM users u
	JOIN companies c ON c.id = u.company_id
	WHERE lower(u.email) = lower($1) OR u.phone = $1`
	var u User
	err := r.db.QueryRow(ctx, query, identifier).Scan(
		&u.ID, &u.FirstName, &u.LastName,
		&u.Email, &u.Phone, &u.PasswordHash, &u.CompanyID, &u.CompanyName,
		&u.AccountOwnerID, &u.Role, &u.IsActive, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (*User, error) {
	query := `
	SELECT u.id, u.first_name, u.last_name, u.email, u.phone, u.company_id,
	       c.name, c.owner_user_id, u.role, u.is_active, u.created_at
	FROM users u JOIN companies c ON c.id = u.company_id WHERE u.id = $1`
	var u User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.FirstName, &u.LastName,
		&u.Email, &u.Phone, &u.CompanyID, &u.CompanyName, &u.AccountOwnerID,
		&u.Role, &u.IsActive, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) ListByCompany(ctx context.Context, companyID int) ([]User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.first_name, u.last_name, u.email, u.phone, u.company_id,
		       c.name, c.owner_user_id, u.role, u.is_active, u.created_at
		FROM users u JOIN companies c ON c.id = u.company_id
		WHERE u.company_id = $1 ORDER BY u.created_at`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone,
			&u.CompanyID, &u.CompanyName, &u.AccountOwnerID, &u.Role, &u.IsActive,
			&u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) CreateCompanyUser(ctx context.Context, u *User) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (first_name, last_name, email, password_hash, company_id, role, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,TRUE)
		RETURNING id, created_at`, u.FirstName, u.LastName, u.Email, u.PasswordHash,
		u.CompanyID, u.Role).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return err
	}
	if u.Role == "manager" && u.Email != nil {
		_, err = r.db.Exec(ctx, `UPDATE managers m SET login_user_id=$1 FROM companies c
			WHERE c.id=$2 AND m.user_id=c.owner_user_id AND lower(m.email)=lower($3) AND m.login_user_id IS NULL`, u.ID, u.CompanyID, *u.Email)
	}
	return err
}

func (r *Repository) UpdateCompanyUser(ctx context.Context, companyID, id int, req UpdateRequest, passwordHash *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET
			first_name = COALESCE($3, first_name),
			last_name = COALESCE($4, last_name),
			role = COALESCE($5, role),
			is_active = COALESCE($6, is_active),
			password_hash = COALESCE($7, password_hash)
		WHERE company_id = $1 AND id = $2 AND role <> 'owner'`, companyID, id,
		req.FirstName, req.LastName, req.Role, req.IsActive, passwordHash)
	return err
}

func (r *Repository) UpdateCompanyName(ctx context.Context, companyID int, name string) error {
	_, err := r.db.Exec(ctx, `UPDATE companies SET name = $2 WHERE id = $1`, companyID, name)
	return err
}
