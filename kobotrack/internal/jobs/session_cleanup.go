package jobs

import (
	"KoboTC/internal/logging"
	"KoboTC/internal/repository"
	"time"

	"go.uber.org/zap"
)

// StartSessionCleanup starts a background goroutine that periodically
// removes expired or inactive sessions. interval controls how often the job runs.
// inactivityDuration specifies how long a session with no activity is considered expired.
func StartSessionCleanup(sessionRepo *repository.SessionRepository, interval time.Duration, inactivityDuration time.Duration, stopCh <-chan struct{}) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				cutoff := time.Now().Add(-inactivityDuration)
				if err := sessionRepo.DeleteExpiredInactive(cutoff); err != nil {
					logging.Logger.Error("session cleanup error",
						zap.Error(err),
					)
				}
			case <-stopCh:
				ticker.Stop()
				return
			}
		}
	}()
}
