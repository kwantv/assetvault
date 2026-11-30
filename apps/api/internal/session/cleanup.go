package session

import (
	"context"
	"log"
	"time"
)

const SessionCleanupInterval = time.Hour

func (s *Service) RunCleanup(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = SessionCleanupInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if err := s.DeleteExpired(ctx); err != nil {
				log.Printf("session cleanup failed: %v", err)
			}
		}
	}
}
