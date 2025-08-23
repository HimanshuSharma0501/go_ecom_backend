package auth_handler

import (
	"ecom_users/pkg/response"
	"net/http"
	"time"
)

type Handler struct {
	// all the usecase packages would come here
}

func NewHandler() *Handler { //params would be the usecase packages
	return &Handler{} // this would be initialized with the usecase packages
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	res := response.APIResponse{}
	defer response.ResponseJSON(w, r, &res)

	res.StatusCode = http.StatusOK
	res.Status = "success"
	res.Message = "User service is healthy"
	res.Data = map[string]string{
		"service":   "ecom_users",
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	}
}
