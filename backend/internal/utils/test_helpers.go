package utils

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// GinJSONContentType is the Content-Type Gin sets on JSON responses.
const GinJSONContentType = "application/json; charset=utf-8"

// AssertGinJSONResponse checks the recorder has Gin's JSON Content-Type, a non-empty body,
// unmarshals the body into T, then runs check. Stops before check if headers or body are wrong.
func AssertGinJSONResponse[T any](t *testing.T, testName string, w *httptest.ResponseRecorder, check func(*testing.T, T)) {
	t.Helper()
	if w.Header().Get("Content-Type") != GinJSONContentType {
		t.Errorf("%s: Expected JSON content type, got %s", testName, w.Header().Get("Content-Type"))
		return
	}
	if w.Body.Len() == 0 {
		t.Errorf("%s: expected a response body, but got an empty one", testName)
		return
	}
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("%s: Failed to parse response as JSON: %v", testName, err)
	}
	check(t, v)
}
