package repository

import (
	"ecom_users/internal/adapters/persistance/db"
	"ecom_users/internal/adapters/ports"
	"ecom_users/internal/core/users"
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *db.SqlDB
}

// NewUserRepository creates a new user repository
func NewUserRepository(database *db.SqlDB) ports.UserRepository {
	return &UserRepository{
		db: database,
	}
}

// CreateUser creates a new user in the database
func (r *UserRepository) CreateUser(user users.User) (*users.User, error) {
	query := `
		INSERT INTO users (user_id, full_name, email, password, phone, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, full_name, email, phone, image, created_at, updated_at
	`

	now := time.Now()
	var createdUser users.User

	err := r.db.GetDB().QueryRow(
		query,
		user.UserID,
		user.FullName,
		user.Email,
		user.Password,
		user.Phone,
		now,
		now,
	).Scan(
		&createdUser.ID,
		&createdUser.UserID,
		&createdUser.FullName,
		&createdUser.Email,
		&createdUser.Phone,
		&createdUser.Image,
		&createdUser.CreatedAt,
		&createdUser.UpdatedAt,
	)

	if err != nil {
		color.New(color.FgRed).Printf("[ERROR] Failed to create user: %v\n", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	color.New(color.FgGreen).Printf("[INFO] User created successfully with ID: %s\n", createdUser.UserID)
	return &createdUser, nil
}

// GetUserByEmail retrieves a user by email
func (r *UserRepository) GetUserByEmail(email string) (*users.User, error) {
	query := `
		SELECT id, user_id, full_name, email, password, phone, image, created_at, updated_at, deleted_at
		FROM users 
		WHERE email = $1 AND deleted_at IS NULL
	`

	var user users.User
	err := r.db.GetDB().QueryRow(query, email).Scan(
		&user.ID,
		&user.UserID,
		&user.FullName,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.Image,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

// GetUserByID retrieves a user by user ID
func (r *UserRepository) GetUserByID(userID string) (*users.User, error) {
	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	query := `
		SELECT id, user_id, full_name, email, password, phone, image, created_at, updated_at, deleted_at
		FROM users 
		WHERE user_id = $1 AND deleted_at IS NULL
	`

	var user users.User
	err = r.db.GetDB().QueryRow(query, parsedUUID).Scan(
		&user.ID,
		&user.UserID,
		&user.FullName,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.Image,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &user, nil
}

// GetUserByPhone retrieves a user by phone number
func (r *UserRepository) GetUserByPhone(phone string) (*users.User, error) {
	query := `
		SELECT id, user_id, full_name, email, password, phone, image, created_at, updated_at, deleted_at
		FROM users 
		WHERE phone = $1 AND deleted_at IS NULL
	`

	var user users.User
	err := r.db.GetDB().QueryRow(query, phone).Scan(
		&user.ID,
		&user.UserID,
		&user.FullName,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.Image,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by phone: %w", err)
	}

	return &user, nil
}

// UpdateUser updates an existing user
func (r *UserRepository) UpdateUser(user users.User) (*users.User, error) {
	query := `
		UPDATE users 
		SET full_name = $2, email = $3, phone = $4, image = $5, updated_at = $6
		WHERE user_id = $1 AND deleted_at IS NULL
		RETURNING id, user_id, full_name, email, phone, image, created_at, updated_at
	`

	now := time.Now()
	var updatedUser users.User

	err := r.db.GetDB().QueryRow(
		query,
		user.UserID,
		user.FullName,
		user.Email,
		user.Phone,
		user.Image,
		now,
	).Scan(
		&updatedUser.ID,
		&updatedUser.UserID,
		&updatedUser.FullName,
		&updatedUser.Email,
		&updatedUser.Phone,
		&updatedUser.Image,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &updatedUser, nil
}

// DeleteUser soft deletes a user (sets deleted_at timestamp)
func (r *UserRepository) DeleteUser(userID string) error {
	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	query := `
		UPDATE users 
		SET deleted_at = $2, updated_at = $2
		WHERE user_id = $1 AND deleted_at IS NULL
	`

	now := time.Now()
	result, err := r.db.GetDB().Exec(query, parsedUUID, now)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found or already deleted")
	}

	color.New(color.FgYellow).Printf("[INFO] User deleted successfully: %s\n", userID)
	return nil
}
