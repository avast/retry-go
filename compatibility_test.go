package retry_test

import (
	"errors"
	"testing"

	retry "github.com/avast/retry-go/v5"
)

func equalComparable[T comparable](a, b T) bool { return a == b }

func checkRetrierComparable[T any](t *testing.T) {
	t.Helper()
	original := retry.NewWithData[T](retry.Attempts(1))
	reject := original.RetryIfData(func(T) bool { return true })
	disabled := reject.RetryIfData(nil)
	accept := reject.RetryIfData(func(T) bool { return false })
	var zero retry.RetrierWithData[T]
	values := []retry.RetrierWithData[T]{zero, *original, *reject, *disabled, *accept}
	keys := make(map[retry.RetrierWithData[T]]int)
	for i, value := range values {
		copied := value
		if value != copied || !equalComparable(value, copied) {
			t.Fatal("copied retrier must compare equal")
		}
		var a, b any = value, copied
		if a != b {
			t.Fatal("interface comparison must preserve equality")
		}
		keys[value] = i
		if keys[copied] != i {
			t.Fatal("copied retrier must find the same map entry")
		}
	}
	if len(keys) != len(values) {
		t.Fatal("independent configurations must remain distinct")
	}
	// Disabling or replacing a derived predicate must not mutate its source,
	// even when the returned data itself is not comparable.
	for _, tc := range []struct {
		r        *retry.RetrierWithData[T]
		rejected bool
	}{{original, false}, {reject, true}, {disabled, false}, {accept, false}} {
		_, err := tc.r.Do(func() (T, error) { var value T; return value, nil })
		if tc.rejected {
			if !errors.Is(err, retry.ErrResultRejected) {
				t.Fatalf("expected rejection, got %v", err)
			}
		} else if err != nil {
			t.Fatalf("expected acceptance, got %v", err)
		}
	}
}

func TestRetrierWithDataComparability(t *testing.T) {
	t.Run("int", checkRetrierComparable[int])
	t.Run("slice", checkRetrierComparable[[]byte])
	t.Run("map", checkRetrierComparable[map[string]int])
	t.Run("function", checkRetrierComparable[func()])
}
