package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
)

var DB *sql.DB

// Init opens the SQLite database and creates required tables using raw SQL (no ORM).
func Init(path string) error {
	middleware.Log("backend", "info", "db", "initialising sqlite database")

	var err error
	DB, err = sql.Open("sqlite3", path)
	if err != nil {
		middleware.Log("backend", "fatal", "db", fmt.Sprintf("failed to open database: %v", err))
		return err
	}

	if err = DB.Ping(); err != nil {
		middleware.Log("backend", "fatal", "db", fmt.Sprintf("database ping failed: %v", err))
		return err
	}

	if err = createTables(); err != nil {
		return err
	}

	middleware.Log("backend", "info", "db", "database initialised successfully")
	return nil
}

func createTables() error {
	middleware.Log("backend", "debug", "db", "creating tables if not exist")

	_, err := DB.Exec(`CREATE TABLE IF NOT EXISTS notifications (
		id        TEXT PRIMARY KEY,
		type      TEXT NOT NULL,
		message   TEXT NOT NULL,
		timestamp TEXT NOT NULL
	)`)
	if err != nil {
		middleware.Log("backend", "fatal", "db", fmt.Sprintf("failed to create notifications table: %v", err))
		return err
	}

	_, err = DB.Exec(`CREATE TABLE IF NOT EXISTS student_notifications (
		student_id      TEXT NOT NULL,
		notification_id TEXT NOT NULL,
		sent_at         DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (student_id, notification_id)
	)`)
	if err != nil {
		middleware.Log("backend", "fatal", "db", fmt.Sprintf("failed to create student_notifications table: %v", err))
		return err
	}

	return nil
}
