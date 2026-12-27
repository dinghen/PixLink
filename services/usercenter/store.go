package usercenter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	mysqldriver "github.com/go-sql-driver/mysql"
)

var ErrUsernameTaken = errors.New("username already exists")

type Account struct {
	ID           int64
	Name         string
	AvatarURL    string
	PasswordHash string
}

type Store interface {
	GetByUsername(ctx context.Context, username string) (*Account, error)
	CreateUser(ctx context.Context, username, passwordHash, name string, now int64) (*Account, error)
}

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

const ensureUserTableSQL = "CREATE TABLE IF NOT EXISTS `user` (" +
	"`id` bigint NOT NULL AUTO_INCREMENT," +
	"`username` varchar(255) DEFAULT NULL," +
	"`phone` varchar(255) DEFAULT NULL," +
	"`name` varchar(255) NOT NULL DEFAULT ''," +
	"`avatar_url` varchar(255) NOT NULL DEFAULT ''," +
	"`email` varchar(255) DEFAULT NULL," +
	"`pwd` varchar(255) NOT NULL DEFAULT ''," +
	"`state` int NOT NULL DEFAULT '0'," +
	"`create_at` bigint NOT NULL DEFAULT '0'," +
	"PRIMARY KEY (`id`)," +
	"UNIQUE KEY `unique_username` (`username`)," +
	"UNIQUE KEY `unique_email` (`email`)," +
	"UNIQUE KEY `unique_phone` (`phone`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"

func (s *MySQLStore) EnsureSchema(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, ensureUserTableSQL); err != nil {
		return fmt.Errorf("ensure user table: %w", err)
	}
	return nil
}

func (s *MySQLStore) GetByUsername(ctx context.Context, username string) (*Account, error) {
	row := s.db.QueryRowContext(ctx, "SELECT `id`, `name`, `avatar_url`, `pwd` FROM `user` WHERE `username` = ? LIMIT 1", username)
	account := new(Account)
	err := row.Scan(&account.ID, &account.Name, &account.AvatarURL, &account.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return account, nil
}

func (s *MySQLStore) CreateUser(ctx context.Context, username, passwordHash, name string, now int64) (*Account, error) {
	result, err := s.db.ExecContext(ctx,
		"INSERT INTO `user` (`username`, `name`, `avatar_url`, `pwd`, `state`, `create_at`) VALUES (?, ?, '', ?, 1, ?)",
		username, name, passwordHash, now)
	if err != nil {
		var mysqlErr *mysqldriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrUsernameTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("read new user id: %w", err)
	}
	return &Account{ID: id, Name: name, PasswordHash: passwordHash}, nil
}
