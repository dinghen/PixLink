package mysql

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/dinghen/PixLink/pkg/config"
)

// Open constructs a MySQL handle. Call PingContext when startup must verify
// connectivity, and let the caller own the handle's lifetime.
func Open(cnf *config.Config) (*sql.DB, error) {
	if cnf == nil {
		return nil, fmt.Errorf("mysql config is nil")
	}
	if cnf.Mysql.DSN == "" {
		return nil, fmt.Errorf("mysql DSN is empty")
	}
	db, err := sql.Open("mysql", cnf.Mysql.DSN)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(cnf.Mysql.MaxOpenConn)
	db.SetMaxIdleConns(cnf.Mysql.MaxIdleConn)
	db.SetConnMaxLifetime(time.Second * time.Duration(cnf.Mysql.MaxLifeTime))
	return db, nil
}
