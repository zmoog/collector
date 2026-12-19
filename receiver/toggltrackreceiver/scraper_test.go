package toggltrackreceiver

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestAccountScrapeDoesNotLogToStderr(t *testing.T) {
	const childEnv = "TOGGL_TEST_SCRAPE_CHILD"
	if os.Getenv(childEnv) == "1" {
		// The Toggl client uses the default transport. Stub it in the child
		// process so the real account scrape does not make a network request.
		http.DefaultTransport = accountTransport(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet || req.URL.Path != "/api/v9/me" || req.URL.Query().Get("with_related_data") != "true" {
				t.Fatalf("unexpected account request: %s %s", req.Method, req.URL)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
		})
		if _, err := NewScraper("test-token", zap.NewNop()).Scrape(); err != nil {
			t.Fatal(err)
		}
		return
	}

	// The dependency captures stderr at package initialization, so observe
	// the child process's actual stderr rather than reassigning os.Stderr.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAccountScrapeDoesNotLogToStderr$")
	cmd.Env = append(os.Environ(), childEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("scrape subprocess: %v\nstdout: %s\nstderr: %s", err, stdout, &stderr)
	}
	if stderr.Len() != 0 {
		t.Errorf("unexpected scrape output on stderr: %s", &stderr)
	}
}

type accountTransport func(*http.Request) (*http.Response, error)

func (f accountTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
