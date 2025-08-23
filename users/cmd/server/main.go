package main

import (
	"ecom_users/internal/config"
	"ecom_users/internal/interfaces/rest/routes"
	"fmt"
	"net/http"
	"os"

	"github.com/fatih/color"
)

func main() {
	// Get CWD
	cwd, err := os.Getwd()
	if err != nil {
		color.New(color.FgRed).Println("[ERROR] Error getting current working directory:", err)
		return
	}

	color.New(color.FgBlue).Println("[INFO] Current working directory:", cwd)
	envPath := fmt.Sprintf("%s/.env", cwd)
	color.New(color.FgBlue).Println("[INFO] Environment file path:", envPath)

	// Fetch environment variables
	cfg, err := config.GetConfig(envPath)
	if err != nil {
		color.New(color.FgRed).Println("[ERROR] Error fetching configuration:", err)
		return
	}

	//connect to db

	// Initialize the router
	router := routes.NewRouter()
	mux := router.SetupRoutes()

	// Initialize the HTTP server
	color.New(color.FgGreen).Println("[INFO] Starting server on port:", cfg.ServicePort)

	err = http.ListenAndServe(fmt.Sprintf(":%s", cfg.ServicePort), mux)
	if err != nil {
		color.New(color.FgRed).Println("[ERROR] Error starting HTTP server:", err)
		return
	}
	color.New(color.FgGreen).Println("[INFO] Server is running on port:", cfg.ServicePort)
	color.New(color.FgGreen).Println("[INFO] Server started successfully")
	defer color.New(color.FgGreen).Println("[INFO] Server shutdown gracefully")

}
