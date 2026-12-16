package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    string
}

type UserRepository struct{ db *pgxpool.Pool }

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(ctx context.Context, name, email, passwordHash string) (*User, error) {
	var u User

	err := r.db.QueryRow(ctx, `
		INSERT INTO users(name, email, password_hash)
		VALUES($1,$2,$3)
		RETURNING id, name, email, created_at
	`,
		name, email, passwordHash,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &u, nil

}

// func (r *UserRepository) GetUsers(ctx context.Context) ([]*User, error) {
// 	// r.db.Query(ctx,
// 	// 	`SELECT * FROM users`,
// 	// )
// 	//
// }
