package jobs

import "time"

const DeploymentHoldDuration = 90 * time.Second

// HoldForDeploy atomically rejects new submissions only when there is no
// unfinished work. The hold expires if the deployment process disappears.
func (q *Queue) HoldForDeploy() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed || q.activeID != "" {
		return false
	}
	for _, j := range q.jobs {
		if j.Status == Queued || j.Status == Running {
			return false
		}
	}
	q.deployHoldUntil = q.now().Add(DeploymentHoldDuration)
	return true
}
