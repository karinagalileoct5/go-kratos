package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Hello, Bounty Hunter!")
}

// ErrLimitExceed is service unavailable due to rate limit exceeded.
var ErrLimitExceed = errors.New("rate limit exceeded")

// Limiter defines the interface for rate limiting.
type Limiter interface {
	Allow(ctx context.Context) (interface{}, error)
}

// ReleasableLimiter extends Limiter with a Release method.
type ReleasableLimiter interface {
	Limiter
	Release(ctx context.Context)
}

// Handler defines the handler function signature.
type Handler func(ctx context.Context, req interface{}) (interface{}, error)

// Middleware defines the middleware function signature.
type Middleware func(Handler) Handler

// RateLimit returns a middleware that rate limits requests.
func RateLimit(limiter Limiter) Middleware {
	return func(handler Handler) Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			_, err = limiter.Allow(ctx)
			if err != nil {
				return nil, ErrLimitExceed
			}

			defer func() {
				if ctx.Err() != nil {
					if rl, ok := limiter.(ReleasableLimiter); ok {
						// Safe release, recover from panic if any (e.g. Redis connection lost)
						defer func() {
							_ = recover()
						}()
						rl.Release(ctx)
					}
				}
			}()

			return handler(ctx, req)
		}
	}
}

// RedisLimiter is a mock/simulated Redis-backed rate limiter.
type RedisLimiter struct {
	mu     sync.Mutex
	tokens int
	limit  int
}

// NewRedisLimiter creates a new RedisLimiter.
func NewRedisLimiter(limit int) *RedisLimiter {
	return &RedisLimiter{
	tokens: limit,
		limit:  limit,
	}
}

// Allow attempts to acquire a token.
func (rl *RedisLimiter) Allow(ctx context.Context) (interface{}, error) { 
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if rl.tokens <= 0 {
		return nil, ErrLimitExceed
	}
	rl.tokens--
	return nil, nil
}

// Release refunds a token back to the limiter.
func (rl *RedisLimiter) Release(ctx context.Context) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if rl.tokens < rl.limit {
		rl.tokens++
	}
}