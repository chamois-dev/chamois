package survey_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/chamois-dev/chamois/internal/survey"
	"github.com/chamois-dev/chamois/internal/web"
)

func TestHandler_Create(t *testing.T) {
	q, err := newTestDB()
	if err != nil {
		t.Errorf("create test database: %v", err)
	}

	renderer, err := web.NewRenderer()
	if err != nil {
		t.Errorf("create test renderer: %v", err)
	}

	deps := survey.Deps{Q: q, Renderer: renderer}

	type kv struct {
		Key   string
		Value string
	}

	newReq := func(kvs ...kv) *http.Request {
		r := httptest.NewRequest(
			http.MethodPost,
			"/surveys",
			nil,
		)

		r.PostForm = make(url.Values)
		for _, kv := range kvs {
			r.PostForm.Add(kv.Key, kv.Value)
		}

		return r
	}

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r    *http.Request
		code int
	}{
		{
			name: "valid option",
			r:    newReq(kv{Key: "rating", Value: "Poor"}),
			code: http.StatusCreated,
		},
		{
			name: "invalid option",
			r:    newReq(kv{Key: "rating", Value: "invalid"}),
			code: http.StatusBadRequest,
		},
		{
			name: "extra field",
			r:    newReq(kv{"rating", "Good"}, kv{"user", "admin"}),
			code: http.StatusCreated,
		},
		{
			name: "empty payload",
			r:    newReq(kv{}),
			code: http.StatusBadRequest,
		},
		{
			name: "missing field",
			r:    newReq(kv{Key: "", Value: ""}),
			code: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := survey.NewHandler(deps)
			w := httptest.NewRecorder()
			h.Create(w, tt.r)

			if w.Code != tt.code {
				t.Errorf("expected code: %v, got: %v", tt.code, w.Code)
			}
		})
	}
}
