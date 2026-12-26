package domain

import "time"

type Position struct {
	Latitude    float64
	Longitude   float64
	AltitudeKM  float64
	VelocityKPH float64
	Visibility  string
	Timestamp   time.Time
}
