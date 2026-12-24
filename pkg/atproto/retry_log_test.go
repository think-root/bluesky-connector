package atproto

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testToken    = "test-token-longer-than-twenty-characters"
	expiredToken = `{"error":"ExpiredToken","message":"Token has expired"}`
	upstreamFail = `{"error":"UpstreamFailure","message":"Upstream Failure"}`
	badRequest   = `{"error":"InvalidRequest","message":"Invalid record"}`
)

// The same rule the log alerts on the server use: a line with one of these words
// raises an alert unless it says that the request is being retried.
var (
	alertWords = regexp.MustCompile(`(?i)\b(error|failed|fatal|panic)\b`)
	alertSkip  = regexp.MustCompile(`(?i)retrying in `)
)

func alertLines(logs string) []string {
	var lines []string
	for _, line := range strings.Split(logs, "\n") {
		if alertWords.MatchString(line) && !alertSkip.MatchString(line) {
			lines = append(lines, line)
		}
	}
	return lines
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		out, _ := io.ReadAll(r)
		done <- string(out)
	}()
	func() {
		defer func() {
			os.Stdout = old
			w.Close()
		}()
		fn()
	}()
	return <-done
}

// newTestSession serves one 400 response per item of failures, then succeeds
func newTestSession(t *testing.T, refreshStatus int, failures ...string) *SessionManager {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == RefreshSessionEndpoint {
			w.WriteHeader(refreshStatus)
			io.WriteString(w, `{"accessJwt":"`+testToken+`","refreshJwt":"`+testToken+`"}`)
			return
		}
		calls++
		if calls <= len(failures) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, failures[calls-1])
			return
		}
		io.WriteString(w, `{"uri":"at://post","cid":"cid","blob":{"$type":"blob","mimeType":"image/png","size":1}}`)
	}))
	t.Cleanup(srv.Close)

	sm := NewSessionManager(srv.URL)
	sm.accessToken = testToken
	sm.refreshToken = testToken
	return sm
}

func createPost(sm *SessionManager) error {
	_, err := NewRecordManager(sm.baseURL, sm).CreatePost("did:plc:test", "text", nil, nil)
	return err
}

func uploadBlob(sm *SessionManager) error {
	_, err := NewMediaManager(sm.baseURL, sm).UploadBlob([]byte("image"), "image/png")
	return err
}

func TestRetryLogging(t *testing.T) {
	tests := []struct {
		name          string
		call          func(*SessionManager) error
		refreshStatus int
		failures      []string
		wantErr       bool
		wantLog       string
	}{
		{"post recovers from expired token", createPost, 200, []string{expiredToken}, false, "ExpiredToken: Token has expired"},
		{"post recovers from upstream failure", createPost, 200, []string{upstreamFail}, false, "UpstreamFailure: Upstream Failure"},
		{"upload recovers from expired token", uploadBlob, 200, []string{expiredToken}, false, "ExpiredToken: Token has expired"},
		{"post cannot refresh", createPost, 500, []string{expiredToken}, true, "Failed to refresh session"},
		{"upload cannot refresh", uploadBlob, 500, []string{expiredToken}, true, "Failed to refresh session"},
		{"post fails twice", createPost, 200, []string{expiredToken, expiredToken}, true, "AT Protocol error: ExpiredToken"},
		{"post rejected", createPost, 200, []string{badRequest}, true, "AT Protocol error: InvalidRequest"},
		{"upload rejected", uploadBlob, 200, []string{badRequest}, true, "AT Protocol error: InvalidRequest"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := newTestSession(t, tt.refreshStatus, tt.failures...)

			var err error
			logs := captureStdout(t, func() { err = tt.call(sm) })

			assert.Contains(t, logs, tt.wantLog)
			if tt.wantErr {
				assert.Error(t, err)
				assert.NotEmpty(t, alertLines(logs), "a real failure must raise an alert")
			} else {
				assert.NoError(t, err)
				assert.Empty(t, alertLines(logs), "a recovered failure must not raise an alert")
			}
		})
	}
}
