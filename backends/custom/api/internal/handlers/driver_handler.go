package handlers

import (
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/lumitransit/api/internal/models"
)

func StreamNearbyDrivers(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")

	lat, _ := strconv.ParseFloat(latStr, 64)
	lng, _ := strconv.ParseFloat(lngStr, 64)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	// Simulate 3 nearby drivers jittering around the location
	drivers := []models.DriverLocation{
		{Lat: lat + 0.005, Lng: lng + 0.005},
		{Lat: lat - 0.003, Lng: lng + 0.004},
		{Lat: lat + 0.002, Lng: lng - 0.006},
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		// Add some jitter
		for i := range drivers {
			drivers[i].Lat += (rand.Float64() - 0.5) * 0.001
			drivers[i].Lng += (rand.Float64() - 0.5) * 0.001
		}

		err := conn.WriteJSON(drivers)
		if err != nil {
			log.Println("WebSocket write error:", err)
			break
		}

		<-ticker.C
	}
}

func GoOnline(w http.ResponseWriter, r *http.Request) {
	log.Println("Driver went online")
	w.WriteHeader(http.StatusOK)
}

func GoOffline(w http.ResponseWriter, r *http.Request) {
	log.Println("Driver went offline")
	w.WriteHeader(http.StatusOK)
}

func UpdateLocation(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func StreamAvailableRides(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		var searchingRides []*models.Ride
		for _, ride := range rides {
			if ride.Status == "searching" {
				searchingRides = append(searchingRides, ride)
			}
		}

		err := conn.WriteJSON(searchingRides)
		if err != nil {
			log.Println("WebSocket write error:", err)
			break
		}

		<-ticker.C
	}
}
