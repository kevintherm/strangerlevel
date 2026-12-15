package feature_test

import (
	"testing"

	"app/tests"
)

func TestAFirstVisitGetsADeviceCookieOnce(t *testing.T) {
	client := tests.New(t)

	client.Get("/online").AssertOK().AssertCookiePresent("device")
	client.Get("/online").AssertOK().AssertCookieMissing("device")
}

func TestOnlineReportsConnectionsAndCountry(t *testing.T) {
	client := tests.New(t)

	client.Get("/online").
		AssertOK().
		AssertJSONPath("online", 0).
		AssertJSONPath("ga", "").
		AssertHeader("Cache-Control", "no-store")
}

func TestTheSocketRefusesBrowsersWithoutADevice(t *testing.T) {
	tests.New(t).Get("/ws").AssertUnauthorized()
}

func TestTheSocketRefusesATamperedDeviceCookie(t *testing.T) {
	// WithCookie would bypass decryption, so send the raw header instead.
	tests.New(t).WithHeader("Cookie", "device=forged").Get("/ws").AssertUnauthorized()
}
