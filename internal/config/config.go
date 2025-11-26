package config

import (
	"strings"

	"golang.org/x/oauth2"
)

func (c *Config) Validate() error {
	return nil
}

func (p Protocol) Name() string {
	return strings.ToLower(Protocol_name[int32(p)])
}

func (o *OAuth2) Config() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     o.GetClientId(),
		ClientSecret: o.GetClientSecret(),
		Endpoint: oauth2.Endpoint{
			AuthURL:       o.GetEndpoint().GetAuthUrl(),
			DeviceAuthURL: o.GetEndpoint().GetDeviceAuthUrl(),
			TokenURL:      o.GetEndpoint().GetTokenUrl(),
			AuthStyle:     oauth2.AuthStyle(o.GetEndpoint().GetAuthStyle()),
		},
		RedirectURL: o.GetRedirectUrl(),
		Scopes:      o.GetScopes(),
	}
}
