package main

import (
	"fmt"
	"log"
	"net/http"

	"eventplanner-backend/internal/config"
	"eventplanner-backend/internal/database"
	"eventplanner-backend/internal/handlers"
	"eventplanner-backend/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	if err := config.LoadConfig(); err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(database.DB)
	userHandler := handlers.NewUserHandler(database.DB)

	// Setup router
	router := mux.NewRouter()

	// Apply CORS middleware
	router.Use(middleware.CORS)

	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","message":"Event Planner API - Phase 0: Authentication"}`)
	}).Methods("GET")

	// API routes for authentication (Phase 0)
	api := router.PathPrefix("/api/v1").Subrouter()

	// Authentication routes
	api.HandleFunc("/auth/signup", authHandler.Signup).Methods("POST")
	api.HandleFunc("/auth/login", authHandler.Login).Methods("POST")
	api.HandleFunc("/auth/check", authHandler.CheckAuth).Methods("GET")

	// User routes
	api.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	// Start server
	addr := fmt.Sprintf("%s:%s", config.AppConfig.Host, config.AppConfig.Port)
	fmt.Printf("Event Planner Phase 0 Server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
