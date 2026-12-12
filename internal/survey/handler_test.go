package survey_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chamois-dev/chamois/internal/survey"
)

func TestHandler_Create(t *testing.T) {
	q, err := newTestDB()
	if err != nil {
		t.Errorf("create test database: %v", err)
	}

	newReq := func(payload []byte) *http.Request {
		return httptest.NewRequest(
			http.MethodPost,
			"/api/surveys",
			bytes.NewBuffer(payload),
		)
	}

	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		deps survey.Deps
		// Named input parameters for target function.
		r    *http.Request
		code int
	}{
		{
			name: "valid option",
			deps: survey.Deps{Q: q},
			r:    newReq([]byte(`{"rating": "Good"}`)),
			code: http.StatusCreated,
		},
		{
			name: "invalid option",
			deps: survey.Deps{Q: q},
			r:    newReq([]byte(`{"rating": "invalid"}`)),
			code: http.StatusBadRequest,
		},
		{
			name: "extra field",
			deps: survey.Deps{Q: q},
			r:    newReq([]byte(`{"rating": "Good", "user": "admin"}`)),
			code: http.StatusBadRequest,
		},
		{
			name: "empty payload",
			deps: survey.Deps{Q: q},
			r:    newReq([]byte{}),
			code: http.StatusBadRequest,
		},
		{
			name: "missing field",
			deps: survey.Deps{Q: q},
			r:    newReq([]byte(`{}`)),
			code: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := survey.NewHandler(tt.deps)
			w := httptest.NewRecorder()
			h.Create(w, tt.r)

			if w.Code != tt.code {
				t.Errorf("expected code: %v, got: %v", tt.code, w.Code)
			}
		})
	}
}
