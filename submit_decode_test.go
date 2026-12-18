package rendobar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Submit bodies as production sends them. The generated union picks a variant by its exact
// key set, so any key the vendored spec does not list (terminal, or the next one) must not
// cost Created its fields.
func TestCreateDecodesProductionSubmitBodies(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		replayed bool
		url      string
	}{
		{"created", 201, `{"data":{"id":"job_a","status":"waiting","terminal":false}}`, false, ""},
		{"replayed", 200, `{"data":{"id":"job_a","status":"dispatched","terminal":false,"idempotent":true}}`, true, ""},
		{"replayed with a key the spec lacks", 200, `{"data":{"id":"job_a","status":"complete","terminal":true,"idempotent":true,"later":1}}`, true, ""},
		{"completed on submit", 200, `{"data":{"id":"job_a","status":"complete","terminal":true,"url":"data:text/plain;base64,eA=="}}`, false, "data:text/plain;base64,eA=="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			c := New(WithAPIKey("rb_test"), WithBaseURL(srv.URL))
			got, err := c.Jobs.Create(context.Background(), CreateParams{Params: FfprobeParams{Command: "https://example.com/a.mp4"}})
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != "job_a" || got.Replayed != tc.replayed || got.URL != tc.url {
				t.Fatalf("got %+v, want id job_a, replayed %v, url %q", *got, tc.replayed, tc.url)
			}
		})
	}
}
