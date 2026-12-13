// Package device gives every browser an anonymous ID in an encrypted,
// HttpOnly cookie. It's the only identity a stranger has until they log in.
package device

import (
	"crypto/rand"

	"go.laravel.com/cookie"
	"go.laravel.com/web"
)

const Cookie = "device"

// Ensure sets the device cookie on any web response that arrives without one.
type Ensure struct{}

func (Ensure) Handle(r *web.Request, next web.Next) *web.Response {
	if ID(r) != "" {
		return next(r)
	}

	return next(r).WithCookie(cookie.Forever(Cookie, rand.Text()))
}

// ID returns the request's device ID, or "" when the browser has none or
// its cookie failed decryption.
func ID(r *web.Request) string {
	return r.CookieValue(Cookie)
}
