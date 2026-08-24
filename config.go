package main

import (
	"flag"
	"os"
	"strings"
)

type config struct {
	API      string
	Auth     string
	Redirect string
	Addr     string
}

func loadConfig() config {
	c := config{
		API:      env("VR_API_URL", "https://api-vr2.verticalresponse.com"),
		Auth:     env("VR_AUTH_URL", "https://vr2api.verticalresponse.com"),
		Redirect: env("VR_REDIRECT_URL", "http://localhost:9190/callback"),
		Addr:     env("VR_ADDR", ":9190"),
	}

	flag.StringVar(&c.Addr, "addr", c.Addr, "address to listen on")
	flag.Parse()

	c.API = strings.TrimSuffix(c.API, "/")
	c.Auth = strings.TrimSuffix(c.Auth, "/")
	return c
}

func (c config) tokenURL() string { return c.API + "/api/v1/authorize" }

func (c config) consentURL() string { return c.Auth + "/oauth/authorize" }

func (c config) revokeURL() string { return c.API + "/api/v1/oauth/revoke" }

func (c config) apiURL(path string) string { return c.API + "/api/v1" + path }

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
