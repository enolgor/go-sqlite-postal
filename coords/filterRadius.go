package coords

import (
	"github.com/golang/geo/s1"
	"github.com/golang/geo/s2"
)

func RadiusFilter(centerLat, centerLon, radiusKm float64) func(lat, lon float64) bool {
	center := s2.LatLngFromDegrees(centerLat, centerLon).Normalized()
	radiusAngle := s1.Angle(radiusKm / EarthRadiusKm).Abs().Normalized().Radians()
	return func(lat, lon float64) bool {
		distanceRad := center.Distance(s2.LatLngFromDegrees(lat, lon).Normalized())
		return distanceRad.Abs().Normalized().Radians() <= radiusAngle
	}
}
