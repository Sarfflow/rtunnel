package tunnel

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedactRemoteURLRemovesCredentialsAndRoutingPath(t *testing.T) {
	const raw = "wss://user:password@example.test:443/jupyter/id/path-token/proxy/?token=query-token#fragment"
	got := RedactRemoteURL(raw)
	if got != "wss://example.test:443" {
		t.Fatalf("got %q", got)
	}
	for _, secret := range []string{"user", "password", "path-token", "query-token", "fragment"} {
		if strings.Contains(got, secret) {
			t.Fatalf("redacted URL contains %q", secret)
		}
	}
}

func TestRedactRemoteURLFailsClosed(t *testing.T) {
	if got := RedactRemoteURL("not-a-url"); got != "<redacted>" {
		t.Fatalf("got %q", got)
	}
}

func TestClientProbeErrorRedactsRemoteURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	const credential = "synthetic-credential"
	remoteURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/jupyter/" + credential + "/?token=" + credential
	client := NewClient(remoteURL, "127.0.0.1:0", false)
	err := client.Start()
	if err == nil {
		t.Fatal("expected the WebSocket probe to fail")
	}
	if strings.Contains(err.Error(), credential) {
		t.Fatal("probe error exposed the authenticated remote URL")
	}
}
