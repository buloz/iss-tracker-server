package domain

import "time"

// Position is the ISS position at a given point in time, independent of
// whatever upstream API supplied it.
type Position struct {
	Latitude    float64
	Longitude   float64
	AltitudeKM  float64
	VelocityKPH float64
	Visibility  string
	Timestamp   time.Time
}
