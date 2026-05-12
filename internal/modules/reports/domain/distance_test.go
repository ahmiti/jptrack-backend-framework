package domain

import (
	"math"
	"testing"
)

func TestHaversineDistance(t *testing.T) {
	calc := NewDistanceCalculator()

	tests := []struct {
		name     string
		lat1, lon1, lat2, lon2 float64
		expected float64
	}{
		{
			name:     "Paris - Lyon (~393 km)",
			lat1:     48.8566, lon1: 2.3522,
			lat2:     45.7640, lon2: 4.8357,
			expected: 393,
		},
		{
			name:     "Même point = 0 km",
			lat1:     48.8566, lon1: 2.3522,
			lat2:     48.8566, lon2: 2.3522,
			expected: 0,
		},
		{
			name:     "New York - Los Angeles (~3944 km)",
			lat1:     40.7128, lon1: -74.0060,
			lat2:     34.0522, lon2: -118.2437,
			expected: 3944,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dist := calc.HaversineDistance(tt.lat1, tt.lon1, tt.lat2, tt.lon2)
			delta := math.Abs(dist - tt.expected)
			
			if delta > 20 {
				t.Errorf("Distance = %.2f km, attendu ~%.0f km (écart %.2f km)", dist, tt.expected, delta)
			} else {
				t.Logf("✅ Distance = %.2f km (attendu ~%.0f km)", dist, tt.expected)
			}
		})
	}
}

func TestTotalDistance(t *testing.T) {
	calc := NewDistanceCalculator()

	t.Run("Parcours vide", func(t *testing.T) {
		dist := calc.TotalDistance(nil)
		if dist != 0 {
			t.Errorf("Distance parcours vide = %f, attendu 0", dist)
		}
	})

	t.Run("Parcours 1 point", func(t *testing.T) {
		positions := []Position{
			{Latitude: 48.8566, Longitude: 2.3522},
		}
		dist := calc.TotalDistance(positions)
		if dist != 0 {
			t.Errorf("Distance 1 point = %f, attendu 0", dist)
		}
	})

	t.Run("Parcours 3 points", func(t *testing.T) {
		positions := []Position{
			{Latitude: 48.8566, Longitude: 2.3522},
			{Latitude: 48.8570, Longitude: 2.3530},
			{Latitude: 48.8580, Longitude: 2.3550},
		}
		dist := calc.TotalDistance(positions)
		if dist <= 0 {
			t.Errorf("Distance devrait être > 0, reçu %f", dist)
		}
		t.Logf("✅ Distance 3 points = %.4f km", dist)
	})
}

func BenchmarkHaversineDistance(b *testing.B) {
	calc := NewDistanceCalculator()
	for i := 0; i < b.N; i++ {
		calc.HaversineDistance(48.8566, 2.3522, 45.7640, 4.8357)
	}
}

func BenchmarkTotalDistance(b *testing.B) {
	calc := NewDistanceCalculator()
	positions := make([]Position, 1000)
	for i := range positions {
		positions[i] = Position{
			Latitude:  48.8566 + float64(i)*0.001,
			Longitude: 2.3522 + float64(i)*0.001,
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calc.TotalDistance(positions)
	}
}