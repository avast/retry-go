package retry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDoWithDataAllFailed(t *testing.T) {
	var retrySum uint
	v, err := NewWithData[int](
		OnRetry(func(n uint, err error) { retrySum += n }),
		Delay(time.Nanosecond),
	).Do(
		func() (int, error) { return 7, errors.New("test") },
	)
	assert.Error(t, err)
	assert.Equal(t, 0, v)

	expectedErrorFormat := `All attempts fail:
#1: test
#2: test
#3: test
#4: test
#5: test
#6: test
#7: test
#8: test
#9: test
#10: test`
	assert.Len(t, err, 10)
	fmt.Println(err.Error())
	assert.Equal(t, expectedErrorFormat, err.Error(), "retry error format")
	assert.Equal(t, uint(45), retrySum, "right count of retry")
}

func TestDoFirstOk(t *testing.T) {
	var retrySum uint
	err := New(
		OnRetry(func(n uint, err error) { retrySum += n }),
	).Do(
		func() error { return nil },
	)
	assert.NoError(t, err)
	assert.Equal(t, uint(0), retrySum, "no retry")
}

func TestDoWithDataFirstOk(t *testing.T) {
	returnVal := 1

	var retrySum uint
	val, err := NewWithData[int](
		OnRetry(func(n uint, err error) { retrySum += n }),
	).Do(
		func() (int, error) { return returnVal, nil },
	)
	assert.NoError(t, err)
	assert.Equal(t, returnVal, val)
	assert.Equal(t, uint(0), retrySum, "no retry")
}

func TestRetryIf(t *testing.T) {
	var retryCount uint
	err := New(
		OnRetry(func(n uint, err error) { retryCount++ }),
		RetryIf(func(err error) bool {
			return err.Error() != "special"
		}),
		Delay(time.Nanosecond),
	).Do(
		func() error {
			if retryCount >= 2 {
				return errors.New("special")
			} else {
				return errors.New("test")
			}
		},
	)
	assert.Error(t, err)

	expectedErrorFormat := `All attempts fail:
#1: test
#2: test
#3: special`
	assert.Len(t, err, 3)
	assert.Equal(t, expectedErrorFormat, err.Error(), "retry error format")
	assert.Equal(t, uint(2), retryCount, "right count of retry")
}

func TestRetryIf_ZeroAttempts(t *testing.T) {
	var retryCount, onRetryCount uint
	err := New(
		OnRetry(func(n uint, err error) { onRetryCount = n }),
		RetryIf(func(err error) bool {
			return err.Error() != "special"
		}),
		Delay(time.Nanosecond),
		Attempts(0),
	).Do(
		func() error {
			if retryCount >= 2 {
				return errors.New("special")
			} else {
				retryCount++
				return errors.New("test")
			}
		},
	)
	assert.Error(t, err)

	assert.Equal(t, "special", err.Error(), "retry error format")
	assert.Equal(t, retryCount, onRetryCount+1, "right count of retry")
}

func TestZeroAttemptsWithError(t *testing.T) {
	const maxErrors = 999
	count := 0

	err := New(
		Attempts(0),
		MaxDelay(time.Nanosecond),
	).Do(
		func() error {
			if count < maxErrors {
				count += 1
				return errors.New("test")
			}

			return nil
		},
	)
	assert.NoError(t, err)

	assert.Equal(t, count, maxErrors)
}

func TestZeroAttemptsWithoutError(t *testing.T) {
	count := 0

	err := New(
		Attempts(0),
	).Do(
		func() error {
			count++

			return nil
		},
	)
	assert.NoError(t, err)

	assert.Equal(t, count, 1)
}

func TestZeroAttemptsWithUnrecoverableError(t *testing.T) {
	err := New(
		Attempts(0),
		MaxDelay(time.Nanosecond),
	).Do(
		func() error {
			return Unrecoverable(assert.AnError)
		},
	)
	assert.Error(t, err)
	assert.Equal(t, Unrecoverable(assert.AnError), err)
}

func TestAttemptsForError(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	attemptsForTestError := uint(3)
	err := New(
		AttemptsForError(attemptsForTestError, testErr),
		Attempts(5),
	).Do(
		func() error {
			count++
			return testErr
		},
	)
	assert.Error(t, err)
	assert.Equal(t, attemptsForTestError, count)
}

func TestAttemptsForError_ZeroAttempts_Failure(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	attemptsForTestError := uint(2)
	err := New(
		Attempts(0),
		Delay(time.Nanosecond),
		AttemptsForError(attemptsForTestError, testErr),
	).Do(
		func() error {
			count++
			return testErr
		},
	)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, testErr))
	assert.Equal(t, attemptsForTestError, count)
}

func TestAttemptsForError_ZeroAttempts_Success(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	err := New(
		Attempts(0),
		Delay(time.Nanosecond),
		AttemptsForError(3, testErr),
	).Do(
		func() error {
			count++
			if count < 3 {
				return testErr
			}
			return nil
		},
	)
	assert.NoError(t, err)
	assert.Equal(t, uint(3), count)
}

func TestAttemptsForError_ZeroAttempts_SingleAttemptIssue137(t *testing.T) {
	count := uint(0)
	err := New(
		Attempts(0),
		Delay(time.Nanosecond),
		AttemptsForError(1, context.Canceled),
	).Do(
		func() error {
			count++
			return context.Canceled
		},
	)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled))
	assert.Equal(t, uint(1), count)
}

func TestAttemptsForError_ZeroAttempts_ZeroCountForError(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	err := New(
		Attempts(0),
		Delay(time.Nanosecond),
		AttemptsForError(0, testErr),
	).Do(
		func() error {
			count++
			return testErr
		},
	)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, testErr))
	assert.Equal(t, uint(1), count)
}

func TestAttemptsForError_NonZeroAttempts_ZeroCountForError(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	err := New(
		Attempts(5),
		Delay(time.Nanosecond),
		AttemptsForError(0, testErr),
	).Do(
		func() error {
			count++
			return testErr
		},
	)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, testErr))
	assert.Equal(t, uint(1), count)
}

func TestAttemptsForError_ZeroAttempts_MultipleErrors(t *testing.T) {
	count := uint(0)
	errA := errors.New("error A")
	errB := errors.New("error B")
	err := New(
		UntilSucceeded(),
		Delay(time.Nanosecond),
		AttemptsForError(3, errA),
		AttemptsForError(1, errB),
	).Do(
		func() error {
			count++
			if count == 1 {
				return errA
			}
			return errB
		},
	)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, errB))
	assert.Equal(t, uint(2), count)
}

func TestAttemptsForError_ZeroAttempts_WithData(t *testing.T) {
	count := uint(0)
	testErr := os.ErrInvalid
	val, err := NewWithData[string](
		Attempts(0),
		Delay(time.Nanosecond),
		AttemptsForError(3, testErr),
	).Do(
		func() (string, error) {
			count++
			if count < 2 {
				return "", testErr
			}
			return "success", nil
		},
	)
	assert.NoError(t, err)
	assert.Equal(t, "success", val)
	assert.Equal(t, uint(2), count)
}

func TestDefaultSleep(t *testing.T) {
	start := time.Now()
	err := New(
		Attempts(3),
	).Do(
		func() error { return errors.New("test") },
	)
	dur := time.Since(start)
	assert.Error(t, err)
	assert.Greater(t, dur, 300*time.Millisecond, "3 times default retry is longer then 300ms")
}

func TestFixedSleep(t *testing.T) {
	start := time.Now()
	err := New(
		Attempts(3),
		DelayType(FixedDelay),
	).Do(
		func() error { return errors.New("test") },
	)
	dur := time.Since(start)
	assert.Error(t, err)
	assert.Less(t, dur, 500*time.Millisecond, "3 times default retry is shorter then 500ms")
}

func TestLastErrorOnly(t *testing.T) {
	var retrySum uint
	err := New(
		OnRetry(func(n uint, err error) { retrySum += 1 }),
		Delay(time.Nanosecond),
		LastErrorOnly(true),
	).Do(
		func() error { return fmt.Errorf("%d", retrySum) },
	)
	assert.Error(t, err)
	assert.Equal(t, "9", err.Error())
}

func TestUnrecoverableError(t *testing.T) {
	attempts := 0
	testErr := errors.New("error")
	expectedErr := Error{testErr}
	err := New(
		Attempts(2),
	).Do(
		func() error {
			attempts++
			return Unrecoverable(testErr)
		},
	)
	assert.Equal(t, expectedErr, err)
	assert.Nil(t, errors.Unwrap(err))
	assert.Equal(t, 1, attempts, "unrecoverable error broke the loop")
}

func TestCombineFixedDelays(t *testing.T) {
	if os.Getenv("OS") == "macos-latest" {
		t.Skip("Skipping testing in MacOS GitHub actions - too slow, duration is wrong")
	}

	start := time.Now()
	err := New(
		Attempts(3),
		DelayType(CombineDelay(FixedDelay, FixedDelay)),
	).Do(
		func() error { return errors.New("test") },
	)
	dur := time.Since(start)
	assert.Error(t, err)
	assert.Greater(t, dur, 400*time.Millisecond, "3 times combined, fixed retry is greater then 400ms")
	assert.Less(t, dur, 500*time.Millisecond, "3 times combined, fixed retry is less then 500ms")
}

func TestRandomDelay(t *testing.T) {
	if os.Getenv("OS") == "macos-latest" {
		t.Skip("Skipping testing in MacOS GitHub actions - too slow, duration is wrong")
	}

	start := time.Now()
	err := New(
		Attempts(3),
		DelayType(RandomDelay),
		MaxJitter(50*time.Millisecond),
	).Do(
		func() error { return errors.New("test") },
	)
	dur := time.Since(start)
	assert.Error(t, err)
	assert.Greater(t, dur, 2*time.Millisecond, "3 times random retry is longer then 2ms")
	assert.Less(t, dur, 150*time.Millisecond, "3 times random retry is shorter then 150ms")
}

func TestMaxDelay(t *testing.T) {
	if os.Getenv("OS") == "macos-latest" {
		t.Skip("Skipping testing in MacOS GitHub actions - too slow, duration is wrong")
	}

	start := time.Now()
	err := New(
		Attempts(5),
		Delay(10*time.Millisecond),
		MaxDelay(50*time.Millisecond),
	).Do(
		func() error { return errors.New("test") },
	)
	dur := time.Since(start)
	assert.Error(t, err)
	assert.Greater(t, dur, 120*time.Millisecond, "5 times with maximum delay retry is less than 120ms")
	assert.Less(t, dur, 275*time.Millisecond, "5 times with maximum delay retry is longer than 275ms")
}

func TestBackOffDelay(t *testing.T) {
	for _, c := range []struct {
		label         string
		delay         time.Duration
		expectedMaxN  uint
		n             uint
		expectedDelay time.Duration
	}{
		{
			label:         "negative-delay",
			delay:         -1,
			expectedMaxN:  62,
			n:             2,
			expectedDelay: 0,
		},
		{
			label:         "zero-delay",
			delay:         0,
			expectedMaxN:  62,
			n:             65,
			expectedDelay: 0,
		},
		{
			label:         "one-second",
			delay:         time.Second,
			expectedMaxN:  33,
			n:             62,
			expectedDelay: time.Second << 33,
		},
		{
			label:         "one-second-n",
			delay:         time.Second,
			expectedMaxN:  33,
			n:             1,
			expectedDelay: time.Second,
		},
		{
			label:         "maximum-duration-first-retry",
			delay:         math.MaxInt64,
			expectedMaxN:  0,
			n:             1,
			expectedDelay: math.MaxInt64,
		},
		{
			label:         "maximum-duration-second-retry",
			delay:         math.MaxInt64,
			expectedMaxN:  0,
			n:             2,
			expectedDelay: math.MaxInt64,
		},
		{
			label:         "maximum-duration-late-retry",
			delay:         math.MaxInt64,
			expectedMaxN:  0,
			n:             65,
			expectedDelay: math.MaxInt64,
		},
		{
			label:         "below-large-power-of-two",
			delay:         1<<62 - 1,
			expectedMaxN:  1,
			n:             2,
			expectedDelay: 1<<63 - 2,
		},
		{
			label:         "below-float-precision-boundary",
			delay:         1<<53 - 1,
			expectedMaxN:  10,
			n:             11,
			expectedDelay: (1<<53 - 1) << 10,
		},
		{
			label:         "large-power-of-two",
			delay:         1 << 62,
			expectedMaxN:  0,
			n:             2,
			expectedDelay: 1 << 62,
		},
	} {
		t.Run(
			c.label,
			func(t *testing.T) {
				retrier := New(Delay(c.delay))
				delay := BackOffDelay(c.n, nil, retrier)
				assert.Equal(t, c.expectedMaxN, retrier.maxBackOffN, "max n mismatch")
				assert.Equal(t, c.expectedDelay, delay, "delay duration mismatch")
			},
		)
	}
}

type backOffRecordingTimer struct {
	delays []time.Duration
}

func (t *backOffRecordingTimer) After(d time.Duration) <-chan time.Time {
	t.delays = append(t.delays, d)
	ready := make(chan time.Time)
	close(ready)
	return ready
}

func TestBackOffDelayRespectsMaxDelay(t *testing.T) {
	timer := &backOffRecordingTimer{}
	err := New(
		Attempts(3),
		Delay(math.MaxInt64),
		MaxDelay(time.Second),
		DelayType(BackOffDelay),
		WithTimer(timer),
	).Do(func() error { return assert.AnError })

	assert.ErrorIs(t, err, assert.AnError)
	assert.Len(t, err, 3)
	assert.Equal(t, []time.Duration{time.Second, time.Second}, timer.delays)
}

func TestCombineDelay(t *testing.T) {
	f := func(d time.Duration) DelayTypeFunc {
		return func(_ uint, _ error, _ DelayContext) time.Duration {
			return d
		}
	}
	const max = time.Duration(1<<63 - 1)
	for _, c := range []struct {
		label    string
		delays   []time.Duration
		expected time.Duration
	}{
		{
			label: "empty",
		},
		{
			label: "single",
			delays: []time.Duration{
				time.Second,
			},
			expected: time.Second,
		},
		{
			label: "negative",
			delays: []time.Duration{
				time.Second,
				-time.Millisecond,
			},
			expected: time.Second - time.Millisecond,
		},
		{
			label: "overflow",
			delays: []time.Duration{
				max,
				time.Second,
				time.Millisecond,
			},
			expected: max,
		},
	} {
		t.Run(
			c.label,
			func(t *testing.T) {
				funcs := make([]DelayTypeFunc, len(c.delays))
				for i, d := range c.delays {
					funcs[i] = f(d)
				}
				actual := CombineDelay(funcs...)(0, nil, nil)
				assert.Equal(t, c.expected, actual, "delay duration mismatch")
			},
		)
	}
}

func TestContext(t *testing.T) {
	const defaultDelay = 100 * time.Millisecond
	t.Run("cancel before", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		retrySum := 0
		start := time.Now()
		err := New(
			OnRetry(func(n uint, err error) { retrySum += 1 }),
			Context(ctx),
		).Do(
			func() error { return errors.New("test") },
		)
		dur := time.Since(start)
		assert.Error(t, err)
		assert.True(t, dur < defaultDelay, "immediately cancellation")
		assert.Equal(t, 0, retrySum, "called at most once")
	})

	t.Run("cancel in retry progress", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		retrySum := 0
		err := New(
			OnRetry(func(n uint, err error) {
				retrySum += 1
				if retrySum > 1 {
					cancel()
				}
			}),
			Context(ctx),
		).Do(
			func() error { return errors.New("test") },
		)
		assert.Error(t, err)

		expectedErrorFormat := `All attempts fail:
#1: test
#2: test
#3: context canceled`
		assert.Len(t, err, 3)
		assert.Equal(t, expectedErrorFormat, err.Error(), "retry error format")
		assert.Equal(t, 2, retrySum, "called at most once")
	})

	t.Run("cancel in retry progress - last error only", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		retrySum := 0
		err := New(
			OnRetry(func(n uint, err error) {
				retrySum += 1
				if retrySum > 1 {
					cancel()
				}
			}),
			Context(ctx),
			LastErrorOnly(true),
		).Do(
			func() error { return errors.New("test") },
		)
		assert.Equal(t, context.Canceled, err)

		assert.Equal(t, 2, retrySum, "called at most once")
	})

	t.Run("cancel in retry progress - infinite attempts", func(t *testing.T) {
		go func() {
			ctx, cancel := context.WithCancel(context.Background())

			retrySum := 0
			err := New(
				OnRetry(func(n uint, err error) {
					fmt.Println(n)
					retrySum += 1
					if retrySum > 1 {
						cancel()
					}
				}),
				Context(ctx),
				Attempts(0),
			).Do(
				func() error { return errors.New("test") },
			)

			assert.Equal(t, context.Canceled, err)

			assert.Equal(t, 2, retrySum, "called at most once")
		}()
	})

	t.Run("cancelled on retry infinte attempts - wraps context error with last retried function error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		retrySum := 0
		err := New(
			OnRetry(func(n uint, err error) {
				retrySum += 1
				if retrySum == 2 {
					cancel()
				}
			}),
			Context(ctx),
			Attempts(0),
			WrapContextErrorWithLastError(true),
		).Do(
			func() error { return fooErr{str: fmt.Sprintf("error %d", retrySum+1)} },
		)
		assert.ErrorIs(t, err, context.Canceled)
		assert.ErrorIs(t, err, fooErr{str: "error 2"})
	})

	t.Run("timed out on retry infinte attempts - wraps context error with last retried function error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*200)
		defer cancel()

		retrySum := 0
		err := New(
			OnRetry(func(n uint, err error) {
				retrySum += 1
			}),
			Context(ctx),
			Attempts(0),
			WrapContextErrorWithLastError(true),
		).Do(
			func() error { return fooErr{str: fmt.Sprintf("error %d", retrySum+1)} },
		)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.ErrorIs(t, err, fooErr{str: "error 2"})
	})
}

type testTimer struct {
	called bool
}

func (t *testTimer) After(d time.Duration) <-chan time.Time {
	t.called = true
	return time.After(d)
}

func TestTimerInterface(t *testing.T) {
	var timer testTimer
	err := New(
		Attempts(1),
		Delay(10*time.Millisecond),
		MaxDelay(50*time.Millisecond),
		WithTimer(&timer),
	).Do(
		func() error { return errors.New("test") },
	)

	assert.Error(t, err)
}

func TestErrorIs(t *testing.T) {
	var e Error
	expectErr := errors.New("error")
	closedErr := os.ErrClosed
	e = append(e, expectErr)
	e = append(e, closedErr)

	assert.True(t, errors.Is(e, expectErr))
	assert.True(t, errors.Is(e, closedErr))
	assert.False(t, errors.Is(e, errors.New("error")))
}

type fooErr struct{ str string }

func (e fooErr) Error() string {
	return e.str
}

type barErr struct{ str string }

func (e barErr) Error() string {
	return e.str
}

func TestErrorAs(t *testing.T) {
	var e Error
	fe := fooErr{str: "foo"}
	e = append(e, fe)

	var tf fooErr
	var tb barErr

	assert.True(t, errors.As(e, &tf))
	assert.False(t, errors.As(e, &tb))
	assert.Equal(t, "foo", tf.str)
}

func TestUnwrap(t *testing.T) {
	testError := errors.New("test error")
	err := New(
		Attempts(1),
	).Do(
		func() error {
			return testError
		},
	)

	assert.Error(t, err)
	assert.Nil(t, errors.Unwrap(err))

	// Check for Go 1.20 Unwrap() []error
	type unwrapper interface {
		Unwrap() []error
	}
	u, ok := err.(unwrapper)
	assert.True(t, ok)
	assert.Equal(t, []error{testError}, u.Unwrap())
}

func TestWrappedErrors(t *testing.T) {
	testError := errors.New("test error")
	err := New(
		Attempts(1),
	).Do(
		func() error {
			return testError
		},
	)

	assert.Error(t, err)

	type wrapper interface {
		WrappedErrors() []error
	}
	w, ok := err.(wrapper)
	assert.True(t, ok)
	assert.Equal(t, []error{testError}, w.WrappedErrors())
}

func TestErrorsUnwrapReturnsNil(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")

	retryErr := Error{err1, err2}

	// IMPORTANT: errors.Unwrap only calls Unwrap() error, NOT Unwrap() []error
	// Since retry.Error implements Unwrap() []error (like errors.Join),
	// errors.Unwrap returns nil. This is the correct Go 1.20 behavior.
	// See: https://pkg.go.dev/errors#Unwrap
	unwrapped := errors.Unwrap(retryErr)
	assert.Nil(t, unwrapped, "errors.Unwrap should return nil for retry.Error")

	// However, errors.Is and errors.As DO work with Unwrap() []error
	// They traverse the error tree using either Unwrap() method
	assert.True(t, errors.Is(retryErr, err1), "errors.Is should work with first error")
	assert.True(t, errors.Is(retryErr, err2), "errors.Is should work with second error")

	// Verify errors.As also works
	customErr := &fooErr{str: "custom"}
	retryErr2 := Error{customErr}

	var target *fooErr
	assert.True(t, errors.As(retryErr2, &target), "errors.As should work")
	assert.Equal(t, "custom", target.str)
}

func BenchmarkDo_ImmediateSuccess(b *testing.B) {
	retrier := New(Attempts(10), Delay(0))
	for i := 0; i < b.N; i++ {
		_ = retrier.Do(
			func() error {
				return nil
			},
		)
	}
}

func BenchmarkDoWithData_ImmediateSuccess(b *testing.B) {
	retrier := NewWithData[int](Attempts(10), Delay(0))
	for i := 0; i < b.N; i++ {
		_, _ = retrier.Do(
			func() (int, error) {
				return 0, nil
			},
		)
	}
}

func BenchmarkDo_OneRetry(b *testing.B) {
	counter := 0
	retryOnceFunc := func() error {
		counter++
		if counter%2 == 1 {
			return errors.New("temporary error")
		}
		return nil
	}
	retrier := New(Attempts(10), Delay(0))

	for i := 0; i < b.N; i++ {
		_ = retrier.Do(retryOnceFunc)
	}
}

func TestIsRecoverable(t *testing.T) {
	err := errors.New("err")
	assert.True(t, IsRecoverable(err))

	err = Unrecoverable(err)
	assert.False(t, IsRecoverable(err))

	err = fmt.Errorf("wrapping: %w", err)
	assert.False(t, IsRecoverable(err))
}

func TestFullJitterBackoffDelay(t *testing.T) {
	// Seed for predictable randomness in tests
	// In real usage, math/rand is auto-seeded in Go 1.20+ or should be seeded once at program start.
	// For library test predictability, local seeding is fine.
	// However, retry-go's RandomDelay uses global math/rand without explicit seeding in tests.
	// Let's follow the existing pattern of not explicitly seeding in each test for now,
	// assuming test runs are isolated enough or that exact delay values aren't asserted,
	// but rather ranges or properties.

	baseDelay := 50 * time.Millisecond
	maxDelay := 500 * time.Millisecond

	config := New(Delay(baseDelay), MaxDelay(maxDelay))

	attempts := []uint{0, 1, 2, 3, 4, 5, 6, 10}

	for _, n := range attempts {
		delay := FullJitterBackoffDelay(n, errors.New("test error"), config)

		expectedMaxCeiling := float64(baseDelay) * math.Pow(2, float64(n))
		if expectedMaxCeiling > float64(maxDelay) {
			expectedMaxCeiling = float64(maxDelay)
		}

		assert.True(t, delay >= 0, "Delay should be non-negative. Got: %v for attempt %d", delay, n)
		assert.True(t, delay <= time.Duration(expectedMaxCeiling),
			"Delay %v should be less than or equal to current backoff ceiling %v for attempt %d", delay, time.Duration(expectedMaxCeiling), n)

		t.Logf("Attempt %d: BaseDelay=%v, MaxDelay=%v, Calculated Ceiling=~%v, Actual Delay=%v",
			n, baseDelay, maxDelay, time.Duration(expectedMaxCeiling), delay)

		// Test with MaxDelay disabled (0)
		configNoMax := New(Delay(baseDelay))
		delayNoMax := FullJitterBackoffDelay(n, errors.New("test error"), configNoMax)
		expectedCeilingNoMax := float64(baseDelay) * math.Pow(2, float64(n))
		if expectedCeilingNoMax > float64(10*time.Minute) { // Avoid overflow for very large N
			expectedCeilingNoMax = float64(10 * time.Minute)
		}
		assert.True(t, delayNoMax >= 0, "Delay (no max) should be non-negative. Got: %v for attempt %d", delayNoMax, n)
		assert.True(t, delayNoMax <= time.Duration(expectedCeilingNoMax),
			"Delay (no max) %v should be less than or equal to current backoff ceiling %v for attempt %d", delayNoMax, time.Duration(expectedCeilingNoMax), n)
	}

	// Test case where baseDelay might be zero
	configZeroBase := New(Delay(0), MaxDelay(maxDelay))
	delayZeroBase := FullJitterBackoffDelay(0, errors.New("test error"), configZeroBase)
	assert.Equal(t, time.Duration(0), delayZeroBase, "Delay with zero base delay should be 0")

	delayZeroBaseAttempt1 := FullJitterBackoffDelay(1, errors.New("test error"), configZeroBase)
	assert.Equal(t, time.Duration(0), delayZeroBaseAttempt1, "Delay with zero base delay (attempt > 0) should be 0")

	// Test with very small base delay
	smallBaseDelay := 1 * time.Nanosecond
	configSmallBase := New(Delay(smallBaseDelay), MaxDelay(100*time.Nanosecond))
	for i := uint(0); i < 5; i++ {
		d := FullJitterBackoffDelay(i, errors.New("test"), configSmallBase)
		ceil := float64(smallBaseDelay) * math.Pow(2, float64(i))
		if ceil > 100 {
			ceil = 100
		}
		assert.True(t, d <= time.Duration(ceil))
	}
}

func TestFullJitterBackoffDelayDoesNotPanicWhenCeilingExceedsInt64(t *testing.T) {
	tests := []struct {
		name   string
		config *Retrier
	}{
		{"no max delay", New(Delay(time.Second))},
		{"max delay at int64 limit", New(Delay(time.Second), MaxDelay(time.Duration(math.MaxInt64)))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, n := range []uint{0, 33, 34, 63, 64, 1023, 1024, 2000} {
				assert.NotPanics(t, func() {
					assert.GreaterOrEqual(t, FullJitterBackoffDelay(n, errors.New("test"), tt.config), time.Duration(0), "attempt %d", n)
				}, "attempt %d", n)
			}
		})
	}
}

func TestFullJitterZeroDelayAfterManyAttempts(t *testing.T) {
	for _, attempts := range []uint{0, 1100} {
		for _, maxDelay := range []time.Duration{0, time.Second} {
			t.Run(fmt.Sprintf("attempts=%d/maxDelay=%s", attempts, maxDelay), func(t *testing.T) {
				calls := 0
				err := New(
					Attempts(attempts),
					Delay(0),
					MaxDelay(maxDelay),
					DelayType(FullJitterBackoffDelay),
				).Do(func() error {
					calls++
					if calls <= 1024 {
						return errors.New("not ready")
					}
					return nil
				})
				assert.NoError(t, err)
				assert.Equal(t, 1025, calls)
			})
		}
	}
}

func TestLastErrorOnlyReturnsFinalErrorAfterManyAttempts(t *testing.T) {
	const totalAttempts = 500
	var count int
	err := New(
		Attempts(totalAttempts),
		Delay(0),
		MaxJitter(0),
		LastErrorOnly(true),
	).Do(func() error {
		count++
		return fooErr{str: fmt.Sprintf("error %d", count)}
	})

	assert.Error(t, err)
	assert.Equal(t, totalAttempts, count)
	assert.Equal(t, fooErr{str: fmt.Sprintf("error %d", totalAttempts)}, err)
}

func TestLastErrorOnlyUnboundedAttemptsUntilContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const cancelAtAttempt = 1000
	var count int
	err := New(
		Attempts(math.MaxUint),
		Context(ctx),
		LastErrorOnly(true),
		DelayType(func(n uint, err error, config DelayContext) time.Duration {
			if ctx.Err() != nil {
				// a long delay keeps the timer branch unready, so ctx.Done() wins the select
				return time.Hour
			}
			return 0
		}),
		OnRetry(func(n uint, err error) {
			if count >= cancelAtAttempt {
				cancel()
			}
		}),
	).Do(func() error {
		count++
		return fooErr{str: fmt.Sprintf("error %d", count)}
	})

	assert.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, cancelAtAttempt, count)
}

func TestRetryIfDataResults(t *testing.T) {
	for _, tc := range []struct {
		name      string
		values    []int
		predicate func(int) bool
		want      int
		calls     int
		rejected  bool
	}{
		{"first accepted", []int{3}, func(v int) bool { return v < 3 }, 3, 1, false},
		{"eventually accepted", []int{1, 2, 3}, func(v int) bool { return v < 3 }, 3, 3, false},
		{"exhausted", []int{1, 1, 1}, func(v int) bool { return v < 3 }, 0, 3, true},
		{"nil disables", []int{2}, nil, 2, 1, false},
		{"zero accepted", []int{0}, func(v int) bool { return v != 0 }, 0, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, checks := 0, 0
			var predicate func(int) bool
			if tc.predicate != nil {
				predicate = func(v int) bool { checks++; return tc.predicate(v) }
			}
			value, err := NewWithData[int](Attempts(3), Delay(0)).RetryIfData(predicate).Do(func() (int, error) { v := tc.values[calls]; calls++; return v, nil })
			assert.Equal(t, tc.want, value)
			assert.Equal(t, tc.calls, calls)
			assert.Equal(t, tc.rejected, errors.Is(err, ErrResultRejected))
			if tc.predicate != nil {
				assert.Equal(t, calls, checks)
			} else {
				assert.Zero(t, checks)
			}
			if tc.rejected {
				var history Error
				assert.ErrorAs(t, err, &history)
				assert.Len(t, history, 3)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRetryIfDataPointer(t *testing.T) {
	want := 7
	r := NewWithData[*int](Delay(0)).RetryIfData(func(v *int) bool { return v == nil })
	calls := 0
	got, err := r.Do(func() (*int, error) {
		calls++
		if calls == 1 {
			return nil, nil
		}
		return &want, nil
	})
	assert.NoError(t, err)
	assert.Same(t, &want, got)
	assert.Equal(t, 2, calls)
	got, err = r.RetryIfData(nil).Do(func() (*int, error) { return nil, nil })
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func TestRetryIfDataErrorPolicy(t *testing.T) {
	transient := fmt.Errorf("transient: %w", os.ErrInvalid)
	for _, attempts := range []uint{0, 5} {
		for _, lastOnly := range []bool{false, true} {
			for _, retryRejected := range []bool{false, true} {
				t.Run(fmt.Sprintf("attempts=%d/last=%v/retry=%v", attempts, lastOnly, retryRejected), func(t *testing.T) {
					calls, checks := 0, 0
					value, err := NewWithData[int](Attempts(attempts), AttemptsForError(2, ErrResultRejected), LastErrorOnly(lastOnly), Delay(0), RetryIf(func(err error) bool { return !errors.Is(err, ErrResultRejected) || retryRejected })).RetryIfData(func(int) bool { checks++; return true }).Do(func() (int, error) {
						calls++
						if calls == 1 {
							return 9, transient
						}
						return 9, nil
					})
					assert.Zero(t, value)
					assert.ErrorIs(t, err, ErrResultRejected)
					if retryRejected {
						assert.Equal(t, 3, calls)
						assert.Equal(t, 2, checks)
					} else {
						assert.Equal(t, 2, calls)
						assert.Equal(t, 1, checks)
					}
					if attempts != 0 && !lastOnly {
						assert.ErrorIs(t, err, os.ErrInvalid)
						var history Error
						assert.ErrorAs(t, err, &history)
						assert.Len(t, history, calls)
					}
					if lastOnly || attempts == 0 {
						assert.Same(t, ErrResultRejected, err)
					}
				})
			}
		}
	}
	checks := 0
	_, err := NewWithData[int](Delay(0)).RetryIfData(func(int) bool { checks++; return true }).Do(func() (int, error) { return 8, Unrecoverable(transient) })
	assert.ErrorIs(t, err, os.ErrInvalid)
	assert.Zero(t, checks)
}

type resultTimer struct {
	after func(time.Duration) <-chan time.Time
}

func (r resultTimer) After(d time.Duration) <-chan time.Time { return r.after(d) }

type resultThrottle struct {
	allow   func(uint, error) bool
	success func(uint)
}

func (r resultThrottle) AllowRetry(n uint, err error) bool { return r.allow(n, err) }
func (r resultThrottle) OnSuccess(n uint)                  { r.success(n) }

func TestRetryIfDataOrder(t *testing.T) {
	for _, attempts := range []uint{0, 3} {
		for _, accept := range []bool{false, true} {
			t.Run(fmt.Sprintf("attempts=%d/accept=%v", attempts, accept), func(t *testing.T) {
				var events []string
				calls := 0
				ready := make(chan time.Time, 1)
				timer := resultTimer{after: func(d time.Duration) <-chan time.Time {
					events = append(events, fmt.Sprintf("timer:%d", d))
					ready <- time.Time{}
					return ready
				}}
				opts := []Option{Attempts(attempts), AttemptsForError(3, ErrResultRejected), WithTimer(timer), DelayType(func(n uint, err error, _ DelayContext) time.Duration {
					assert.ErrorIs(t, err, ErrResultRejected)
					events = append(events, fmt.Sprintf("delay:%d", n))
					return time.Duration(n)
				}), OnRetry(func(n uint, err error) {
					assert.ErrorIs(t, err, ErrResultRejected)
					events = append(events, fmt.Sprintf("retry:%d", n))
				}), WithThrottle(resultThrottle{allow: func(n uint, err error) bool {
					assert.ErrorIs(t, err, ErrResultRejected)
					events = append(events, fmt.Sprintf("allow:%d", n))
					return true
				}, success: func(n uint) { events = append(events, fmt.Sprintf("success:%d", n)) }})}
				value, err := NewWithData[int](opts...).RetryIfData(func(v int) bool { events = append(events, fmt.Sprintf("check:%d", v)); return !accept || v < 3 }).Do(func() (int, error) {
					calls++
					events = append(events, fmt.Sprintf("call:%d", calls))
					return calls, nil
				})
				want := []string{"call:1", "check:1", "allow:0", "retry:0", "delay:1", "timer:1", "call:2", "check:2", "allow:1", "retry:1", "delay:2", "timer:2", "call:3", "check:3"}
				if accept {
					want = append(want, "success:2")
					assert.Equal(t, 3, value)
					assert.NoError(t, err)
				} else {
					want = append(want, "retry:2")
					assert.Zero(t, value)
					assert.ErrorIs(t, err, ErrResultRejected)
				}
				assert.Equal(t, want, events)
			})
		}
	}
}

func TestRetryIfDataCancellation(t *testing.T) {
	for _, attempts := range []uint{0, 5} {
		for _, wrap := range []bool{false, true} {
			t.Run(fmt.Sprintf("attempts=%d/wrap=%v", attempts, wrap), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := 0
				timer := resultTimer{after: func(time.Duration) <-chan time.Time { cancel(); return make(chan time.Time) }}
				value, err := NewWithData[int](Attempts(attempts), Context(ctx), WrapContextErrorWithLastError(wrap), WithTimer(timer)).RetryIfData(func(int) bool { return true }).Do(func() (int, error) { calls++; return 99, nil })
				assert.Zero(t, value)
				assert.Equal(t, 1, calls)
				assert.ErrorIs(t, err, context.Canceled)
				assert.Equal(t, attempts != 0 || wrap, errors.Is(err, ErrResultRejected))
			})
		}
	}
	for _, attempts := range []uint{0, 5} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		calls := 0
		value, err := NewWithData[int](Attempts(attempts), Context(ctx), Delay(time.Hour), DelayType(FixedDelay)).RetryIfData(func(int) bool { return true }).Do(func() (int, error) { calls++; return 9, nil })
		cancel()
		assert.Zero(t, value)
		assert.Equal(t, 1, calls)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	}
}

func TestRetryIfDataThrottle(t *testing.T) {
	for _, attempts := range []uint{0, 3} {
		bucket := NewFixedTokenBucketThrottle(FixedTokenBucketThrottleConfig{MaxCapacity: 2, ThrottleCost: 1, SuccessReleaseCost: 1})
		calls := 0
		r := NewWithData[int](Attempts(attempts), Delay(0), WithThrottle(bucket)).RetryIfData(func(v int) bool { return v < 3 })
		value, err := r.Do(func() (int, error) { calls++; return calls, nil })
		assert.Equal(t, 3, value)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), bucket.pool.available)
		calls = 0
		value, err = r.Do(func() (int, error) { calls++; return 1, nil })
		assert.Zero(t, value)
		assert.Equal(t, 2, calls)
		assert.ErrorIs(t, err, ErrThrottled)
		assert.ErrorIs(t, err, ErrResultRejected)
		assert.Equal(t, int64(0), bucket.pool.available)
	}
}

func TestRetryIfDataCopies(t *testing.T) {
	original := NewWithData[int](Attempts(2), Delay(0), AttemptsForError(2, ErrResultRejected))
	reject := original.RetryIfData(func(int) bool { return true })
	accept := reject.RetryIfData(func(int) bool { return false })
	disabled := reject.RetryIfData(nil)
	for i := 0; i < 2; i++ {
		for _, r := range []*RetrierWithData[int]{original, accept, disabled} {
			value, err := r.Do(func() (int, error) { return 7, nil })
			assert.Equal(t, 7, value)
			assert.NoError(t, err)
		}
		value, err := reject.Do(func() (int, error) { return 7, nil })
		assert.Zero(t, value)
		assert.ErrorIs(t, err, ErrResultRejected)
	}
	for i := 0; i < 16; i++ {
		t.Run(fmt.Sprintf("parallel%d", i), func(t *testing.T) {
			t.Parallel()
			for _, r := range []*RetrierWithData[int]{original, accept, disabled, reject} {
				value, err := r.Do(func() (int, error) { return 7, nil })
				if r == reject {
					assert.Zero(t, value)
					assert.ErrorIs(t, err, ErrResultRejected)
				} else {
					assert.Equal(t, 7, value)
					assert.NoError(t, err)
				}
			}
		})
	}
}

func TestRetryIfDataErrorChain(t *testing.T) {
	pathErr := &os.PathError{Op: "read", Path: "entity", Err: os.ErrNotExist}
	calls := 0
	value, err := NewWithData[int](Attempts(2), Delay(0)).RetryIfData(func(int) bool { return true }).Do(func() (int, error) {
		calls++
		if calls == 1 {
			return 7, pathErr
		}
		return 9, nil
	})
	assert.Zero(t, value)
	assert.ErrorIs(t, err, ErrResultRejected)
	assert.ErrorIs(t, err, os.ErrNotExist)
	var got *os.PathError
	assert.ErrorAs(t, err, &got)
	assert.Same(t, pathErr, got)
}

func TestRetryIfDataNilSlice(t *testing.T) {
	calls := 0
	value, err := NewWithData[[]byte](Attempts(2), Delay(0)).RetryIfData(func(v []byte) bool { return v == nil }).Do(func() ([]byte, error) {
		calls++
		if calls == 1 {
			return nil, nil
		}
		return []byte{}, nil
	})
	assert.NoError(t, err)
	assert.NotNil(t, value)
	assert.Empty(t, value)
	assert.Equal(t, 2, calls)
}

func ExampleRetrierWithData_RetryIfData() {
	type Entity struct{ State string }
	states := []string{"pending", "ready"}
	calls := 0
	entity, err := NewWithData[Entity](Attempts(5), Delay(100*time.Millisecond)).RetryIfData(func(entity Entity) bool { return entity.State != "ready" }).Do(func() (Entity, error) { state := states[calls]; calls++; return Entity{State: state}, nil })
	fmt.Println(entity.State, err)
	// Output: ready <nil>
}

func TestRetryIfDataSharedThrottle(t *testing.T) {
	bucket := NewFixedTokenBucketThrottle(FixedTokenBucketThrottleConfig{MaxCapacity: 2, ThrottleCost: 1, FirstSuccessReleaseCost: 1})
	original := NewWithData[int](Attempts(2), Delay(0), WithThrottle(bucket))
	derived := original.RetryIfData(func(int) bool { return true })
	for i := 0; i < 2; i++ {
		_, err := derived.Do(func() (int, error) { return 1, nil })
		assert.ErrorIs(t, err, ErrResultRejected)
		assert.NotErrorIs(t, err, ErrThrottled)
	}
	_, err := derived.Do(func() (int, error) { return 1, nil })
	assert.ErrorIs(t, err, ErrThrottled)
	_, err = original.Do(func() (int, error) { return 1, nil })
	assert.NoError(t, err)
	_, err = derived.Do(func() (int, error) { return 1, nil })
	assert.ErrorIs(t, err, ErrResultRejected)
	assert.NotErrorIs(t, err, ErrThrottled)
}

func TestRetryIfDataBudgets(t *testing.T) {
	for _, attempts := range []uint{0, 5} {
		for _, budget := range []uint{0, 1, 2} {
			t.Run(fmt.Sprintf("attempts=%d/budget=%d", attempts, budget), func(t *testing.T) {
				calls := 0
				value, err := NewWithData[int](Attempts(attempts), Delay(0), AttemptsForError(budget, ErrResultRejected)).RetryIfData(func(int) bool { return true }).Do(func() (int, error) { calls++; return 5, nil })
				want := int(budget)
				if want == 0 {
					want = 1
				}
				assert.Zero(t, value)
				assert.ErrorIs(t, err, ErrResultRejected)
				assert.Equal(t, want, calls)
			})
		}
	}
}
