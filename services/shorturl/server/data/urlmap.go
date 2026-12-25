package data

import (
	"database/sql"
	"errors"

	"github.com/dinghen/PixLink/pkg/log"
)

type UrlMapEntity struct {
	ShortKey    string
	ID          int64
	OriginalUrl string
	UpdateAt    int64
	CreatAt     int64
}

type UrlMapData interface {
	GenerateID(int64, int64) (int64, error)
	GetByOriginal(url string) (*UrlMapEntity, error)
	Update(entity UrlMapEntity) error
	IncrementTimes(int64, int64, int64) error
	GetByID(id int64) (*UrlMapEntity, error)
}

type UrlMapDataFactory interface {
	NewUrlMapData(isPublic bool) UrlMapData
}

type UrlMapDataFactoryIml struct {
	log log.ILogger
	db  *sql.DB
}

func NewUrlMapDataFactory(logger log.ILogger, db *sql.DB) *UrlMapDataFactoryIml {
	return &UrlMapDataFactoryIml{
		log: logger,
		db:  db,
	}
}

func (f *UrlMapDataFactoryIml) NewUrlMapData(isPublic bool) UrlMapData {
	if isPublic {
		return &urlMapDataPublic{db: f.db}
	}
	return &urlMapDataPrivate{db: f.db}
}

func scanQriginalUrl(row *sql.Row) (*UrlMapEntity, error) {
	var original sql.NullString
	if err := row.Scan(&original); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	entity := &UrlMapEntity{}
	if original.Valid {
		entity.OriginalUrl = original.String
	}
	return entity, nil
}

// public
type urlMapDataPublic struct {
	db *sql.DB
}

func (p *urlMapDataPublic) GetByOriginal(url string) (*UrlMapEntity, error) {
	if url == "" {
		return nil, nil
	}
	row := p.db.QueryRow("select id, short_key from url_map where original_url = ?", url)
	var e UrlMapEntity
	if err := row.Scan(&e.ID, &e.ShortKey); err != nil {
		return nil, err
	}
	return &e, nil
}
func (p *urlMapDataPublic) GenerateID(int64, int64) (int64, error)   { return 0, nil }
func (p *urlMapDataPublic) Update(entity UrlMapEntity) error         { return nil }
func (p *urlMapDataPublic) IncrementTimes(int64, int64, int64) error { return nil }

func (p *urlMapDataPublic) GetByID(id int64) (*UrlMapEntity, error) {
	row := p.db.QueryRow("select original_url from url_map where id = ?", id)
	return scanQriginalUrl(row)
}

// private
type urlMapDataPrivate struct {
	db *sql.DB
}

func (p *urlMapDataPrivate) GenerateID(userID, now int64) (int64, error) {
	res, err := p.db.Exec(
		"insert into url_map_user (user_id,create_at,update_at)values(?,?,?)",
		userID, now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (p *urlMapDataPrivate) Update(e UrlMapEntity) error {
	_, err := p.db.Exec(
		"update url_map_user set short_key=?,original_url=?,update_at=? where id = ?",
		e.ShortKey, e.OriginalUrl, e.UpdateAt, e.ID,
	)
	return err
}

func (p *urlMapDataPrivate) IncrementTimes(id int64, delta int64, now int64) error {
	_, err := p.db.Exec(
		"update url_map_user set times = times + ?,update_at = ? where id = ?",
		delta, now, id,
	)
	return err
}
func (p *urlMapDataPrivate) GetByOriginal(url string) (*UrlMapEntity, error) { return nil, nil }

func (p *urlMapDataPrivate) GetByID(id int64) (*UrlMapEntity, error) {
	row := p.db.QueryRow("select original_url from url_map_user where id = ?", id)
	return scanQriginalUrl(row)
}
