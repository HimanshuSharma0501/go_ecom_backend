package db

import (
	"context"
	"database/sql"
	"ecom_users/internal/config"
	"fmt"

	_ "github.com/lib/pq" // PostgreSQL driver
)

type SqlDB struct {
	Db *sql.DB
}

func NewSqlDB(dbConfig config.DbConfig) (*SqlDB, error) {
	var err error
	dbStr := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable", dbConfig.DbUser, dbConfig.DbPw, dbConfig.DbUrl, dbConfig.DbName)
	fmt.Printf("Connecting to db using, %s\n", dbStr)
	db, err := sql.Open("postgres", dbStr)
	if err != nil {
		return nil, err
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Println("Database connection established successfully")
	return &SqlDB{Db: db}, nil
}

func (s *SqlDB) CreateDb() error {
	tx, err := s.Db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // This will only execute if tx.Commit() fails

	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		user_id UUID NOT NULL UNIQUE,
		full_name VARCHAR(40) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		password TEXT NOT NULL,
		phone VARCHAR(10) NOT NULL UNIQUE,
		image TEXT,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW(),
		deleted_at TIMESTAMPTZ NULL
	)`); err != nil {
		return err
	}

	// Commit the transaction to persist the changes
	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Println("Tables created or already exist.")
	return nil
}

// Close closes the database connection
func (s *SqlDB) Close() error {
	if s.Db != nil {
		return s.Db.Close()
	}
	return nil

}

// GetDB returns the underlying *sql.DB for direct access if needed
func (s *SqlDB) GetDB() *sql.DB {
	return s.Db
}

// VerifyTables checks if the required tables exist in the database
func (s *SqlDB) VerifyTables() error {
	var tableName string
	err := s.Db.QueryRow(`
		SELECT tablename 
		FROM pg_tables 
		WHERE schemaname = 'public' AND tablename = 'users'
	`).Scan(&tableName)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("users table does not exist")
		}
		return fmt.Errorf("error checking table existence: %w", err)
	}

	fmt.Printf("Verified: Table '%s' exists in database\n", tableName)
	return nil
}
