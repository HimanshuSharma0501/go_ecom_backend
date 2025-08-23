package health_handler

import (
	"ecom_users/pkg/response"
	"net/http"
	"time"
)

type HealthHandler struct {
	// Dependencies can be added here if needed
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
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
