package db

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	"github.com/rotisserie/eris"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, eris.Wrapf(err, "create database directory")
	}
	database, err := gorm.Open(sqlite.Open(path), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, eris.Wrapf(err, "open sqlite database")
	}
	connection, err := database.DB()
	if err != nil {
		return nil, eris.Wrapf(err, "get database connection")
	}
	connection.SetMaxOpenConns(1)
	if err := migrate(connection); err != nil {
		_ = connection.Close()
		return nil, eris.Wrapf(err, "migrate database")
	}
	return database, nil
}

//go:embed migrations/*.sql
var migrations embed.FS

func migrate(connection *sql.DB) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, connection, files)
	if err != nil {
		return err
	}
	_, err = provider.Up(context.Background())
	return err
}
