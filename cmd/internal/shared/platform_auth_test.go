package shared

import (
	"net/http"
	"net/http/httptest"
	"testing"

	phrase "github.com/phrase/phrase-go/v4"
)

func TestPlatformContext(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		got = map[string]string{}
		for k := range r.PostForm {
			got[k] = r.PostForm.Get(k)
		}
		w.Write([]byte(`{"access_token":"the-jwt","token_type":"Bearer","expires_in":14399}`))
	}))
	defer srv.Close()
	t.Setenv("PHRASE_TOKEN_URL", srv.URL)
	reset := func() { platformJWT = ""; Platform = false }

	// no platform auth selected
	t.Setenv("PHRASE_CLIENT_ID", "")
	t.Setenv("PHRASE_CLIENT_SECRET", "")
	if ctx, err := PlatformContext("", "tok"); ctx != nil || err != nil {
		t.Fatalf("want nil,nil got %v,%v", ctx, err)
	}

	// token exchange
	reset()
	Platform = true
	ctx, err := PlatformContext("", "api-token")
	if err != nil || ctx.Value(phrase.ContextAccessToken) != "the-jwt" {
		t.Fatalf("exchange failed: %v", err)
	}
	if got["grant_type"] != "urn:ietf:params:oauth:grant-type:token-exchange" || got["subject_token"] != "api-token" {
		t.Fatalf("bad form: %v", got)
	}

	// service account
	reset()
	t.Setenv("PHRASE_CLIENT_ID", "id")
	t.Setenv("PHRASE_CLIENT_SECRET", "secret")
	if _, err := PlatformContext("", ""); err != nil {
		t.Fatal(err)
	}
	if got["grant_type"] != "client_credentials" || got["client_id"] != "id" || got["client_secret"] != "secret" || got["resource"] != "strings" {
		t.Fatalf("bad form: %v", got)
	}

	// half-configured service account
	reset()
	t.Setenv("PHRASE_CLIENT_SECRET", "")
	if _, err := PlatformContext("", ""); err == nil {
		t.Fatal("want error for missing secret")
	}
	reset()
}

func TestTokenURLRegion(t *testing.T) {
	if tokenURL("https://api.us.phrase.com/v2") != tokenURLUS || tokenURL("") != tokenURLEU {
		t.Fatal("wrong region")
	}
}
