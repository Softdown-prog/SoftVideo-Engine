package jobs

import (
 "errors"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type Status string
const (
 Queued Status = "queued"
 Running Status = "running"
 Succeeded Status = "succeeded"
 Failed Status = "failed"
 Cancelled Status = "cancelled"
)

var (
 ErrNotFound = errors.New("job not found")
 ErrFull = errors.New("job capacity reached")
 ErrConflict = errors.New("job is not cancellable or output is not ready")
 ErrClosed = errors.New("queue unavailable")
 ErrInvalid = errors.New("invalid render project")
)

type Job struct {
 ID string `json:"id"`
 Status Status `json:"status"`
 Project timeline.Project `json:"project"`
 CreatedAt time.Time `json:"created_at"`
 UpdatedAt time.Time `json:"updated_at"`
 Error string `json:"error,omitempty"`
}
