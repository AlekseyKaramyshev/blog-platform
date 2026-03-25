package repository

import (
	"database/sql"
	"fmt"
	"time"

	"blog-platform/internal/models"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	query := `
        INSERT INTO users (email, password, created_at, updated_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `
	now := time.Now()
	err := r.db.QueryRow(query, user.Email, user.Password, now, now).Scan(&user.ID)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	return nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	query := "SELECT id, email, password, created_at, updated_at FROM users WHERE email = $1"
	err := r.db.Get(&user, query, email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	var user models.User
	query := "SELECT id, email, password, created_at, updated_at FROM users WHERE id = $1"
	err := r.db.Get(&user, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}
