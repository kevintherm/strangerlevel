package services_test

import (
	"testing"

	"app/services"
)

func TestOnlyAMeasurementIDTurnsAnalyticsOn(t *testing.T) {
	for id, want := range map[string]string{
		"G-AB12CD34EF":            "G-AB12CD34EF",
		"":                        "",
		"UA-1234-1":               "",
		"G-ab12":                  "",
		"G-AB12\"><script>":       "",
		"G-AB12CD34EF?x=y":        "",
		"G-ABCDEFGHIJKLMNOPQRSTU": "",
	} {
		if got := services.MeasurementID(id); got != want {
			t.Errorf("MeasurementID(%q) = %q, want %q", id, got, want)
		}
	}
}
