package messaging

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestResilientBus_RetryAndSuccess(t *testing.T) {
	var attempts atomic.Int32
	bus := NewResilientBus("", func(ctx context.Context, ev DomainEvent) error {
		if attempts.Add(1) < 2 {
			return errors.New("temporary smtp/telegram outage")
		}
		return nil
	})
	bus.retryDelay = 10 * time.Millisecond
	defer bus.Close()

	if err := bus.Publish(context.Background(), DomainEvent{
		EventID:    "evt-retry-ok",
		RoutingKey: "erp.approval.approved",
		Payload:    map[string]interface{}{"summary": "Leave approved"},
	}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := bus.Stats()
		if st.Processed == 1 && st.Retried == 1 && st.DeadLetters == 0 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("expected 1 processed + 1 retried + 0 dlq, got %+v", bus.Stats())
}

func TestResilientBus_PermanentFailureGoesToDeadLetter(t *testing.T) {
	bus := NewResilientBus("", func(ctx context.Context, ev DomainEvent) error {
		return errors.New("permanent downstream failure")
	})
	bus.retryDelay = 10 * time.Millisecond
	defer bus.Close()

	if err := bus.Publish(context.Background(), DomainEvent{
		EventID:    "evt-dlq-1",
		RoutingKey: "erp.payroll.exported",
	}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := bus.Stats()
		if st.DeadLetters == 1 && st.Retried == 2 {
			dls := bus.DeadLetters()
			if len(dls) != 1 || dls[0].EventID != "evt-dlq-1" {
				t.Fatalf("unexpected dead letters: %+v", dls)
			}
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("expected 1 dead letter after 2 retries, got %+v", bus.Stats())
}
