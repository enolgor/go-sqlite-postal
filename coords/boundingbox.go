package coords

type BoundingBox struct {
	MinLat, MaxLat float64
	MinLon, MaxLon float64
}

func BoundingBoxAround(lat, lon, distanceKm float64) BoundingBox {
	southLat, _ := DestinationPoint(lat, lon, distanceKm*1000, 180)
	northLat, _ := DestinationPoint(lat, lon, distanceKm*1000, 0)
	_, westLon := DestinationPoint(lat, lon, distanceKm*1000, 270)
	_, eastLon := DestinationPoint(lat, lon, distanceKm*1000, 90)

	return BoundingBox{
		MinLat: southLat,
		MaxLat: northLat,
		MinLon: normalizeLon(westLon),
		MaxLon: normalizeLon(eastLon),
	}
}

// Normalize longitude to [-180, 180]
func normalizeLon(lon float64) float64 {
	for lon < -180 {
		lon += 360
	}
	for lon > 180 {
		lon -= 360
	}
	return lon
}
