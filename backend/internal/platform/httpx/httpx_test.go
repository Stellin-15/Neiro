package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

func TestWriteError(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(logging.NewContext(r.Context(), &logging.Info{RequestID: "abc"}))
	w := httptest.NewRecorder()

	WriteError(w, r, http.StatusNotFound, CodeNotFound, "no such track")

	var body struct {
		Error map[string]string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != 404 || body.Error["code"] != "not_found" ||
		body.Error["message"] != "no such track" || body.Error["request_id"] != "abc" {
		t.Errorf("got %d %v", w.Code, body.Error)
	}
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name, contentType, body string
		want                    error
	}{
		{"valid", "application/json; charset=utf-8", `{"name":"a"}`, nil},
		{"wrong type", "text/plain", `{"name":"a"}`, ErrNotJSON},
		{"unknown field", "application/json", `{"admin":true}`, ErrBadJSON},
		{"two values", "application/json", `{} {}`, ErrBadJSON},
		{"too large", "application/json", `{"name":"` + strings.Repeat("a", maxBody) + `"}`, ErrTooLarge},
	}
	for _, tc := range tests {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.contentType)
		var dst struct {
			Name string `json:"name"`
		}
		if err := DecodeJSON(httptest.NewRecorder(), r, &dst); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}
