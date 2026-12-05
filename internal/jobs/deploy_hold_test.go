package jobs

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestDeploymentHoldDoesNotInterruptRenderAndBlocksSubmissions(t *testing.T) {
	release := make(chan struct{})
	q, err := New(t.TempDir(), rendererFunc(func(ctx context.Context, _ timeline.Project, target string) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
			return os.WriteFile(target, []byte("render"), 0600)
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	j, err := q.Submit(project())
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, q, j.ID, Running)
	if q.HoldForDeploy() {
		t.Fatal("accepted deployment during render")
	}
	close(release)
	waitStatus(t, q, j.ID, Succeeded)
	if !q.HoldForDeploy() {
		t.Fatal("idle queue refused deployment hold")
	}
	if _, err := q.Submit(project()); !errors.Is(err, ErrClosed) {
		t.Fatalf("submission during deployment hold: %v", err)
	}
	q.mu.Lock()
	q.deployHoldUntil = time.Now().Add(-time.Second)
	q.mu.Unlock()
	if _, err := q.Submit(project()); err != nil {
		t.Fatalf("submission after hold expiry: %v", err)
	}
}
