package main

import (
	"math"
	"testing"
)

func TestHaversine(t *testing.T) {
	tests := []struct {
		name      string
		from, to  coordinates
		want      float64
		threshold float64
	}{
		{
			name:      "same point",
			from:      coordinates{Latitude: 3.002743154903774, Longitude: 101.54103677497083},
			to:        coordinates{Latitude: 3.002743154903774, Longitude: 101.54103677497083},
			want:      0,
			threshold: 0.000001,
		},
		{
			name:      "KLCC to Sunway Pyramid",
			from:      coordinates{Latitude: 3.1579, Longitude: 101.7116},
			to:        coordinates{Latitude: 3.0731, Longitude: 101.6070},
			want:      14.96,
			threshold: 0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := haversine(tt.from, tt.to)
			if math.Abs(got-tt.want) > tt.threshold {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		name    string
		pickup  coordinates
		drivers []driver
		wantID  string
	}{
		{
			name:   "All drivers available",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-2",
		},
		{
			name:   "Nearest driver unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "All drivers unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: false, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: false, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "",
		},
		{
			name:    "Empty driver slice",
			pickup:  coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{},
			wantID:  "",
		},
		{
			name:   "Only one available driver",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: false, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-3",
		},
		{
			name:   "Driver exactly at pickup",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.1579, Longitude: 101.7116}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "Two equally distant drivers",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := linearSearch(tt.pickup, tt.drivers)
			if tt.wantID == "" {
				if got != nil {
					t.Errorf("got %s, want nil", got.ID)
				}
				return
			}

			if got == nil {
				t.Fatalf("got nil, want %s", tt.wantID)
			}

			if got.ID != tt.wantID {
				t.Errorf("got %s, want %s", got.ID, tt.wantID)
			}
		})
	}
}
