package ports

import (
	"ecom_users/internal/core/users"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(user users.User) (*users.User, error)
	GetUserByEmail(email string) (*users.User, error)
	GetUserByID(userID string) (*users.User, error)
	GetUserByPhone(phone string) (*users.User, error)
	UpdateUser(user users.User) (*users.User, error)
	DeleteUser(userID string) error
}
