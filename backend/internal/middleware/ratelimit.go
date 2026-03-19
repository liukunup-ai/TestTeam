package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// RateLimitConfig holds the rate limiting configuration.
type RateLimitConfig struct {
	RequestsPerMinute int            // Number of requests allowed per minute (per tenant)
	BurstSize         int            // Maximum burst size (tokens in bucket)
	SkipPaths         []string       // Paths to skip rate limiting
	CustomLimits      map[string]int // Custom limits per tenant (tenant_id -> requests per minute)
}

// TokenBucket represents a token bucket for rate limiting.
type TokenBucket struct {
	tokens     float64
	maxTokens  float64
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu         sync.Mutex
}

// NewTokenBucket creates a new token bucket.
func NewTokenBucket(maxTokens float64, refillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Take attempts to take a token from the bucket.
func (tb *TokenBucket) Take() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens
	}
	tb.lastRefill = now

	// Try to take a token
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}

	return false
}

// Tokens returns the current number of tokens available.
func (tb *TokenBucket) Tokens() float64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tokens := tb.tokens + elapsed*tb.refillRate
	if tokens > tb.maxTokens {
		tokens = tb.maxTokens
	}
	return tokens
}

// RateLimiter manages rate limiting for multiple tenants.
type RateLimiter struct {
	config  *RateLimitConfig
	buckets map[string]*TokenBucket // keyed by tenant_id
	mu      sync.RWMutex
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(config *RateLimitConfig) *RateLimiter {
	if config.RequestsPerMinute <= 0 {
		config.RequestsPerMinute = 60 // default 60 requests per minute
	}
	if config.BurstSize <= 0 {
		config.BurstSize = config.RequestsPerMinute // default burst = requests per minute
	}

	return &RateLimiter{
		config:  config,
		buckets: make(map[string]*TokenBucket),
	}
}

// getBucket gets or creates a token bucket for a tenant.
func (rl *RateLimiter) getBucket(tenantID string) *TokenBucket {
	rl.mu.RLock()
	bucket, exists := rl.buckets[tenantID]
	rl.mu.RUnlock()

	if exists {
		return bucket
	}

	// Create new bucket
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Double-check after acquiring write lock
	if bucket, exists := rl.buckets[tenantID]; exists {
		return bucket
	}

	// Get limit for this tenant
	limit := rl.config.RequestsPerMinute
	if customLimit, ok := rl.config.CustomLimits[tenantID]; ok {
		limit = customLimit
	}

	refillRate := float64(limit) / 60.0 // tokens per second
	bucket = NewTokenBucket(float64(rl.config.BurstSize), refillRate)
	rl.buckets[tenantID] = bucket

	return bucket
}

// Allow checks if a request is allowed for the given tenant.
func (rl *RateLimiter) Allow(tenantID string) bool {
	bucket := rl.getBucket(tenantID)
	return bucket.Take()
}

// RemainingTokens returns the number of remaining tokens.
func (rl *RateLimiter) RemainingTokens(tenantID string) int {
	bucket := rl.getBucket(tenantID)
	return int(bucket.Tokens())
}

// RateLimitMiddleware handles HTTP rate limiting.
type RateLimitMiddleware struct {
	limiter *RateLimiter
	config  *RateLimitConfig
}

// NewRateLimitMiddleware creates a new rate limit middleware.
func NewRateLimitMiddleware(config *RateLimitConfig) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		limiter: NewRateLimiter(config),
		config:  config,
	}
}

// Middleware returns the HTTP middleware handler.
func (m *RateLimitMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip paths that don't require rate limiting
		if m.shouldSkip(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		// Get tenant ID from context (set by JWT middleware)
		tenantID, _ := GetTenantID(r.Context())
		if tenantID == "" {
			// Fall back to IP-based limiting
			tenantID = getClientIP(r)
		}

		// Get limit for this tenant
		limit := m.config.RequestsPerMinute
		if customLimit, ok := m.config.CustomLimits[tenantID]; ok {
			limit = customLimit
		}

		// Check if request is allowed
		if !m.limiter.Allow(tenantID) {
			// Set rate limit headers
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(1*time.Minute).Unix()))

			// Return 429 Too Many Requests
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"rate limit exceeded","message":"Too many requests. Please try again later."}`))
			return
		}

		// Set rate limit headers for successful requests
		remaining := m.limiter.RemainingTokens(tenantID)
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(1*time.Minute).Unix()))

		next.ServeHTTP(w, r)
	})
}

// shouldSkip checks if the path should skip rate limiting.
func (m *RateLimitMiddleware) shouldSkip(path string) bool {
	for _, skipPath := range m.config.SkipPaths {
		if path == skipPath || hasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// GetLimiter returns the underlying rate limiter.
func (m *RateLimitMiddleware) GetLimiter() *RateLimiter {
	return m.limiter
}

// ResetLimiter resets the rate limiter for a specific tenant.
// Useful for testing or admin operations.
func (m *RateLimitMiddleware) ResetLimiter(tenantID string) {
	m.limiter.mu.Lock()
	defer m.limiter.mu.Unlock()
	delete(m.limiter.buckets, tenantID)
}

// RateLimitHandler provides an HTTP handler for rate limit configuration.
type RateLimitHandler struct {
	limiter *RateLimiter
	config  *RateLimitConfig
}

// NewRateLimitHandler creates a new rate limit handler.
func NewRateLimitHandler(config *RateLimitConfig) *RateLimitHandler {
	return &RateLimitHandler{
		limiter: NewRateLimiter(config),
		config:  config,
	}
}

// GetStatus returns the current rate limit status for a tenant.
func (h *RateLimitHandler) GetStatus(tenantID string) map[string]interface{} {
	limit := h.config.RequestsPerMinute
	if customLimit, ok := h.config.CustomLimits[tenantID]; ok {
		limit = customLimit
	}

	remaining := h.limiter.RemainingTokens(tenantID)

	return map[string]interface{}{
		"tenant_id":           tenantID,
		"limit":               limit,
		"remaining":           remaining,
		"reset_at":            time.Now().Add(1 * time.Minute).Unix(),
		"requests_per_minute": limit,
	}
}

// ServeHTTP handles rate limit status requests.
func (h *RateLimitHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get tenant from context
	tenantID, _ := GetTenantID(r.Context())
	if tenantID == "" {
		tenantID = "default"
	}

	switch r.Method {
	case http.MethodGet:
		// Return status for tenant
		status := h.GetStatus(tenantID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"tenant_id":"%s","limit":%d,"remaining":%d,"reset_at":%d}`,
			status["tenant_id"], status["limit"], status["remaining"], status["reset_at"])

	case http.MethodPost:
		// Set custom limit (admin only - in production add proper auth)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"custom limits not yet implemented"}`))

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GlobalRateLimiter provides a global rate limiter instance.
var globalRateLimiter *RateLimiter
var globalRateLimiterOnce sync.Once

// GetGlobalRateLimiter returns a singleton global rate limiter.
func GetGlobalRateLimiter() *RateLimiter {
	globalRateLimiterOnce.Do(func() {
		globalRateLimiter = NewRateLimiter(&RateLimitConfig{
			RequestsPerMinute: 60,
			BurstSize:         60,
		})
	})
	return globalRateLimiter
}

// RateLimitInfo holds rate limit information for context.
type RateLimitInfo struct {
	Limit     int
	Remaining int
	ResetAt   time.Time
}

const rateLimitInfoKey contextKey = "rate_limit_info"

// SetRateLimitInfo sets rate limit info in the context.
func SetRateLimitInfo(ctx context.Context, info RateLimitInfo) context.Context {
	return context.WithValue(ctx, rateLimitInfoKey, info)
}

// GetRateLimitInfo gets rate limit info from the context.
func GetRateLimitInfo(ctx context.Context) (RateLimitInfo, bool) {
	info, ok := ctx.Value(rateLimitInfoKey).(RateLimitInfo)
	return info, ok
}
