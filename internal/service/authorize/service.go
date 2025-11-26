package authorize

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	authorizepb "github.com/syralon/reddy/proto/reddy/authorize"
	"golang.org/x/oauth2"
	"net/http"
)

type Service struct {
	authorizepb.UnimplementedAuthorizeServiceServer
}

func (s *Service) Available(ctx context.Context, in *authorizepb.AvailableRequest) (*authorizepb.AvailableResponse, error) {
	return s.UnimplementedAuthorizeServiceServer.Available(ctx, in)
}

func (s *Service) Login(ctx context.Context, in *authorizepb.LoginRequest) (*authorizepb.LoginResponse, error) {
	return s.UnimplementedAuthorizeServiceServer.Login(ctx, in)
}

func (s *Service) Callback() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {

	}

}

//func (s *Service) Callback(ctx context.Context, in *authorizepb.CallbackRequest) (*authorizepb.CallbackResponse, error) {
//	provider, err := NewOIDCProvider()
//	if err != nil {
//		return nil, err
//	}
//	oauth2Token, err := provider.Config.Exchange(ctx, in.GetCode())
//	if err != nil {
//		return nil, err
//	}
//	rawIDToken, _ := oauth2Token.Extra("id_token").(string)
//
//	idToken, err := provider.Verifier.Verify(ctx, rawIDToken)
//	if err != nil {
//		//log.Fatalf("verify id_token failed: %v", err)
//		return nil, err
//	}
//
//	var claims struct {
//		Sub   string `json:"sub"`
//		Email string `json:"email"`
//		Name  string `json:"name"`
//	}
//	if err = idToken.Claims(&claims); err != nil {
//		return nil, err
//	}
//
//	//fmt.Printf("User: %s (%s)\n", claims.Sub, claims.Email)
//}

type Provider struct {
	Name     string
	Config   *oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

func NewOIDCProvider(ctx context.Context, issuer, clientID, clientSecret, redirectURL string) (*Provider, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: clientID})

	return &Provider{
		Name:     issuer,
		Config:   config,
		Verifier: verifier,
	}, nil
}
