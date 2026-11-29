package retry

import (
	"errors"
	"testing"
	"time"
)

func TestRetryWithNonPositiveMaxJitter(t *testing.T) {
	for _, tt := range []struct {
		name   string
		jitter time.Duration
	}{
		{name: "negative", jitter: -time.Nanosecond},
		{name: "zero", jitter: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := New(Attempts(2), Delay(0), MaxJitter(tt.jitter)).Do(func() error {
				calls++
				if calls == 1 {
					return errors.New("transient failure")
				}
				return nil
			})
			if err != nil || calls != 2 {
				t.Fatalf("Do returned %v after %d calls, want success after 2 calls", err, calls)
			}
		})
	}
}
