package bootstrap

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
)

// google replaces Laravel's built-in Google login, which asks for the email
// and profile too. Contacts need only a stable account ID: "openid" alone
// gives the "sub", and nothing else about the person.
func google(env *config.Env) social.OAuth2 {
	return social.OAuth2{
		AuthorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:     "https://oauth2.googleapis.com/token",
		Scopes:       []string{"openid"},
		ClientID:     env.String("GOOGLE_CLIENT_ID", ""),
		ClientSecret: env.String("GOOGLE_CLIENT_SECRET", ""),
		User:         social.UserInfo("https://openidconnect.googleapis.com/v1/userinfo"),
	}
}
