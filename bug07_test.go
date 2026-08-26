package eventbus_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-eventbus"
	"github.com/LYH2263/go-eventbus/internal/event"
)

func TestBug07_DispatchRespectsCancel(t *testing.T) {
	h := eventbus.New()
	defer h.Close()
	subID, err := h.Subscribe(context.Background(), "alerts/fired", func(e *eventbus.Envelope) error {
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	env := event.NewEnvelope("alerts/fired", []byte("x"), nil)
	_, err = h.Core().RawDispatch(ctx, env, []string{subID})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled at dispatch entry, got %v", err)
	}
}
