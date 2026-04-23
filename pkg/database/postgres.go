package database

import (
	"database/sql"
	logger "test/pkg/loger"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"test/config"
)

func NewPostgres(cfg *config.Config) *sql.DB {
	dsn := cfg.GetDSN()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Log.Fatal("Failed to open database: ", zap.Error(err))
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Проверка подключения
	if err := db.Ping(); err != nil {
		logger.Log.Fatal("Cannot connect to database: ", zap.Error(err))
	}

	logger.Log.Info("Successfully connected to PostgreSQL")
	return db
}

func CreateDatabaseIfNotExists(cfg *config.Config) error {

	dsn := cfg.GetDSNWithoutDB()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`
	err = db.QueryRow(query, cfg.DBName).Scan(&exists)
	if err != nil {
		return err
	}

	if !exists {
		_, err = db.Exec("CREATE DATABASE " + cfg.DBName)
		if err != nil {
			return err
		}
		logger.Log.Info("Database %s created successfully", zap.String("dbName", cfg.DBName))
	}

	return nil
}
