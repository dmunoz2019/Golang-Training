package main

import "math"
func degToRad(deg float64) float64 {
	return deg * math.Pi / 180
}

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	lat1Rad := degToRad(lat1)
	lat2Rad := degToRad(lat2)
	dlat := degToRad(lat2 - lat1)
	dlng := degToRad(lng2 - lng1)
	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(dlng/2)*math.Sin(dlng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func CalculatorDistance(lat1, lng1, lat2, lng2 float64) float64 {
	return haversine(lat1/10000, lng1/10000, lat2/10000, lng2/10000)
}