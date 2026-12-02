package main

import (
	"math"
	"testing"
)

func TestHaversineSamePoint(t *testing.T) {
	var a = coordinates{
		Latitude:  3.002743154903774,
		Longitude: 101.54103677497083,
	}

	var b = coordinates{
		Latitude:  3.002743154903774,
		Longitude: 101.54103677497083,
	}
	var got = haversine(a, b)
	var want = 0.00

	var threshold = 0.000001
	if math.Abs(got-want) > threshold {
		t.Errorf("got %v, but want %v", got, want)
	}
}

func TestKLCCToSunwayPyramid(t *testing.T) {
	var a = coordinates{
		Latitude:  3.1579,
		Longitude: 101.7116,
	}

	var b = coordinates{
		Latitude:  3.0731,
		Longitude: 101.6070,
	}

	var got = haversine(a, b)
	var want = 14.96

	var threshold = 0.01
	if math.Abs(got-want) > threshold {
		t.Errorf("got %v, but want %v", got, want)
	}
}
