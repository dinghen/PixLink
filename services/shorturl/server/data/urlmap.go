package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/dinghen/PixLink/pkg/utils"
	mysqldriver "github.com/go-sql-driver/mysql"
)

const (
	publicTable  = "url_map"
	privateTable = "url_map_user"
)

var ErrNotFound = errors.New("url mapping not found")
var ErrDuplicateMapping = errors.New("URL mapping already exists")

type UrlMapEntity struct {
	ShortKey    string
	ID          int64
	UserID      int64
	OriginalUrl string
	Times       int64
	UpdateAt    int64
	CreateAt    int64
}

type UrlMapData interface {
	GetByOriginal(context.Context, string) (*UrlMapEntity, error)
	Create(context.Context, string, int64) (*UrlMapEntity, error)
	IncrementTimes(context.Context, int64, int64, int64) error
	GetByID(context.Context, int64) (*UrlMapEntity, error)
}

type UrlMapDataFactory interface {
	NewUrlMapData(isPublic bool, userID int64) UrlMapData
}

type urlMapDataFactory struct {
	db *sql.DB
}

func NewUrlMapDataFactory(db *sql.DB) UrlMapDataFactory {
	return &urlMapDataFactory{db: db}
}

func (f *urlMapDataFactory) NewUrlMapData(isPublic bool, userID int64) UrlMapData {
	table := publicTable
	if !isPublic {
		table = privateTable
	}
	return &urlMapData{db: f.db, table: table, isPublic: isPublic, userID: userID}
}

type urlMapData struct {
	db       *sql.DB
	table    string
	isPublic bool
	userID   int64
}

func (d *urlMapData) GetByOriginal(ctx context.Context, originalURL string) (*UrlMapEntity, error) {
	query := fmt.Sprintf("SELECT id, short_key, original_url FROM %s WHERE original_url = ?", d.table)
	args := []any{originalURL}
	if !d.isPublic {
		query += " AND user_id = ?"
		args = append(args, d.userID)
	}
	query += " LIMIT 1"

	entity := new(UrlMapEntity)
	if !d.isPublic {
		entity.UserID = d.userID
	}
	err := d.db.QueryRowContext(ctx, query, args...).Scan(&entity.ID, &entity.ShortKey, &entity.OriginalUrl)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find URL mapping: %w", err)
	}
	return entity, nil
}

func (d *urlMapData) Create(ctx context.Context, originalURL string, now int64) (*UrlMapEntity, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin URL mapping transaction: %w", err)
	}
	defer tx.Rollback()

	query := fmt.Sprintf("INSERT INTO %s (create_at, update_at) VALUES (?, ?)", d.table)
	args := []any{now, now}
	if !d.isPublic {
		query = fmt.Sprintf("INSERT INTO %s (user_id, create_at, update_at) VALUES (?, ?, ?)", d.table)
		args = []any{d.userID, now, now}
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, wrapDuplicate(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("read URL mapping ID: %w", err)
	}
	entity := &UrlMapEntity{
		ID:          id,
		UserID:      d.userID,
		ShortKey:    utils.ToBase62(id),
		OriginalUrl: originalURL,
		CreateAt:    now,
		UpdateAt:    now,
	}
	query = fmt.Sprintf("UPDATE %s SET short_key = ?, original_url = ?, update_at = ? WHERE id = ?", d.table)
	args = []any{entity.ShortKey, entity.OriginalUrl, entity.UpdateAt, entity.ID}
	if !d.isPublic {
		query += " AND user_id = ?"
		args = append(args, d.userID)
	}
	updated, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, wrapDuplicate(err)
	}
	if rows, err := updated.RowsAffected(); err != nil {
		return nil, fmt.Errorf("check URL mapping update: %w", err)
	} else if rows != 1 {
		return nil, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, wrapDuplicate(err)
	}
	return entity, nil
}

func wrapDuplicate(err error) error {
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return fmt.Errorf("%w: %v", ErrDuplicateMapping, err)
	}
	return fmt.Errorf("persist URL mapping: %w", err)
}

func (d *urlMapData) GetByID(ctx context.Context, id int64) (*UrlMapEntity, error) {
	query := fmt.Sprintf("SELECT id, user_id, short_key, original_url, times, create_at, update_at FROM %s WHERE id = ?", d.table)
	args := []any{id}
	if d.isPublic {
		query = fmt.Sprintf("SELECT id, 0, short_key, original_url, times, create_at, update_at FROM %s WHERE id = ?", d.table)
	} else {
		query += " AND user_id = ?"
		args = append(args, d.userID)
	}
	entity := new(UrlMapEntity)
	err := d.db.QueryRowContext(ctx, query, args...).Scan(
		&entity.ID, &entity.UserID, &entity.ShortKey, &entity.OriginalUrl,
		&entity.Times, &entity.CreateAt, &entity.UpdateAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get URL mapping: %w", err)
	}
	return entity, nil
}

func (d *urlMapData) IncrementTimes(ctx context.Context, id, delta, now int64) error {
	query := fmt.Sprintf("UPDATE %s SET times = times + ?, update_at = ? WHERE id = ?", d.table)
	args := []any{delta, now, id}
	if !d.isPublic {
		query += " AND user_id = ?"
		args = append(args, d.userID)
	}
	result, err := d.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("increment URL visits: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("check visit counter update: %w", err)
	} else if rows == 0 {
		return ErrNotFound
	}
	return nil
}
