package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// oauthError contains an unsuccessful OAuth response.
type oauthError struct {
	Status   int
	Code     string
	Meaning  string
	Body     string
	Failures map[string][]string
}

func (e *oauthError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("OAuth request returned %d", e.Status)
	}
	return fmt.Sprintf("OAuth request returned %d %s", e.Status, e.Code)
}

// Fallback descriptions when the response omits error_description.
var tokenErrorMeaning = map[string]string{
	"invalid_request":        "The request was malformed or missing a required parameter.",
	"invalid_client":         "The client_id is unknown, or the client_secret does not match it.",
	"invalid_grant":          "The code or refresh token is unknown, expired, revoked, or was issued to another client. Every one of those is terminal: start the consent flow again rather than retrying.",
	"unauthorized_client":    "This client is not allowed to use this grant or this endpoint.",
	"unsupported_grant_type": "grant_type was not client_credentials, authorization_code or refresh_token.",
}

func failure(res result) *oauthError {
	var flat struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	e := &oauthError{Status: res.Status, Body: prettyJSON(res.Body)}
	if err := json.Unmarshal(res.Body, &flat); err == nil {
		e.Code = flat.Error
		e.Meaning = flat.Description
		if e.Meaning == "" {
			e.Meaning = tokenErrorMeaning[flat.Error]
		}
	}
	return e
}

// consentURL builds the authorization request for the browser.
func consentURL(cfg config, clientID, state string) string {
	q := url.Values{
		"client_id":     {clientID},
		"redirect_uri":  {cfg.Redirect},
		"response_type": {"code"},
		"state":         {state},
	}
	return cfg.consentURL() + "?" + q.Encode()
}

func exchangeCode(ctx context.Context, c *client, s *session, cfg config, code string) (tokenSet, error) {
	id, secret := s.client()
	return requestToken(ctx, c, cfg, url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {id},
		"client_secret": {secret},
		"code":          {code},
		// Sent again on the exchange, and compared again. It has to be the
		// same string as the one that started the flow and the one registered
		// on the application.
		"redirect_uri": {cfg.Redirect},
	})
}

func refreshToken(ctx context.Context, c *client, s *session, cfg config) (tokenSet, error) {
	id, secret := s.client()
	return requestToken(ctx, c, cfg, url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {id},
		"client_secret": {secret},
		"refresh_token": {s.token().RefreshToken},
	})
}

func requestToken(ctx context.Context, c *client, cfg config, values url.Values) (tokenSet, error) {
	res, err := c.postForm(ctx, cfg.tokenURL(), values)
	if err != nil {
		return tokenSet{}, err
	}
	if res.Status != http.StatusOK {
		return tokenSet{}, failure(res)
	}

	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return tokenSet{}, fmt.Errorf("reading token response: %w", err)
	}

	return tokenSet{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		TokenType:    body.TokenType,
		ExpiresAt:    time.Now().Add(time.Duration(body.ExpiresIn) * time.Second),
	}, nil
}

// revokeAuthorization revokes access using the current refresh token.
func revokeAuthorization(ctx context.Context, c *client, s *session, cfg config) error {
	id, secret := s.client()
	res, err := c.postForm(ctx, cfg.revokeURL(), url.Values{
		"client_id":       {id},
		"client_secret":   {secret},
		"token":           {s.token().RefreshToken},
		"token_type_hint": {"refresh_token"},
	})
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return failure(res)
	}
	return nil
}
