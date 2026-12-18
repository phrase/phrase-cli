package shared

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	phrase "github.com/phrase/phrase-go/v4"
)

// Platform is set by the --platform flag: the access token is a Phrase Platform
// API token that has to be exchanged for a JWT before calling the Strings API.
var Platform bool

const (
	tokenURLEU = "https://eu.phrase.com/idm/oauth/token"
	tokenURLUS = "https://us.phrase.com/idm/oauth/token"
)

var (
	platformMu  sync.Mutex
	platformJWT string
)

// PlatformContext returns an auth context carrying a Platform JWT, or nil when
// platform auth is not selected. Selected by PHRASE_CLIENT_ID +
// PHRASE_CLIENT_SECRET (service account, OAuth client_credentials) or by
// --platform with an access token (RFC 8693 token exchange).
// The JWT is exchanged once per run and reused.
func PlatformContext(host, token string) (context.Context, error) {
	clientID, clientSecret := os.Getenv("PHRASE_CLIENT_ID"), os.Getenv("PHRASE_CLIENT_SECRET")
	form := url.Values{}
	switch {
	case clientID != "" || clientSecret != "":
		if clientID == "" || clientSecret == "" {
			return nil, fmt.Errorf("PHRASE_CLIENT_ID and PHRASE_CLIENT_SECRET must both be set")
		}
		form.Set("grant_type", "client_credentials")
		form.Set("client_id", clientID)
		form.Set("client_secret", clientSecret)
		form.Set("resource", "strings") // limit the token to Strings
	case Platform:
		if token == "" {
			return nil, fmt.Errorf("--platform requires an access token")
		}
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:token-exchange")
		form.Set("subject_token", token)
	default:
		return nil, nil
	}

	platformMu.Lock()
	defer platformMu.Unlock()
	if platformJWT == "" {
		jwt, err := exchangeToken(tokenURL(host), form)
		if err != nil {
			return nil, err
		}
		platformJWT = jwt
	}
	return context.WithValue(context.Background(), phrase.ContextAccessToken, platformJWT), nil
}

// tokenURL picks the Platform datacenter from the Strings API host; the
// PHRASE_TOKEN_URL env var overrides it.
func tokenURL(host string) string {
	if u := os.Getenv("PHRASE_TOKEN_URL"); u != "" {
		return u
	}
	if strings.Contains(host, "api.us.") {
		return tokenURLUS
	}
	return tokenURLEU
}

func exchangeToken(endpoint string, form url.Values) (string, error) {
	resp, err := http.PostForm(endpoint, form)
	if err != nil {
		return "", fmt.Errorf("platform token request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("platform token request to %s failed: %s %s (service accounts and API tokens are tied to one datacenter; check the host/region)", endpoint, resp.Status, strings.TrimSpace(string(body)))
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("platform token response from %s has no access_token", endpoint)
	}
	return out.AccessToken, nil
}
