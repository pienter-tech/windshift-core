package scm

import (
	"io"
	"net/http"
	"strings"
)

// Fork-local HTTP stubs. Named distinctly so they cannot collide with helpers
// in tests overlaid from the private core-tests repository.

type forkRoundTripFunc func(*http.Request) (*http.Response, error)

func (f forkRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func forkJSONResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}
