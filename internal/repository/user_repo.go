package repository

import (
	"context"
	"database/sql"
	"secureapp/internal/logger"

	"secureapp/internal/domain"
)

type UserRepo struct {
	conn *sql.DB // TODO: conexão padrão com o banco
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{conn: db}
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	logger.Log("DB_GET_USER_BY_EMAIL", 0, map[string]interface{}{"email": email})

	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = $1
		LIMIT 1
	`
	row := r.conn.QueryRowContext(ctx, query, email)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.Created)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
