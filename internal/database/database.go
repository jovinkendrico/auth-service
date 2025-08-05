package database

import (
	"database/sql"
	"log"

	"auth-service/internal/config"

	_ "github.com/lib/pq" // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

var DB *sql.DB

func InitDB(config *config.Config) (*sql.DB, error) {
	db, err := sql.Open(config.Database.Driver, config.Database.GetDSN())
	if err != nil {
		return nil, err
	}

	// Set connection pool settings for better performance
	db.SetMaxOpenConns(config.Database.MaxConns)
	db.SetMaxIdleConns(config.Database.MaxConns / 2)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create users table
	if err := createUsersTable(db, config.Database.Driver); err != nil {
		return nil, err
	}

	DB = db
	return db, nil
}

func createUsersTable(db *sql.DB, driver string) error {
	var createTableSQL string
	
	switch driver {
	case "postgres":
		createTableSQL = `
			CREATE TABLE IF NOT EXISTS users (
				id SERIAL PRIMARY KEY,
				username VARCHAR(50) UNIQUE NOT NULL,
				email VARCHAR(255) UNIQUE NOT NULL,
				password_hash VARCHAR(255) NOT NULL,
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)
		`
	case "sqlite3":
		createTableSQL = `
			CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT UNIQUE NOT NULL,
				email TEXT UNIQUE NOT NULL,
				password_hash TEXT NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)
		`
	default:
		createTableSQL = `
			CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT UNIQUE NOT NULL,
				email TEXT UNIQUE NOT NULL,
				password_hash TEXT NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)
		`
	}

	_, err := db.Exec(createTableSQL)
	if err != nil {
		return err
	}

	// Create indexes for better query performance
	var indexSQL string
	switch driver {
	case "postgres":
		indexSQL = `
			CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
			CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		`
	case "sqlite3":
		indexSQL = `
			CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
			CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		`
	default:
		indexSQL = `
			CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
			CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		`
	}

	_, err = db.Exec(indexSQL)
	if err != nil {
		return err
	}

	log.Printf("Auth service: Database initialized successfully with %s driver", driver)
	return nil
} 