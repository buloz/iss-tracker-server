package domain

import "time"

// Position is the ISS position at a given point in time, independent of
// whatever upstream API supplied it.
type Position struct {
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	AltitudeKM  float64   `json:"altitude_km"`
	VelocityKPH float64   `json:"velocity_kph"`
	Visibility  string    `json:"visibility"`
	Timestamp   time.Time `json:"timestamp"`
}
