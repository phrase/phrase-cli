package internal

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/phrase/phrase-go/v4"
)

type fakeUploadServer struct {
	*httptest.Server
	inFlight    int32
	maxInFlight int32
	created     int32
	polled      int32
}

// newFakeUploadServer accepts uploads and reports them as processed; uploads
// whose id is in failing end in the "error" state.
func newFakeUploadServer(t *testing.T, failing ...string) *fakeUploadServer {
	return newFakeUploadServerWithPollStatus(t, http.StatusOK, failing...)
}

// newFakeUploadServerWithPollStatus answers every upload status request with pollStatus.
func newFakeUploadServerWithPollStatus(t *testing.T, pollStatus int, failing ...string) *fakeUploadServer {
	t.Helper()
	fake := &fakeUploadServer{}
	var mutex sync.Mutex
	fake.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/uploads"):
			current := atomic.AddInt32(&fake.inFlight, 1)
			defer atomic.AddInt32(&fake.inFlight, -1)
			mutex.Lock()
			if current > fake.maxInFlight {
				fake.maxInFlight = current
			}
			mutex.Unlock()
			time.Sleep(100 * time.Millisecond)
			id := fmt.Sprintf("upload-%d", atomic.AddInt32(&fake.created, 1))
			fmt.Fprintf(w, `{"id":%q,"filename":"f.json","state":"initialized"}`, id)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/uploads/"):
			atomic.AddInt32(&fake.polled, 1)
			if pollStatus != http.StatusOK {
				w.WriteHeader(pollStatus)
				fmt.Fprint(w, `{"message":"boom"}`)
				return
			}
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			state := "success"
			for _, failingID := range failing {
				if id == failingID {
					state = "error"
				}
			}
			fmt.Fprintf(w, `{"id":%q,"filename":"f.json","state":%q}`, id, state)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(fake.Close)
	return fake
}

func newParallelPushSource(t *testing.T, host string, localeNames ...string) (*Source, *phrase.APIClient) {
	t.Helper()
	Config = &phrase.Config{Credentials: phrase.Credentials{Token: "token", Host: host}}
	dir := t.TempDir()
	for _, name := range localeNames {
		if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(`{"a":"b"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	includesLocaleInformation := true
	source := &Source{
		File:      filepath.Join(dir, "<locale_name>.json"),
		ProjectID: "project",
		Params:    &UploadParams{},
		Format:    &phrase.Format{IncludesLocaleInformation: &includesLocaleInformation},
	}
	return source, newClient()
}

func TestPushParallelUploadsConcurrentlyWithinLimit(t *testing.T) {
	fake := newFakeUploadServer(t)
	source, client := newParallelPushSource(t, fake.URL, "de", "en", "fr", "it")

	results, err := Sources{source}.PushParallel(client, false, "", "", false, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results[0].UploadIDs) != 4 {
		t.Errorf("got %d upload ids, want 4", len(results[0].UploadIDs))
	}
	if fake.maxInFlight != 2 {
		t.Errorf("max concurrent uploads = %d, want 2", fake.maxInFlight)
	}
	if fake.polled != 0 {
		t.Errorf("polled %d times without --wait, want 0", fake.polled)
	}
}

func TestPushParallelWaitPollsEveryUpload(t *testing.T) {
	fake := newFakeUploadServer(t)
	source, client := newParallelPushSource(t, fake.URL, "de", "en", "fr")

	results, err := Sources{source}.PushParallel(client, true, "", "", false, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results[0].UploadIDs) != 3 || fake.polled < 3 {
		t.Errorf("upload ids = %d, polled = %d, want 3 uploads each polled", len(results[0].UploadIDs), fake.polled)
	}
	if fake.maxInFlight != 3 {
		t.Errorf("max concurrent uploads = %d, want 3 (default limit is 8)", fake.maxInFlight)
	}
}

func TestPushParallelWaitReportsFailedUpload(t *testing.T) {
	fake := newFakeUploadServer(t, "upload-2")
	source, client := newParallelPushSource(t, fake.URL, "de", "en", "fr")

	results, err := Sources{source}.PushParallel(client, true, "", "", false, 0)
	if err == nil || err.Error() != "not all files were uploaded successfully" || results != nil {
		t.Errorf("results=%v err=%v, want the not-all-uploaded error", results, err)
	}
	if fake.created != 3 {
		t.Errorf("created %d uploads, want all 3 attempted despite the failure", fake.created)
	}
}

func TestPushParallelWaitReportsFailedStatusCheck(t *testing.T) {
	fake := newFakeUploadServerWithPollStatus(t, http.StatusInternalServerError)
	source, client := newParallelPushSource(t, fake.URL, "de", "en")

	results, err := Sources{source}.PushParallel(client, true, "", "", false, 0)
	if err == nil || err.Error() != "not all files were uploaded successfully" || results != nil {
		t.Errorf("results=%v err=%v, want the not-all-uploaded error", results, err)
	}
}

func TestGetUploadResultReturnsStatusCheckError(t *testing.T) {
	fake := newFakeUploadServerWithPollStatus(t, http.StatusInternalServerError)
	_, client := newParallelPushSource(t, fake.URL)

	state, err := getUploadResult(client, "project", &phrase.Upload{Id: "upload-1"}, "")
	if err == nil || state != "" {
		t.Errorf("state=%q err=%v, want an error and no state", state, err)
	}
}

func TestPushParallelUploadsAcrossSources(t *testing.T) {
	fake := newFakeUploadServer(t)
	firstSource, client := newParallelPushSource(t, fake.URL, "de")
	secondSource, _ := newParallelPushSource(t, fake.URL, "en")
	thirdSource, _ := newParallelPushSource(t, fake.URL, "fr")
	sources := Sources{firstSource, secondSource, thirdSource}

	results, err := sources.PushParallel(client, true, "", "", false, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want one per source", len(results))
	}
	for i, result := range results {
		if len(result.UploadIDs) != 1 {
			t.Errorf("source %d has %d upload ids, want 1", i, len(result.UploadIDs))
		}
	}
	if fake.maxInFlight != 3 {
		t.Errorf("max concurrent uploads = %d, want 3 across single-file sources", fake.maxInFlight)
	}
}

func TestPushParallelSkipsEmptyFiles(t *testing.T) {
	fake := newFakeUploadServer(t)
	source, client := newParallelPushSource(t, fake.URL, "de", "en")
	if err := os.WriteFile(strings.Replace(source.File, "<locale_name>", "de", 1), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := Sources{source}.PushParallel(client, false, "", "", true, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results[0].UploadIDs) != 1 {
		t.Errorf("got %d upload ids, want 1 (empty file skipped)", len(results[0].UploadIDs))
	}
}

func TestPushRejectsNegativeConcurrency(t *testing.T) {
	err := (&PushCommand{Parallel: true, Concurrency: -1}).Run()
	if err == nil || !strings.Contains(err.Error(), "--concurrency") {
		t.Errorf("err = %v, want --concurrency validation error", err)
	}
}
