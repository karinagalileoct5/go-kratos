package main

import (
	"context"
	"errors"
	"testing"
)

func TestRateLimiter_ContextCanceled(t *testing.T) {
	limiter := NewRedisLimiter(1)
	middleware := RateLimit(limiter)

	// Mock handler that cancels the context during execution
	ctx, cancel := context.WithCancel(context.Background())
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		cancel() // cancel the context mid-execution
		return nil, context.Canceled
	}

	h := middleware(handler)
	_, err := h(ctx, "test-request")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Verify that the token was released and we can make another request
	if limiter.tokens != 1 {
		t.Fatalf("expected token count to be 1, got %d", limiter.tokens)
	}

	// Subsequent request should pass
	ctx2 := context.Background()
	handler2 := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}
	h2 := middleware(handler2)
	reply, err := h2(ctx2, "test-request-2")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if reply != "success" {
		t.Fatalf("expected success, got %v", reply)
	}
}

type PanickingLimiter struct {
	*RedisLimiter
}

func (pl *PanickingLimiter) Release(ctx context.Context) {
	panic("redis connection lost")
}

func TestRateLimiter_ReleasePanicSafety(t *testing.T) {
	limiter := &PanickingLimiter{NewRedisLimiter(1)}
	middleware := RateLimit(limiter)

	ctx, cancel := context.WithCancel(context.Background())
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		cancel()
		return nil, context.Canceled
	}

	h := middleware(handler)

	// This should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("middleware panicked: %v", r)
		}
	}()

	_, err := h(ctx, "test-request")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}