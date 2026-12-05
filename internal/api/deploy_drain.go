package api

import (
	"net/http"

	"github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
)

// WithDeploymentDrain must be wrapped by control-token authentication.
func WithDeploymentDrain(next http.Handler, q *jobs.Queue) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", next)
	mux.HandleFunc("POST /v1/operations/deploy-drain", func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 {
			reply(w, http.StatusBadRequest, map[string]string{"error": "request body must be empty"})
			return
		}
		if !q.HoldForDeploy() {
			reply(w, http.StatusConflict, map[string]string{"error": "render queue is not idle"})
			return
		}
		reply(w, http.StatusOK, map[string]int{"hold_seconds": int(jobs.DeploymentHoldDuration.Seconds())})
	})
	return mux
}
