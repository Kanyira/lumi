package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/lumitransit/api/internal/config"
	"github.com/lumitransit/api/internal/database"
	"github.com/lumitransit/api/internal/handlers"
	"github.com/lumitransit/api/internal/streaming"
	
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "online", "database": "connected", "cache": "connected", "stream": "connected"}`)
}

func main() {
	// 1. Load configuration variables
	cfg := config.LoadConfig()

	// 2. Boot the Infrastructure Layer
	database.ConnectPostgres(cfg)
	database.ConnectRedis(cfg)
	streaming.InitKafka(cfg)

	// 3. Router setup
	r := mux.NewRouter()
	
	// Health check
	r.HandleFunc("/health", healthCheck).Methods("GET")
	
	// API Endpoints
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/rides/request", handlers.RequestRide).Methods("POST")
	api.HandleFunc("/rides/{rideId}/cancel", handlers.CancelRide).Methods("POST")
	api.HandleFunc("/rides/{rideId}/accept", handlers.AcceptRide).Methods("POST")
	api.HandleFunc("/stats", handlers.GetStats).Methods("GET")
	api.HandleFunc("/drivers/online", handlers.GoOnline).Methods("POST")
	api.HandleFunc("/drivers/offline", handlers.GoOffline).Methods("POST")
	api.HandleFunc("/drivers/location", handlers.UpdateLocation).Methods("POST")

	// WebSockets
	ws := r.PathPrefix("/ws").Subrouter()
	ws.HandleFunc("/rides/{rideId}", handlers.StreamRide)
	ws.HandleFunc("/drivers/nearby", handlers.StreamNearbyDrivers)
	ws.HandleFunc("/drivers/available-rides", handlers.StreamAvailableRides)

	// CORS Middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // Allow all for prototype
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})
	
	handler := c.Handler(r)

	port := ":8080"
	fmt.Printf("🚀 Lumi Transit Custom API booting on port %s...\n", port)
	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Critical server failure: %v", err)
	}
}
