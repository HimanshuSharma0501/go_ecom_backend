package usecase

import (
	"ecom_users/internal/adapters/ports"
	"ecom_users/internal/core/users"
	"ecom_users/pkg/hash"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

type UserUsecase struct {
	userRepo ports.UserRepository
}

func NewUserUsecase(userRepo ports.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// RegisterUser handles user registration business logic
func (uc *UserUsecase) RegisterUser(req users.RegisterRequest) (*users.RegisterResponse, error) {
	// Validate request
	if err := uc.validateRegisterRequest(&req); err != nil {
		return nil, err
	}

	// Hash password
	hashedPassword, err := hash.Hashstr(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Generate user ID
	userID := uuid.New()

	// Check if email already exists
	existingUser, _ := uc.userRepo.GetUserByEmail(req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Check if phone already exists
	existingPhone, _ := uc.userRepo.GetUserByPhone(req.Phone)
	if existingPhone != nil {
		return nil, fmt.Errorf("phone number already exists")
	}

	// Create user object
	user := users.User{
		UserID:   userID,
		FullName: req.FullName,
		Email:    req.Email,
		Password: hashedPassword,
		Phone:    req.Phone,
	}

	// Save user to database via repository
	_, err = uc.userRepo.CreateUser(user)
	if err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	// For now, just return success response
	response := &users.RegisterResponse{
		UserID:   user.UserID,
		FullName: user.FullName,
		Email:    user.Email,
		Phone:    user.Phone,
		Message:  "User registered successfully",
	}

	return response, nil
}

// validateRegisterRequest validates the registration request
func (uc *UserUsecase) validateRegisterRequest(req *users.RegisterRequest) error {
	// Validate full name
	if strings.TrimSpace(req.FullName) == "" {
		return fmt.Errorf("full name is required")
	}
	if len(req.FullName) < 2 || len(req.FullName) > 40 {
		return fmt.Errorf("full name must be between 2 and 40 characters")
	}

	// Validate email
	if strings.TrimSpace(req.Email) == "" {
		return fmt.Errorf("email is required")
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(req.Email) {
		return fmt.Errorf("invalid email format")
	}

	// Validate password
	if strings.TrimSpace(req.Password) == "" {
		return fmt.Errorf("password is required")
	}
	if len(req.Password) < 8 || len(req.Password) > 100 {
		return fmt.Errorf("password must be between 8 and 100 characters")
	}

	// Validate phone
	if strings.TrimSpace(req.Phone) == "" {
		return fmt.Errorf("phone is required")
	}
	phoneRegex := regexp.MustCompile(`^\d{10}$`)
	if !phoneRegex.MatchString(req.Phone) {
		return fmt.Errorf("phone must be exactly 10 digits")
	}

	return nil
}
