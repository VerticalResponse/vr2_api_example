package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRevokeAuthorizationPostsForm(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/oauth/revoke" || r.URL.RawQuery != "" {
			t.Errorf("URL = %q, want /api/v1/oauth/revoke without query parameters", r.URL.String())
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q, want application/x-www-form-urlencoded", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		for key, want := range map[string]string{
			"client_id": "example-client", "client_secret": "example-secret",
			"token": "example-refresh", "token_type_hint": "refresh_token",
		} {
			if got := r.PostForm.Get(key); got != want {
				t.Errorf("form %s = %q, want %q", key, got, want)
			}
		}
		if _, present := r.PostForm["refresh_token"]; present {
			t.Error("unexpected refresh_token parameter")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(" ")) // Accept an empty response with whitespace.
	}))
	defer apiServer.Close()

	s := &session{}
	s.setClient("example-client", "example-secret")
	s.setToken(tokenSet{RefreshToken: "example-refresh"})
	if err := revokeAuthorization(context.Background(), newClient(), s, config{API: apiServer.URL, Auth: "http://unused-auth.invalid"}); err != nil {
		t.Fatalf("revoke authorization: %v", err)
	}
}
