package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
	"github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
)

func TestDeployDrainRequiresControlTokenAndMaintenanceOptIn(t *testing.T) {
	q, err := jobs.New(t.TempDir(), jobRenderer{})
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	control, read := strings.Repeat("a", 64), strings.Repeat("b", 64)
	policy, err := auth.NewPolicy(control, read)
	if err != nil {
		t.Fatal(err)
	}
	normal := NewWithJobs(nil, q)
	protected := WithAuth(WithDeploymentDrain(normal, q), policy)
	const route = "/v1/operations/deploy-drain"
	check := func(handler http.Handler, token, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", route, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status=%d want=%d", w.Code, want)
		}
	}
	check(WithAuth(normal, policy), control, "", 404)
	check(protected, "", "", 401)
	check(protected, read, "", 403)
	check(protected, control, "{}", 400)
	check(protected, control, "", 200)
}
