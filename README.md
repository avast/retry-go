# retry

[![Release](https://img.shields.io/github/release/avast/retry-go.svg?style=flat-square)](https://github.com/avast/retry-go/releases/latest)
[![Software License](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat-square)](LICENSE.md)
![GitHub Actions](https://github.com/avast/retry-go/actions/workflows/workflow.yaml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/avast/retry-go?style=flat-square)](https://goreportcard.com/report/github.com/avast/retry-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/avast/retry-go/v5.svg)](https://pkg.go.dev/github.com/avast/retry-go/v5)
[![codecov.io](https://codecov.io/github/avast/retry-go/coverage.svg?branch=main)](https://codecov.io/github/avast/retry-go?branch=main)

Simple library for retry mechanism

Slightly inspired by [Try::Tiny::Retry](https://metacpan.org/pod/Try::Tiny::Retry)

## SYNOPSIS

HTTP GET with retry:

```go
url := "http://example.com"
var body []byte

err := retry.New(
	retry.Attempts(5),
	retry.Delay(100*time.Millisecond),
).Do(
	func() error {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		body, err = ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return nil
	},
)

if err != nil {
	// handle error
}

fmt.Println(string(body))
```
HTTP GET with retry with data:

```go
url := "http://example.com"

body, err := retry.NewWithData[[]byte]().Do(
	func() ([]byte, error) {
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		return body, nil
	},
)

if err != nil {
	// handle error
}

fmt.Println(string(body))
```
Wait for an entity state with a typed result predicate:

```go
type Entity struct { State string }
states := []string{"pending", "ready"}
var calls int
entity, err := retry.NewWithData[Entity](
	retry.Attempts(5),
	retry.Delay(100*time.Millisecond),
).RetryIfData(func(entity Entity) bool {
	return entity.State != "ready" // true requests another attempt
}).Do(func() (Entity, error) {
	state := states[calls]
	calls++
	return Entity{State: state}, nil
})
fmt.Println(entity.State, err) // ready <nil>
```
RetryIfData only checks nil-error results. Rejected results produce ErrResultRejected, which can be matched with errors.Is and follows the normal error retry policy, budgets, delays, context and throttle. Exhaustion or cancellation returns a zero result and a non-nil error. The method returns a new retrier; without a predicate (or with nil), existing behavior is unchanged.

Reusable retrier for high-frequency retry operations:

```go
// Create retrier once, reuse many times
retrier := retry.New(
	retry.Attempts(5),
	retry.Delay(100*time.Millisecond),
)

// Minimal allocations in happy path
for {
	err := retrier.Do(
		func() error {
			return doWork()
		},
	)
	if err != nil {
		// handle error
	}
}
```
[More examples](https://github.com/avast/retry-go/tree/main/examples)

## SEE ALSO

  - [codeGROOVE-dev/retry](https://github.com/codeGROOVE-dev/retry) - Modern fork of avast/retry-go/v4 focused on correctness, reliability and efficiency. 100% API-compatible drop-in replacement. Looks really good.

  - [giantswarm/retry-go](https://github.com/giantswarm/retry-go) - slightly complicated interface.

  - [sethgrid/pester](https://github.com/sethgrid/pester) - only http retry for http calls with retries and backoff

  - [cenkalti/backoff](https://github.com/cenkalti/backoff) - Go port of the exponential backoff algorithm from Google's HTTP Client Library for Java. Really complicated interface.

  - [rafaeljesus/retry-go](https://github.com/rafaeljesus/retry-go) - looks good, slightly similar as this package, don't have 'simple' `Retry` method

  - [matryer/try](https://github.com/matryer/try) - very popular package, nonintuitive interface (for me)

## BREAKING CHANGES

5\.0.0

  - Complete API redesign: method-based retry operations
  - Renamed `Config` type to `Retrier`
  - Renamed `NewConfig()` to `New()`
  - Changed from package-level functions to methods: `retry.Do(func, config)` → `retry.New(opts...).Do(func)`
  - Replaced package-level `DoWithData` with typed retrier: `retry.DoWithData(func, opts...)` → `retry.NewWithData\[T](opts...).Do(func)`
  - `DelayTypeFunc` signature changed: `func(n uint, err error, config \*Config)` → `func(n uint, err error, r \*Retrier)`
  - Migration for `Do`: `retry.Do(func, opts...)` → `retry.New(opts...).Do(func)` (simple find & replace)
  - Migration for `DoWithData`: `retry.DoWithData(func, opts...)` → `retry.NewWithData\[T](opts...).Do(func)` where `T` is your return type
  - This change improves performance, simplifies the API, and provides a cleaner interface
  - `Unwrap()` now returns `\[]error` instead of `error` to support Go 1.20 multiple error wrapping.
  - `errors.Unwrap(err)` will now return `nil` (same as `errors.Join`). Use `errors.Is` or `errors.As` to inspect wrapped errors.

4\.0.0

  - infinity retry is possible by set `Attempts(0)` by PR [#49](https://github.com/avast/retry-go/pull/49)

3\.0.0

  - `DelayTypeFunc` accepts a new parameter `err` - this breaking change affects only your custom Delay Functions. This change allow [make delay functions based on error](https://github.com/avast/retry-go/blob/main/examples/delay_based_on_error_test.go).

1\.0.2 -> 2.0.0

  - argument of `retry.Delay` is final delay (no multiplication by `retry.Units` anymore)
  - function `retry.Units` are removed
  - [more about this breaking change](https://github.com/avast/retry-go/issues/7)

0\.3.0 -> 1.0.0

  - `retry.Retry` function are changed to `retry.Do` function
  - `retry.RetryCustom` (OnRetry) and `retry.RetryCustomWithOpts` functions are now implement via functions produces Options (aka `retry.OnRetry`)

## Usage

### func BackOffDelay

```go
func BackOffDelay(n uint, _ error, config DelayContext) time.Duration
```

BackOffDelay is a DelayType which increases delay between consecutive retries

### func FixedDelay

```go
func FixedDelay(_ uint, _ error, config DelayContext) time.Duration
```

FixedDelay is a DelayType which keeps delay the same through all iterations

### func FullJitterBackoffDelay

```go
func FullJitterBackoffDelay(n uint, err error, config DelayContext) time.Duration
```

FullJitterBackoffDelay is a DelayTypeFunc that calculates delay using exponential backoff with full jitter. The delay is a random value between 0 and the current backoff ceiling. Formula: sleep = random\_between(0, min(cap, base \* 2^attempt)) It uses config.Delay as the base delay and config.MaxDelay as the cap.

### func IsRecoverable

```go
func IsRecoverable(err error) bool
```

IsRecoverable checks if error is an instance of `unrecoverableError`

### func RandomDelay

```go
func RandomDelay(_ uint, _ error, config DelayContext) time.Duration
```

RandomDelay is a DelayType which picks a random delay up to maxJitter

### func Unrecoverable

```go
func Unrecoverable(err error) error
```

Unrecoverable wraps an error in `unrecoverableError` struct

### type DelayContext

```go
type DelayContext interface {
    Delay() time.Duration
    MaxJitter() time.Duration
    MaxBackOffN() uint
    MaxDelay() time.Duration
}
```

DelayContext provides configuration values needed for delay calculation.

### type DelayTypeFunc

```go
type DelayTypeFunc func(n uint, err error, config DelayContext) time.Duration
```

DelayTypeFunc is called to return the next delay to wait after the retriable function fails on `err` after `n` attempts.

### func CombineDelay

```go
func CombineDelay(delays ...DelayTypeFunc) DelayTypeFunc
```

CombineDelay is a DelayType the combines all of the specified delays into a new DelayTypeFunc

### type Error

```go
type Error []error
```

Error type represents list of errors in retry

### func (Error) As

```go
func (e Error) As(target interface{}) bool
```

### func (Error) Error

```go
func (e Error) Error() string
```

Error method return string representation of Error It is an implementation of error interface

### func (Error) Is

```go
func (e Error) Is(target error) bool
```

### func (Error) LastError

```go
func (e Error) LastError() error
```

LastError returns the last error in the error list.

This is a convenience method for users migrating from retry-go v4.x where errors.Unwrap(err) returned the last error. In v5.0.0, errors.Unwrap(err) returns nil due to the switch to Unwrap() \[]error for Go 1.20 compatibility.

Migration example:

```go
// v4.x code:
lastErr := errors.Unwrap(retryErr)

// v5.0.0 code (option 1 - recommended):
if errors.Is(retryErr, specificError) { ... }

// v5.0.0 code (option 2 - if you need the last error):
lastErr := retryErr.(retry.Error).LastError()
```
Note: Using errors.Is or errors.As is preferred as they check ALL wrapped errors, not just the last one.

### func (Error) Unwrap

```go
func (e Error) Unwrap() []error
```

Unwrap returns the list of errors that this Error is wrapping.

This method implements the Unwrap() \[]error interface introduced in Go 1.20 for multi-error unwrapping. This allows errors.Is and errors.As to traverse all wrapped errors, not just the last one.

IMPORTANT: errors.Unwrap(err) will return nil because the standard library's errors.Unwrap function only calls Unwrap() error, not Unwrap() \[]error. This is the same behavior as errors.Join in Go 1.20.

Example - Use errors.Is to check for specific errors:

```go
err := retry.New(retry.Attempts(3)).Do(func() error {
	return os.ErrNotExist
})
if errors.Is(err, os.ErrNotExist) {
	// Handle not exist error
}
```
Example - Use errors.As to extract error details:

```go
var pathErr *fs.PathError
if errors.As(err, &pathErr) {
	fmt.Println("Failed at path:", pathErr.Path)
}
```
Example - Get the last error directly (for migration):

```go
if retryErr, ok := err.(retry.Error); ok {
	lastErr := retryErr.LastError()
}
```
See also: LastError() for direct access to the last error.

### func (Error) WrappedErrors

```go
func (e Error) WrappedErrors() []error
```

WrappedErrors returns the list of errors that this Error is wrapping. It is an implementation of the `errwrap.Wrapper` interface in package \[errwrap]([https://github.com/hashicorp/errwrap](https://github.com/hashicorp/errwrap)) so that `retry.Error` can be used with that library.

### type FixedTokenBucketThrottleConfig

```go
type FixedTokenBucketThrottleConfig struct {
    // MaxCapacity is the bucket size: 0 means the default (100),
    // a negative value means unlimited (never throttles).
    MaxCapacity    int64
    // ThrottleCost is taken from the bucket for each retry (default 5).
    ThrottleCost    int64
    // SuccessReleaseCost is returned to the bucket on a success after retries
    // (default ThrottleCost).
    SuccessReleaseCost    int64
    // FirstSuccessReleaseCost is returned to the bucket on a first-attempt
    // success (default 1).
    FirstSuccessReleaseCost    int64
}
```

FixedTokenBucketThrottleConfig configures a FixedTokenBucketThrottleManager. Zero and negative costs are replaced by defaults.

### type FixedTokenBucketThrottleManager

```go
type FixedTokenBucketThrottleManager struct {
    // contains filtered or unexported fields
}
```

FixedTokenBucketThrottleManager is a ThrottleManager backed by a fixed-size token bucket: retries take tokens, successes return them (capped at MaxCapacity). Retries are denied while the bucket lacks ThrottleCost tokens.

### func NewFixedTokenBucketThrottle

```go
func NewFixedTokenBucketThrottle(config FixedTokenBucketThrottleConfig) *FixedTokenBucketThrottleManager
```

NewFixedTokenBucketThrottle creates a FixedTokenBucketThrottleManager with a full bucket.

### func (*FixedTokenBucketThrottleManager) AllowRetry

```go
func (m *FixedTokenBucketThrottleManager) AllowRetry(_ uint, _ error) bool
```

AllowRetry takes ThrottleCost tokens, or returns false if not enough are left.

### func (*FixedTokenBucketThrottleManager) OnSuccess

```go
func (m *FixedTokenBucketThrottleManager) OnSuccess(attempt uint)
```

OnSuccess returns FirstSuccessReleaseCost tokens when attempt is 0, SuccessReleaseCost otherwise.

### type OnRetryFunc

```go
type OnRetryFunc func(attempt uint, err error)
```

Function signature of OnRetry function

### type Option

```go
type Option func(*retrierCore)
```

Option represents an option for retry.

### func Attempts

```go
func Attempts(attempts uint) Option
```

Attempts set count of retry. Setting to 0 will retry until the retried function succeeds. default is 10

### func AttemptsForError

```go
func AttemptsForError(attempts uint, err error) Option
```

AttemptsForError sets count of retry in case execution results in given `err` Retries for the given `err` are also counted against total retries. The retry will stop if any of given retries is exhausted.

added in 4.3.0

### func Context

```go
func Context(ctx context.Context) Option
```

Context allow to set context of retry default are Background context

example of immediately cancellation (maybe it isn't the best example, but it describes behavior enough; I hope)

```go
ctx, cancel := context.WithCancel(context.Background())
cancel()

retry.New(
	retry.Context(ctx),
).Do(
	func() error {
		...
	},
)
```

### func Delay

```go
func Delay(delay time.Duration) Option
```

Delay set delay between retry default is 100ms

### func DelayType

```go
func DelayType(delayType DelayTypeFunc) Option
```

DelayType set type of the delay between retries default is a combination of BackOffDelay and RandomDelay for exponential backoff with jitter

### func LastErrorOnly

```go
func LastErrorOnly(lastErrorOnly bool) Option
```

return the direct last error that came from the retried function default is false (return wrapped errors with everything)

### func MaxDelay

```go
func MaxDelay(maxDelay time.Duration) Option
```

MaxDelay set maximum delay between retry does not apply by default

### func MaxJitter

```go
func MaxJitter(maxJitter time.Duration) Option
```

MaxJitter sets the maximum random Jitter between retries for RandomDelay

### func OnRetry

```go
func OnRetry(onRetry OnRetryFunc) Option
```

OnRetry function callback are called each retry

log each retry example:

```go
retry.New(
	retry.OnRetry(func(n uint, err error) {
		log.Printf("#%d: %s\n", n, err)
	}),
).Do(
	func() error {
		return errors.New("some error")
	},
)
```

### func RetryIf

```go
func RetryIf(retryIf RetryIfFunc) Option
```

RetryIf controls whether a retry should be attempted after an error (assuming there are any retry attempts remaining)

skip retry if special error example:

```go
retry.New(
	retry.RetryIf(func(err error) bool {
		if err.Error() == "special error" {
			return false
		}
		return true
	}),
).Do(
	func() error {
		return errors.New("special error")
	},
)
```
By default RetryIf stops execution if the error is wrapped using `retry.Unrecoverable`, so above example may also be shortened to:

```go
retry.New().Do(
	func() error {
		return retry.Unrecoverable(errors.New("special error"))
	},
)
```

### func UntilSucceeded

```go
func UntilSucceeded() Option
```

UntilSucceeded will retry until the retried function succeeds. Equivalent to setting Attempts(0).

### func WithFixedTokenBucketThrottle

```go
func WithFixedTokenBucketThrottle(config FixedTokenBucketThrottleConfig) Option
```

WithFixedTokenBucketThrottle is a shortcut for WithThrottle(NewFixedTokenBucketThrottle(config)). Every New call builds a fresh bucket shared by that Retrier's Do calls, so reusing this Option for several Retriers does not share a bucket. To share one, create it with NewFixedTokenBucketThrottle and pass it to WithThrottle.

### func WithThrottle

```go
func WithThrottle(manager ThrottleManager) Option
```

WithThrottle limits retries with the given ThrottleManager. Before each retry that would actually happen, manager.AllowRetry is called; if it returns false, retrying stops immediately with an error matching ErrThrottled. manager.OnSuccess is called when the retryable function succeeds. Option order does not matter; passing nil disables throttling.

### func WithTimer

```go
func WithTimer(t Timer) Option
```

WithTimer provides a way to swap out timer module implementations. This primarily is useful for mocking/testing, where you may not want to explicitly wait for a set duration for retries.

example of augmenting time.After with a print statement

```go
type struct MyTimer {}

func (t *MyTimer) After(d time.Duration) <- chan time.Time {
    fmt.Print("Timer called!")
    return time.After(d)
}

retry.New(
    retry.WithTimer(&MyTimer{}),
).Do(
    func() error { ... },
)
```

### func WrapContextErrorWithLastError

```go
func WrapContextErrorWithLastError(wrapContextErrorWithLastError bool) Option
```

WrapContextErrorWithLastError allows the context error to be returned wrapped with the last error that the retried function returned. This is only applicable when Attempts is set to 0 to retry indefinitly and when using a context to cancel / timeout

default is false

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

retry.New(
	retry.Context(ctx),
	retry.Attempts(0),
	retry.WrapContextErrorWithLastError(true),
).Do(
	func() error {
		...
	},
)
```

### type Retrier

```go
type Retrier struct {
    // contains filtered or unexported fields
}
```

Retrier is for retry operations that return only an error.

### func New

```go
func New(opts ...Option) *Retrier
```

New creates a new Retrier with the given options. The returned Retrier can be safely reused across multiple retry operations.

### func (Retrier) Delay

```go
func (r Retrier) Delay() time.Duration
```

Delay implements DelayContext

### func (*Retrier) Do

```go
func (r *Retrier) Do(retryableFunc RetryableFunc) error
```

Do executes the retryable function using this Retrier's configuration.

### func (Retrier) MaxBackOffN

```go
func (r Retrier) MaxBackOffN() uint
```

MaxBackOffN implements DelayContext

### func (Retrier) MaxDelay

```go
func (r Retrier) MaxDelay() time.Duration
```

MaxDelay implements DelayContext

### func (Retrier) MaxJitter

```go
func (r Retrier) MaxJitter() time.Duration
```

MaxJitter implements DelayContext

### type RetrierWithData

```go
type RetrierWithData[T any] struct {
    // contains filtered or unexported fields
}
```

RetrierWithData is for retry operations that return data and an error.

### func NewWithData

```go
func NewWithData[T any](opts ...Option) *RetrierWithData[T]
```

NewWithData creates a new RetrierWithData\[T] with the given options. The returned retrier can be safely reused across multiple retry operations.

### func (RetrierWithData) Delay

```go
func (r RetrierWithData) Delay() time.Duration
```

Delay implements DelayContext

### func (*RetrierWithData[T]) Do

```go
func (r *RetrierWithData[T]) Do(retryableFunc RetryableFuncWithData[T]) (T, error)
```

Do executes the retryable function using this RetrierWithData's configuration.

### func (RetrierWithData) MaxBackOffN

```go
func (r RetrierWithData) MaxBackOffN() uint
```

MaxBackOffN implements DelayContext

### func (RetrierWithData) MaxDelay

```go
func (r RetrierWithData) MaxDelay() time.Duration
```

MaxDelay implements DelayContext

### func (RetrierWithData) MaxJitter

```go
func (r RetrierWithData) MaxJitter() time.Duration
```

MaxJitter implements DelayContext

### func (*RetrierWithData[T]) RetryIfData

```go
func (r *RetrierWithData[T]) RetryIfData(predicate func(T) bool) *RetrierWithData[T]
```

RetryIfData returns a new retrier that retries successful results when predicate returns true. False accepts the result; nil disables result checking. The original retrier is unchanged. The predicate is called once per nil-error result, never for an error result. Configured callbacks and the throttle manager remain shared; callers must ensure they are safe for concurrent use when using retriers concurrently.

Rejected results become ErrResultRejected and follow the configured error retry policy, budgets, delays, context and throttle. Exhaustion or cancellation returns the zero value of T and an error, as for other failed operations.

### type RetryIfFunc

```go
type RetryIfFunc func(error) bool
```

Function signature of retry if function

### type RetryableFunc

```go
type RetryableFunc func() error
```

Function signature of retryable function

### type RetryableFuncWithData

```go
type RetryableFuncWithData[T any] func() (T, error)
```

Function signature of retryable function with data

### type ThrottleManager

```go
type ThrottleManager interface {
    // AllowRetry is called after attempt failed with err, only when a retry
    // would otherwise follow, and before the delay. Returning false stops
    // retrying immediately with an error matching ErrThrottled.
    // If the context is cancelled during the delay, no retry happens even
    // though AllowRetry returned true.
    AllowRetry(attempt uint, err error) bool
    // OnSuccess is called when attempt succeeded (0 is the first attempt).
    OnSuccess(attempt uint)
}
```

ThrottleManager limits retries across calls, see WithThrottle. Implementations must be safe for concurrent use.

### type Timer

```go
type Timer interface {
    After(time.Duration) <-chan time.Time
}
```

Timer represents the timer used to track time for a retry.

## Contributing

Contributions are very much welcome.

### Makefile

Makefile provides several handy rules, like README.md `generator` , `setup` for prepare build/dev environment, `test`, `cover`, etc...

Try `make help` for more information.

### Before pull request

> maybe you need `make setup` in order to setup environment

please try:
* run tests (`make test`)
* run linter (`make lint`)
* if your IDE don't automaticaly do `go fmt`, run `go fmt` (`make fmt`)

### README

README.md is generated from the package documentation by `tools/genreadme` (layout in [tools/genreadme/README.tmpl](tools/genreadme/README.tmpl)).

Never edit README.md direct, because your change will be lost.
