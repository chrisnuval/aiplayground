package repository

import (
	"context"
	"database/sql"

	"example.com/app/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (*domain.User, error) {
	const query = `
		INSERT INTO users (name, email, city)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	var userID int64
	err := r.db.QueryRowContext(ctx, query, user.Name, user.Email, user.City).Scan(&userID)
	if err != nil {
		return nil, fmt.Errorf("executing query: %w", err)
	}

	user.ID = userID
	return &user, nil
}

func (r *UserRepository) Update(ctx context.Context, user domain.User) error {
	const query = `
		UPDATE users
		SET name = $1, email = $2, city = $3
		WHERE id = $4
	`

	res, err := r.db.ExecContext(ctx, query, user.Name, user.Email, user.City, user.ID)
	if err != nil {
		return fmt.Errorf("executing query: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *UserRepository) Get(ctx context.Context, userID int64) (*domain.User, error) {
	const query = `
		SELECT id, name, email, city
		FROM users
		WHERE id = $1
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&user.ID, &user.Name, &user.Email, &user.City)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("executing query: %w", err)
	}

	return &user, nil
}
