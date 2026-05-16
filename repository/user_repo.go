package repository

import (
	"database/sql"
	"time"

	"github.com/user/go-jwt-auth/models"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(u *models.User) error {
	q := `INSERT INTO users (username, email, password, created_at) VALUES ($1,$2,$3,$4) RETURNING id`
	return r.db.QueryRow(q, u.Username, u.Email, u.Password, time.Now()).Scan(&u.ID)
}

func (r *UserRepo) GetByEmail(email string) (*models.User, error) {
	u := &models.User{}
	q := `SELECT id, username, email, password, created_at FROM users WHERE email=$1`
	err := r.db.QueryRow(q, email).Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}
