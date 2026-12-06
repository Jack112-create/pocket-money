package health

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	Handler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}

	expected := `{"status":"ok"}`

	if strings.TrimSpace(recorder.Body.String()) != expected {
		t.Errorf("expected %s, got %s",
			expected, recorder.Body.String())
	}
}
