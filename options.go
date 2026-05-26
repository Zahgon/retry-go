package retry

import (
	"context"
	"time"
)

// Function signature of retry if function
type RetryIfFunc func(error) bool

// Function signature of OnRetry function
type OnRetryFunc func(attempt uint, err error)

// DelayContext provides configuration values needed for delay calculation.
type DelayContext interface {
	Delay() time.Duration
	MaxJitter() time.Duration
	MaxBackOffN() uint
	MaxDelay() time.Duration
}

// DelayTypeFunc is called to return the next delay to wait after the retriable function fails on `err` after `n` attempts.
type DelayTypeFunc func(n uint, err error, config DelayContext) time.Duration

// Timer represents the timer used to track time for a retry.
type Timer interface {
	After(time.Duration) <-chan time.Time
}

// retrierCore holds the core configuration and business logic for retry operations.
// this is then used by Retrier and RetrierWithData public APIs
type retrierCore struct {
	attempts                      uint
	attemptsForError              map[error]uint
	delay                         time.Duration
	maxDelay                      time.Duration
	maxJitter                     time.Duration
	onRetry                       OnRetryFunc
	retryIf                       RetryIfFunc
	delayType                     DelayTypeFunc
	lastErrorOnly                 bool
	context                       context.Context
	timer                         Timer
	wrapContextErrorWithLastError bool

	maxBackOffN uint // pre-computed for BackOffDelay, immutable after New()
}

// Delay implements DelayContext
func (r *retrierCore) Delay() time.Duration {
	_ = "STUB: not implemented"

	// MaxJitter implements DelayContext
	return *new(time.Duration)
}

func (r *retrierCore) MaxJitter() time.Duration {
	_ = "STUB: not implemented"
	return *

	// MaxBackOffN implements DelayContext
	new(time.Duration)
}

func (r *retrierCore) MaxBackOffN() uint { _ = "STUB: not implemented"; return 0 }

// MaxDelay implements DelayContext
func (r *retrierCore) MaxDelay() time.Duration {
	_ = "STUB: not implemented"

	// Retrier is for retry operations that return only an error.
	return *new(time.Duration)
}

type Retrier struct {
	*retrierCore
}

// RetrierWithData is for retry operations that return data and an error.
type RetrierWithData[T any] struct {
	*retrierCore
}

// Option represents an option for retry.
type Option func(*retrierCore)

func newRetrieerCore(opts ...Option) *retrierCore { _ = "STUB: not implemented"; return nil }

// New creates a new Retrier with the given options.
// The returned Retrier can be safely reused across multiple retry operations.
func New(opts ...Option) *Retrier { _ = "STUB: not implemented"; return nil }

// NewWithData creates a new RetrierWithData[T] with the given options.
// The returned retrier can be safely reused across multiple retry operations.
func NewWithData[T any](opts ...Option) *RetrierWithData[T] { _ = "STUB: not implemented"; return nil }

func emptyOption(r *retrierCore) {
	_ = "STUB: not implemented"

	// return the direct last error that came from the retried function
	// default is false (return wrapped errors with everything)
	return
}

func LastErrorOnly(lastErrorOnly bool) Option { _ = "STUB: not implemented"; return *new(Option) }

// Attempts set count of retry. Setting to 0 will retry until the retried function succeeds.
// default is 10
func Attempts(attempts uint) Option { _ = "STUB: not implemented"; return *new(Option) }

// UntilSucceeded will retry until the retried function succeeds. Equivalent to setting Attempts(0).
func UntilSucceeded() Option { _ = "STUB: not implemented"; return *new(Option) }

// AttemptsForError sets count of retry in case execution results in given `err`
// Retries for the given `err` are also counted against total retries.
// The retry will stop if any of given retries is exhausted.
//
// added in 4.3.0
func AttemptsForError(attempts uint, err error) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// Delay set delay between retry
// default is 100ms
func Delay(delay time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// MaxDelay set maximum delay between retry
// does not apply by default
func MaxDelay(maxDelay time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// MaxJitter sets the maximum random Jitter between retries for RandomDelay
func MaxJitter(maxJitter time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

// DelayType set type of the delay between retries
// default is a combination of BackOffDelay and RandomDelay for exponential backoff with jitter
func DelayType(delayType DelayTypeFunc) Option { _ = "STUB: not implemented"; return *new(Option) }

// BackOffDelay is a DelayType which increases delay between consecutive retries
func BackOffDelay(n uint, _ error, config DelayContext) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// FixedDelay is a DelayType which keeps delay the same through all iterations
func FixedDelay(_ uint, _ error, config DelayContext) time.Duration {
	_ = "STUB: not implemented"
	return *

	// RandomDelay is a DelayType which picks a random delay up to maxJitter
	new(time.Duration)
}

func RandomDelay(_ uint, _ error, config DelayContext) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// CombineDelay is a DelayType the combines all of the specified delays into a new DelayTypeFunc
func CombineDelay(delays ...DelayTypeFunc) DelayTypeFunc {
	_ = "STUB: not implemented"
	return *new(DelayTypeFunc)
}

// FullJitterBackoffDelay is a DelayTypeFunc that calculates delay using exponential backoff
// with full jitter. The delay is a random value between 0 and the current backoff ceiling.
// Formula: sleep = random_between(0, min(cap, base * 2^attempt))
// It uses config.Delay as the base delay and config.MaxDelay as the cap.
func FullJitterBackoffDelay(n uint, err error, config DelayContext) time.Duration {
	_ = "STUB: not implemented"
	// Calculate the exponential backoff ceiling for the current attempt
	return *new(time.Duration)
}

// If MaxDelay is set and backoffCeiling exceeds it, cap at MaxDelay

// Ensure backoffCeiling is at least 0

// Add jitter: random value between 0 and backoffCeiling
// rand.Int63n panics if argument is <= 0

// No delay if ceiling is zero or negative

// #nosec G404 -- Using math/rand is acceptable for non-security critical jitter.

// OnRetry function callback are called each retry
//
// log each retry example:
//
//	retry.New(
//		retry.OnRetry(func(n uint, err error) {
//			log.Printf("#%d: %s\n", n, err)
//		}),
//	).Do(
//		func() error {
//			return errors.New("some error")
//		},
//	)
func OnRetry(onRetry OnRetryFunc) Option { _ = "STUB: not implemented"; return *new(Option) }

// RetryIf controls whether a retry should be attempted after an error
// (assuming there are any retry attempts remaining)
//
// skip retry if special error example:
//
//	retry.New(
//		retry.RetryIf(func(err error) bool {
//			if err.Error() == "special error" {
//				return false
//			}
//			return true
//		}),
//	).Do(
//		func() error {
//			return errors.New("special error")
//		},
//	)
//
// By default RetryIf stops execution if the error is wrapped using `retry.Unrecoverable`,
// so above example may also be shortened to:
//
//	retry.New().Do(
//		func() error {
//			return retry.Unrecoverable(errors.New("special error"))
//		},
//	)
func RetryIf(retryIf RetryIfFunc) Option { _ = "STUB: not implemented"; return *new(Option) }

// Context allow to set context of retry
// default are Background context
//
// example of immediately cancellation (maybe it isn't the best example, but it describes behavior enough; I hope)
//
//	ctx, cancel := context.WithCancel(context.Background())
//	cancel()
//
//	retry.New(
//		retry.Context(ctx),
//	).Do(
//		func() error {
//			...
//		},
//	)
func Context(ctx context.Context) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithTimer provides a way to swap out timer module implementations.
// This primarily is useful for mocking/testing, where you may not want to explicitly wait for a set duration
// for retries.
//
// example of augmenting time.After with a print statement
//
//	type struct MyTimer {}
//
//	func (t *MyTimer) After(d time.Duration) <- chan time.Time {
//	    fmt.Print("Timer called!")
//	    return time.After(d)
//	}
//
//	retry.New(
//	    retry.WithTimer(&MyTimer{}),
//	).Do(
//	    func() error { ... },
//	)
func WithTimer(t Timer) Option { _ = "STUB: not implemented"; return *new(Option) }

// WrapContextErrorWithLastError allows the context error to be returned wrapped with the last error that the
// retried function returned. This is only applicable when Attempts is set to 0 to retry indefinitly and when
// using a context to cancel / timeout
//
// default is false
//
//	ctx, cancel := context.WithCancel(context.Background())
//	defer cancel()
//
//	retry.New(
//		retry.Context(ctx),
//		retry.Attempts(0),
//		retry.WrapContextErrorWithLastError(true),
//	).Do(
//		func() error {
//			...
//		},
//	)
func WrapContextErrorWithLastError(wrapContextErrorWithLastError bool) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}
