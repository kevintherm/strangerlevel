// Package account signs a device in with Google, which is optional: it only
// brings a person's contacts to any phone. Google is asked for "openid"
// alone, so the app never sees an email, a name or a photo.
package account

import (
	"errors"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/handlers/device"
	"app/models"
)

// Back is where a person lands after Google: the Contacts page.
const Back = "/?contacts"

func Redirect(r *web.Request) *web.Response {
	return social.RedirectWith(r, social.Google, social.Options{Params: url.Values{"prompt": {"select_account"}}})
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect(Back)
	}
	if err != nil {
		return web.Fail(err)
	}
	id := device.ID(r)
	if id == "" {
		return web.Redirect(Back)
	}
	if err := models.SignIn(r, id, profile.ID); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(Back + "=signed")
}
