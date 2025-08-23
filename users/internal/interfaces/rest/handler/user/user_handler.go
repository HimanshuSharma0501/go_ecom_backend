package user_handler

import (
	"ecom_users/internal/core/users"
	"ecom_users/internal/usecase"
	"ecom_users/pkg/response"
	"encoding/json"
	"net/http"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

// Register handles user registration
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// Parse request body
	var req users.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		res.StatusCode = http.StatusBadRequest
		res.Status = "error"
		res.Message = "Invalid request body"
		res.Error = err.Error()
		return
	}

	// Call usecase to register user
	registerResponse, err := h.userUsecase.RegisterUser(req)
	if err != nil {
		res.StatusCode = http.StatusBadRequest
		res.Status = "error"
		res.Message = "Registration failed"
		res.Error = err.Error()
		return
	}

	res.StatusCode = http.StatusCreated
	res.Status = "success"
	res.Message = "User registered successfully"
	res.Data = registerResponse
}

// Login handles user login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// TODO: Implement login logic
	res.StatusCode = http.StatusNotImplemented
	res.Status = "error"
	res.Message = "Login endpoint not implemented yet"
}

// Logout handles user logout
func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// TODO: Implement logout logic
	res.StatusCode = http.StatusNotImplemented
	res.Status = "error"
	res.Message = "Logout endpoint not implemented yet"
}

// GetProfile retrieves user profile
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// TODO: Implement get profile logic
	res.StatusCode = http.StatusNotImplemented
	res.Status = "error"
	res.Message = "Get profile endpoint not implemented yet"
}

// UpdateProfile updates user profile
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// TODO: Implement update profile logic
	res.StatusCode = http.StatusNotImplemented
	res.Status = "error"
	res.Message = "Update profile endpoint not implemented yet"
}

// DeleteProfile deletes user profile
func (h *UserHandler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	// TODO: Implement delete profile logic
	res.StatusCode = http.StatusNotImplemented
	res.Status = "error"
	res.Message = "Delete profile endpoint not implemented yet"
}
