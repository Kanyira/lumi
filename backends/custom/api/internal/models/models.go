package models

type RideRequest struct {
	RiderID    string  `json:"riderId"`
	PickupLat  float64 `json:"pickupLat"`
	PickupLng  float64 `json:"pickupLng"`
	DropoffLat float64 `json:"dropoffLat"`
	DropoffLng float64 `json:"dropoffLng"`
}

type RideResponse struct {
	RideID string `json:"rideId"`
}

type Ride struct {
	ID         string  `json:"id"`
	RiderID    string  `json:"riderId"`
	Status     string  `json:"status"` // "searching", "accepted", "arrived", "in_progress", "completed", "cancelled"
	PickupLat  float64 `json:"pickupLat"`
	PickupLng  float64 `json:"pickupLng"`
	DropoffLat float64 `json:"dropoffLat"`
	DropoffLng float64 `json:"dropoffLng"`
}

type DriverLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}
