package handlers

import (
	"encoding/json"
	"net/http"
)

func GetStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"activeDrivers": 142,
		"activeRides":   56,
		"totalRevenue":  12450.50,
	})
}
