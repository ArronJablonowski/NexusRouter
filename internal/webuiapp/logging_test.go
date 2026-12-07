package webuiapp

import (
	"context"
	contract "github.com/ArronJablonowski/NexusRouter/webui"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoggingRequiresAuthenticationAndReadOnlyGET(t *testing.T) {
	h := mutationHandlerFixture(t, MutationServices{})
	calls := 0
	h.inspections.Logging = func(context.Context) (contract.LoggingPage, error) {
		calls++
		return contract.LoggingPage{Version: 1, ObservedAt: time.Now().UTC(), Items: []contract.LogLocation{}}, nil
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, browserRequest(http.MethodGet, "/app/api/v1/logging", ""))
	if w.Code != 401 || calls != 0 {
		t.Fatal("unauthorized metadata", w.Code)
	}
	cookie, _ := authenticateBrowser(t, h)
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		r := browserRequest(method, "/app/api/v1/logging", "")
		r.Body = http.NoBody
		r.AddCookie(cookie)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if method == http.MethodGet {
			if w.Code != 200 || calls != 1 {
				t.Fatal("metadata unavailable", w.Code)
			}
		} else if w.Code < 400 || calls != 0 {
			t.Fatal("mutation accepted")
		}
	}
}

func TestTelegramActivityRequiresSessionAndReadOnlyGET(t *testing.T) {
	h := mutationHandlerFixture(t, MutationServices{})
	calls := 0
	h.inspections.TelegramActivity = func(context.Context) (contract.TelegramActivityPage, error) {
		calls++
		return contract.TelegramActivityPage{Version: 1, Enabled: true, Items: []contract.TelegramActivityEntry{}}, nil
	}
	path := "/app/api/v1/logging/telegram"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, browserRequest(http.MethodGet, path, ""))
	if w.Code != 401 || calls != 0 {
		t.Fatal("activity returned without a session", w.Code)
	}
	cookie, _ := authenticateBrowser(t, h)
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, path}, {http.MethodGet, path + "?file=other"}, {http.MethodGet, path},
	} {
		r := browserRequest(tc.method, tc.path, "")
		r.Body = http.NoBody
		r.AddCookie(cookie)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if tc.method == http.MethodGet && tc.path == path {
			if w.Code != 200 || calls != 1 || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("private activity read failed", w.Code, w.Header())
			}
		} else if w.Code < 400 || calls != 0 {
			t.Fatal("unexpected request reached activity reader", w.Code)
		}
	}
}
