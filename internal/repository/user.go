package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID            string
	Email         string
	Role          string
	EmailVerified bool
	CreatedAt     time.Time
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	var user User

	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO users (email, password_hash)
		 VALUES ($1, $2)
		 RETURNING id, email, role, email_verified, created_at`,
		email,
		passwordHash,
	).Scan(&user.ID, &user.Email, &user.Role, &user.EmailVerified, &user.CreatedAt)

	return user, err
}
