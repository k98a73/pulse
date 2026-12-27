package feature_test

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/event"
	"go.laravel.com/laraveltest"

	"app/events"
	"app/tests"
)

// A Pusher app is reached through the Reverb connection, so the production settings
// (REVERB_HOST, REVERB_PORT, REVERB_APP_ID, REVERB_APP_KEY, REVERB_APP_SECRET) must
// produce a request that Pusher's HTTP API accepts.
func TestAMonitorCheckIsPublishedToThePusherHTTPAPI(t *testing.T) {
	// Given: a fake Pusher HTTP API that records each request, and an app configured for it.
	var path, rawQuery string
	var body []byte
	pusher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, rawQuery = r.URL.Path, r.URL.RawQuery
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer pusher.Close()
	port := pusher.Listener.Addr().(*net.TCPAddr).Port

	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "123456",
		"REVERB_APP_KEY":       "pusher-key",
		"REVERB_APP_SECRET":    "pusher-secret",
		"REVERB_HOST":          "127.0.0.1",
		"REVERB_PORT":          strconv.Itoa(port),
		"REVERB_SCHEME":        "http",
	}))

	// When: a check result is broadcast to a team.
	err := event.Dispatch(client.Context(), events.MonitorChecked{MonitorID: 1, TeamID: 2, Ok: true})

	// Then: the request goes to the app's events path and is signed as Pusher expects.
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if path != "/apps/123456/events" {
		t.Fatalf("path = %q, want /apps/123456/events", path)
	}
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if query.Get("auth_key") != "pusher-key" || query.Get("auth_version") != "1.0" {
		t.Fatalf("auth_key/auth_version = %q/%q", query.Get("auth_key"), query.Get("auth_version"))
	}
	digest := md5.Sum(body)
	if query.Get("body_md5") != hex.EncodeToString(digest[:]) {
		t.Fatalf("body_md5 does not match the body")
	}
	signed := "POST\n/apps/123456/events\n" + strings.SplitN(rawQuery, "&auth_signature=", 2)[0]
	mac := hmac.New(sha256.New, []byte("pusher-secret"))
	mac.Write([]byte(signed))
	if query.Get("auth_signature") != hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("auth_signature does not match the Pusher string to sign")
	}

	var payload struct {
		Name     string   `json:"name"`
		Channels []string `json:"channels"`
		Data     string   `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("body: %v", err)
	}
	if len(payload.Channels) != 1 || payload.Channels[0] != "private-teams.2" || payload.Data == "" {
		t.Fatalf("body = %+v, want one channel private-teams.2 with data", payload)
	}
}
