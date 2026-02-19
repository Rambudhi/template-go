package repositories

import (
	"context"
	"errors"

	"templateweb/internal/domain/entities"
	"templateweb/internal/infrastructure/postgres"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	Insert(ctx context.Context, tx *sqlx.Tx, newUser entities.User) error
	Update(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, update entities.UpdateUser) error
	Get(ctx context.Context, id uuid.UUID) (*entities.User, error)
	List(ctx context.Context, filter entities.FilterUser) ([]entities.User, error)
}

type userRepo struct {
	db *postgres.SQLDB
}

func NewUserRepository(db *postgres.SQLDB) UserRepository {
	if db == nil {
		panic("db is nil")
	}

	return &userRepo{db: db}
}

// Insert implements User.
func (r *userRepo) Insert(ctx context.Context, tx *sqlx.Tx, newUser entities.User) error {
	if tx == nil {
		return errors.New("userRepo.Insert tx is nil")
	}

	q := `
	INSERT INTO users
		(id, email, password, role, created_time, name, status, phone_number)
	VALUES
		(:id, :email, :password, :role, :created_time, :name, :status, :phone_number)
	`

	res, err := tx.NamedExecContext(ctx, q, newUser)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return errors.New("no row affected")
	}

	return nil
}

// UpdateOne implements User.
func (r *userRepo) Update(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, update entities.UpdateUser) error {
	if tx == nil {
		return errors.New("userRepo.Insert tx is nil")
	}

	q := `
	UPDATE users
	SET
		name = :name
		email = :email
	WHERE id = :id
	`

	bindStruct := struct {
		ID uuid.UUID `db:"id"`
		entities.UpdateUser
	}{
		ID:         id,
		UpdateUser: update,
	}
	res, err := tx.NamedExecContext(ctx, q, bindStruct)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return errors.New("no row affected")
	}

	return nil
}

// Get implements UserRepository.
func (r *userRepo) Get(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	q := `
	SELECT 
	id, email, password, role, created_time, updated_tiume, last_login, name, status, phone_number
	FROM users
	WHERE id = ?
	`
	q = r.db.Rebind(q)

	res := entities.User{}
	err := r.db.GetContext(ctx, &res, q, id)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// List implements UserRepository.
func (r *userRepo) List(ctx context.Context, filter entities.FilterUser) ([]entities.User, error) {
	q := `
	SELECT 
	id, email, password, role, created_time, updated_tiume, last_login, name, status, phone_number
	FROM users
	WHERE true
	`
	args := []any{}

	if filter.Keyword != "" {
		args = append(args, "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
		q += ` AND email ILIKE ? OR name ILIKE ? `
	}
	if filter.Email != "" {
		args = append(args, filter.Email)
		q += ` AND email = ? `
	}
	if filter.Name != "" {
		args = append(args, "%"+filter.Name+"%")
		q += ` AND name ILIKE ? `
	}
	if len(filter.Roles) > 0 {
		args = append(args, filter.Roles)
		q += ` AND role IN (?) `
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		q += ` AND status = ? `
	}

	filter.DefaultPagination()
	q += " ORDER BY eu.createdtime DESC OFFSET ? LIMIT ? "
	args = append(args, filter.Page, filter.Limit)

	q, args, err := sqlx.In(q, args...)
	if err != nil {
		return nil, err
	}
	q = r.db.Rebind(q)

	res := []entities.User{}
	err = r.db.SelectContext(ctx, &res, q, args...)
	if err != nil {
		return nil, err
	}
	return res, nil
}
