package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sso/internal/domain/models"
	"sso/internal/storage"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type Storage struct {
	db *sqlx.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.postgres.New"

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("%s:%s", op, "dbURL is required")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("%s:%w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveUser(
	ctx context.Context,
	uuid, email string,
	passHash []byte,
) (err error) {
	const op = "storage.postgres.SaveUser"

	query := `
		INSERT
		INTO users_auth
		(uuid,email,is_verificated,pass_hash)
		VALUES ($1,$2,$3,$4)
		`

	if _, err := s.db.Exec(query, uuid, email, true, passHash); err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%s:%w", op, storage.ErrUserExists)
		}
		return fmt.Errorf("%s:%w", op, err)
	}
	return nil
}

func (s *Storage) User(
	ctx context.Context,
	email string,
) (models.User, error) {
	const op = "storage.postgres.User"

	query := `
		SELECT uuid,pass_hash
		FROM users_auth
		WHERE email=$1 and is_verificated=true`
	var u models.User
	if err := s.db.Get(&u, query, email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s:%w", op, storage.ErrUserNotFound)
		}
		return models.User{}, fmt.Errorf("%s:%w", op, err)
	}
	return u, nil
}

func MustLoad() *Storage {
	connString := os.Getenv("DB_URL")
	if connString == "" {
		panic("connString is required")
	}
	storage, err := New(connString)
	if err != nil {
		panic(err)
	}
	return storage
}
