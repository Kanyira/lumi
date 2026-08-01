package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/lumitransit/api/internal/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for dev
	},
}

// In-memory store for prototype
var rides = make(map[string]*models.Ride)

func RequestRide(w http.ResponseWriter, r *http.Request) {
	var req models.RideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rideID := uuid.New().String()
	ride := &models.Ride{
		ID:         rideID,
		RiderID:    req.RiderID,
		Status:     "searching",
		PickupLat:  req.PickupLat,
		PickupLng:  req.PickupLng,
		DropoffLat: req.DropoffLat,
		DropoffLng: req.DropoffLng,
	}

	rides[rideID] = ride

	log.Printf("Ride requested: %s", rideID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.RideResponse{RideID: rideID})
}

func CancelRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rideID := vars["rideId"]

	ride, ok := rides[rideID]
	if !ok {
		http.Error(w, "Ride not found", http.StatusNotFound)
		return
	}

	ride.Status = "cancelled"
	log.Printf("Ride cancelled: %s", rideID)

	w.WriteHeader(http.StatusOK)
}

func StreamRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rideID := vars["rideId"]

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	ride, ok := rides[rideID]
	if !ok {
		// Just mock it if not found so UI doesn't crash
		ride = &models.Ride{
			ID:     rideID,
			Status: "searching",
		}
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		err := conn.WriteJSON(ride)
		if err != nil {
			log.Println("WebSocket write error:", err)
			break
		}

		// Close connection if ride ends
		if ride.Status == "cancelled" || ride.Status == "completed" {
			break
		}

		<-ticker.C
	}
}

func AcceptRide(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rideID := vars["rideId"]

	ride, ok := rides[rideID]
	if !ok {
		http.Error(w, "Ride not found", http.StatusNotFound)
		return
	}

	ride.Status = "accepted"
	log.Printf("Ride accepted: %s", rideID)

	w.WriteHeader(http.StatusOK)
}
