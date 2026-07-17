package auth

import (
	"context"
	"net/http"
	"testing"
	"time"
)

const cooldownTestTolerance = 2 * time.Second

func registerCooldownTestAuth(t *testing.T, manager *Manager, id string) {
	t.Helper()
	_, err := manager.Register(context.Background(), &Auth{
		ID:       id,
		Provider: "codex",
		Status:   StatusActive,
	})
	if err != nil {
		t.Fatalf("register auth: %v", err)
	}
}

func assertCooldownNear(t *testing.T, next, before, after time.Time, want time.Duration) {
	t.Helper()
	minimum := before.Add(want)
	maximum := after.Add(want).Add(cooldownTestTolerance)
	if next.Before(minimum) || next.After(maximum) {
		t.Fatalf("cooldown deadline %v outside [%v, %v]", next, minimum, maximum)
	}
}

func TestManager_MarkResult_UnauthorizedAuthUsesThreeHourCooldown(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	registerCooldownTestAuth(t, manager, "auth-401")

	before := time.Now()
	manager.MarkResult(context.Background(), Result{
		AuthID:   "auth-401",
		Provider: "codex",
		Error: &Error{
			HTTPStatus: http.StatusUnauthorized,
			Message:    "unauthorized",
		},
	})
	after := time.Now()

	updated, ok := manager.GetByID("auth-401")
	if !ok {
		t.Fatal("updated auth not found")
	}
	assertCooldownNear(t, updated.NextRetryAfter, before, after, 3*time.Hour)
}

func TestManager_MarkResult_UnauthorizedModelUsesThreeHourCooldown(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	registerCooldownTestAuth(t, manager, "model-401")

	before := time.Now()
	manager.MarkResult(context.Background(), Result{
		AuthID:   "model-401",
		Provider: "codex",
		Model:    "gpt-5.4-mini",
		Error: &Error{
			HTTPStatus: http.StatusUnauthorized,
			Message:    "unauthorized",
		},
	})
	after := time.Now()

	updated, ok := manager.GetByID("model-401")
	if !ok {
		t.Fatal("updated auth not found")
	}
	state := updated.ModelStates["gpt-5.4-mini"]
	if state == nil {
		t.Fatal("model state not found")
	}
	assertCooldownNear(t, state.NextRetryAfter, before, after, 3*time.Hour)
}

func TestManager_MarkResult_QuotaAuthUsesThreeHourMinimum(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	registerCooldownTestAuth(t, manager, "auth-429")

	before := time.Now()
	manager.MarkResult(context.Background(), Result{
		AuthID:   "auth-429",
		Provider: "codex",
		Error: &Error{
			HTTPStatus: http.StatusTooManyRequests,
			Message:    "quota",
		},
	})
	after := time.Now()

	updated, ok := manager.GetByID("auth-429")
	if !ok {
		t.Fatal("updated auth not found")
	}
	assertCooldownNear(t, updated.NextRetryAfter, before, after, 3*time.Hour)
}

func TestManager_MarkResult_QuotaModelUsesThreeHourMinimum(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	registerCooldownTestAuth(t, manager, "model-429")

	before := time.Now()
	manager.MarkResult(context.Background(), Result{
		AuthID:   "model-429",
		Provider: "codex",
		Model:    "gpt-5.4-mini",
		Error: &Error{
			HTTPStatus: http.StatusTooManyRequests,
			Message:    "quota",
		},
	})
	after := time.Now()

	updated, ok := manager.GetByID("model-429")
	if !ok {
		t.Fatal("updated auth not found")
	}
	state := updated.ModelStates["gpt-5.4-mini"]
	if state == nil {
		t.Fatal("model state not found")
	}
	assertCooldownNear(t, state.NextRetryAfter, before, after, 3*time.Hour)
}

func TestManager_MarkResult_QuotaPreservesLongerRetryAfter(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	registerCooldownTestAuth(t, manager, "auth-429-long")
	retryAfter := 5 * time.Hour

	before := time.Now()
	manager.MarkResult(context.Background(), Result{
		AuthID:     "auth-429-long",
		Provider:   "codex",
		RetryAfter: &retryAfter,
		Error: &Error{
			HTTPStatus: http.StatusTooManyRequests,
			Message:    "quota",
		},
	})
	after := time.Now()

	updated, ok := manager.GetByID("auth-429-long")
	if !ok {
		t.Fatal("updated auth not found")
	}
	assertCooldownNear(t, updated.NextRetryAfter, before, after, retryAfter)
}
