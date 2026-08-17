package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeOversizedTrailingJSONRejected(t *testing.T) {
	body := `{"content":"A=1"}` + strings.Repeat(" ", 1<<20) + `{}`
	req := httptest.NewRequest(http.MethodPost, "/parse", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	New().Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("trailing JSON beyond decoder limit status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
