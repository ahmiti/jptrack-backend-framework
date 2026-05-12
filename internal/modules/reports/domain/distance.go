package domain

import "math"

// DistanceCalculator calcule la distance entre des points GPS.
type DistanceCalculator struct{}

// NewDistanceCalculator crée un nouveau calculateur.
func NewDistanceCalculator() *DistanceCalculator {
	return &DistanceCalculator{}
}

// HaversineDistance calcule la distance en km entre deux points GPS.
// Formule de Haversine : https://fr.wikipedia.org/wiki/Formule_de_haversine
func (d *DistanceCalculator) HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := degreesToRadians(lat2 - lat1)
	dLon := degreesToRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degreesToRadians(lat1))*math.Cos(degreesToRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

// TotalDistance calcule la distance totale parcourue à partir d'une série de positions.
func (d *DistanceCalculator) TotalDistance(positions []Position) float64 {
	if len(positions) < 2 {
		return 0
	}

	var total float64
	for i := 1; i < len(positions); i++ {
		total += d.HaversineDistance(
			positions[i-1].Latitude, positions[i-1].Longitude,
			positions[i].Latitude, positions[i].Longitude,
		)
	}

	return math.Round(total*100) / 100 // Arrondi à 2 décimales
}

func degreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180
}