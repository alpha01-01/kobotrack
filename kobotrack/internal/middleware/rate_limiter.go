package middleware

import (
	"net/http"
	"sync"
	"time"
)

const (
	// MaxFailedAttempts is the number of failed login attempts before blocking
	MaxFailedAttempts = 5
	// BlockWindow is how long to block an IP after too many failures
	BlockWindow = 15 * time.Minute
	// AttemptWindow is the time window for counting failed attempts
	AttemptWindow = 15 * time.Minute
)

// AttemptInfo holds rate limit info for an IP
type AttemptInfo struct {
	Count        int       `json:"failed_count"`
	FirstAttempt time.Time `json:"first_attempt"`
	BlockedUntil time.Time `json:"blocked_until"`
}

// RateLimiter tracks login attempts per IP (in-memory; upgrade to Redis later)
type RateLimiter struct {
	mu       sync.RWMutex
	attempts map[string]*attemptRecord
	blocked  map[string]*blockRecord
}

type attemptRecord struct {
	count        int
	firstAttempt time.Time
}

type blockRecord struct {
	blockedUntil time.Time
	firstAttempt time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter() *RateLimiter {
	rl := &RateLimiter{
		attempts: make(map[string]*attemptRecord),
		blocked:  make(map[string]*blockRecord),
	}
	// Start cleanup goroutine to remove expired entries
	go rl.cleanup()
	return rl
}

// RecordFailedAttempt records a failed login attempt for the IP
func (rl *RateLimiter) RecordFailedAttempt(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Clean expired attempts for this IP
	if rec, ok := rl.attempts[ip]; ok {
		if now.Sub(rec.firstAttempt) > AttemptWindow {
			delete(rl.attempts, ip)
		}
	}

	rec, ok := rl.attempts[ip]
	if !ok {
		rl.attempts[ip] = &attemptRecord{count: 1, firstAttempt: now}
		return
	}

	rec.count++
	if rec.count >= MaxFailedAttempts {
		rl.blocked[ip] = &blockRecord{
			blockedUntil: now.Add(BlockWindow),
			firstAttempt: rec.firstAttempt,
		}
		// Reset attempts after blocking so we don't double-count
		delete(rl.attempts, ip)
	}
}

// RecordSuccessfulLogin clears rate limit state for the IP
func (rl *RateLimiter) RecordSuccessfulLogin(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.attempts, ip)
	delete(rl.blocked, ip)
}

// IsBlocked returns whether the IP is currently blocked and until when
func (rl *RateLimiter) IsBlocked(ip string) (bool, time.Time) {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	br, ok := rl.blocked[ip]
	if !ok {
		return false, time.Time{}
	}
	if time.Now().After(br.blockedUntil) {
		return false, time.Time{}
	}
	return true, br.blockedUntil
}

// GetBlockedIPs returns all currently blocked IPs
func (rl *RateLimiter) GetBlockedIPs() []string {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	now := time.Now()
	var ips []string
	for ip, br := range rl.blocked {
		if br != nil && now.Before(br.blockedUntil) {
			ips = append(ips, ip)
		}
	}
	return ips
}

// GetAttemptInfo returns attempt info for an IP (for blocked IPs)
func (rl *RateLimiter) GetAttemptInfo(ip string) *AttemptInfo {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	br, ok := rl.blocked[ip]
	if !ok || br == nil || time.Now().After(br.blockedUntil) {
		return nil
	}

	return &AttemptInfo{
		Count:        MaxFailedAttempts,
		FirstAttempt: br.firstAttempt,
		BlockedUntil: br.blockedUntil,
	}
}

// UnblockIP manually unblocks an IP (admin only)
func (rl *RateLimiter) UnblockIP(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.blocked, ip)
	delete(rl.attempts, ip)
}

// cleanup periodically removes expired entries
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, br := range rl.blocked {
			if br != nil && now.After(br.blockedUntil) {
				delete(rl.blocked, ip)
			}
		}
		for ip, rec := range rl.attempts {
			if now.Sub(rec.firstAttempt) > AttemptWindow {
				delete(rl.attempts, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// LoginRateLimitMiddleware wraps the login route to reject blocked IPs before the handler runs
func LoginRateLimitMiddleware(rateLimiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := GetClientIP(r)
			blocked, blockedUntil := rateLimiter.IsBlocked(ip)
			if blocked {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"Too many failed login attempts. Try again after ` + blockedUntil.Format(time.RFC3339) + `"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
