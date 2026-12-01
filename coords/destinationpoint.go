package coords

import (
	"math"

	"github.com/golang/geo/s1"
)

// Earth radius in meters
const EarthRadius = 6371000.0
const EarthRadiusKm = 6371.0

// DestinationPoint calculates the lat/lon of a point moved from start by distance (in meters) along a bearing (degrees)
func DestinationPoint(lat, lon float64, distanceMeters float64, bearingDegrees float64) (float64, float64) {
	φ1 := s1.Angle(lat * math.Pi / 180.0)           // latitude in radians
	λ1 := s1.Angle(lon * math.Pi / 180.0)           // longitude in radians
	θ := s1.Angle(bearingDegrees * math.Pi / 180.0) // bearing in radians
	δ := distanceMeters / EarthRadius               // angular distance in radians

	sinφ1 := math.Sin(float64(φ1))
	cosφ1 := math.Cos(float64(φ1))
	sinδ := math.Sin(δ)
	cosδ := math.Cos(δ)
	sinθ := math.Sin(float64(θ))
	cosθ := math.Cos(float64(θ))

	sinφ2 := sinφ1*cosδ + cosφ1*sinδ*cosθ
	φ2 := math.Asin(sinφ2)

	y := sinθ * sinδ * cosφ1
	x := cosδ - sinφ1*sinφ2
	λ2 := float64(λ1) + math.Atan2(y, x)

	// Normalize lon to -180..+180
	λ2 = math.Mod(λ2+3*math.Pi, 2*math.Pi) - math.Pi

	newLat := φ2 * 180.0 / math.Pi
	newLon := λ2 * 180.0 / math.Pi

	return newLat, newLon
}
