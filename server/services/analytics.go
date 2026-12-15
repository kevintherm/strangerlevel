package services

import "regexp"

var measurement = regexp.MustCompile(`^G-[A-Z0-9]{4,20}$`)

// MeasurementID returns id if it looks like a Google Analytics 4 measurement
// ID, else "": a typo in .env turns analytics off instead of loading a bad
// script address on every phone.
func MeasurementID(id string) string {
	if measurement.MatchString(id) {
		return id
	}

	return ""
}
