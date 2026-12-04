package internal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/phrase/phrase-go/v4"
)

func TestPullParallelIdleTimeout(t *testing.T) {
	run := func(t *testing.T, delay, idle time.Duration) error {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(delay)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{}"))
		}))
		defer srv.Close()

		previousAuth, previousConfig, previousIdleTimeout := Auth, Config, idleTimeout
		Auth, Config, idleTimeout = context.Background(), &phrase.Config{}, idle
		t.Cleanup(func() { Auth, Config, idleTimeout = previousAuth, previousConfig, previousIdleTimeout })

		cfg := phrase.NewConfiguration()
		cfg.BasePath = srv.URL
		client := phrase.NewAPIClient(cfg)

		directory := t.TempDir()
		locales := []*phrase.Locale{}
		for _, code := range []string{"a", "b", "c", "d", "e", "f"} {
			locales = append(locales, &phrase.Locale{Id: code, Name: code, Code: code})
		}
		target := &Target{File: directory + "/<locale_code>.json", ProjectID: "proj1", RemoteLocales: locales}
		return target.PullParallel(client, nil, 1)
	}

	// 6 sequential downloads of 40ms take far longer than the 150ms idle timeout in total, but never idle for that long
	if err := run(t, 40*time.Millisecond, 150*time.Millisecond); err != nil {
		t.Errorf("a pull that keeps making progress must not time out: %v", err)
	}

	// each download takes longer than the idle timeout, so the next one must not start
	err := run(t, 200*time.Millisecond, 100*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "no download finished within") {
		t.Errorf("err = %v, want idle timeout", err)
	}
}
