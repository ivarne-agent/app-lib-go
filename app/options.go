package app

import (
	"encoding/json"
	"net/http"
	"time"
)

// WithMiddleware wraps the app's HTTP handler. The first middleware given is the outermost. [App.Handler] and
// [App.Run] serve the wrapped handler. A middleware sees every request, the workflow engine's callbacks included,
// before the runtime does, so it is for tests and for infrastructure (tracing, metrics), not for business logic.
func WithMiddleware(mw func(http.Handler) http.Handler) Option {
	return func(o *options) {
		if mw != nil {
			o.middleware = append(o.middleware, mw)
		}
	}
}

// StepOverride changes one step of a workflow the app enqueues in the workflow engine. Test-only: see
// [WithTestStepOverride].
type StepOverride struct {
	// RetryStrategy is the step's retryStrategy as the engine reads it, for example
	// {"backoffType":"Exponential","baseInterval":"00:00:01","maxRetries":3}. Nil keeps the engine's default.
	RetryStrategy json.RawMessage
	// MaxExecutionTime replaces the command's maxExecutionTime (how long the engine waits for one callback before
	// it cancels and retries it). Zero keeps the planned one.
	MaxExecutionTime time.Duration
}

// WithTestStepOverride lets a test change the retry strategy and the execution time limit of the steps the app
// enqueues, so it can make the workflow engine give up on a step, or cancel one, in seconds instead of a day or
// ten minutes. f is called for every step of every workflow, with the instance guid (lower case, D format) and the
// step's command key; it must be safe for concurrent use. Both values are part of the engine's idempotency
// fingerprint, so changing them for an instance whose workflows are already enqueued makes a re-enqueue conflict.
//
// It is refused by [New] unless ASPNETCORE_ENVIRONMENT is Development: a production app never sends a retry
// strategy.
func WithTestStepOverride(f func(instanceGUID, commandKey string) StepOverride) Option {
	return func(o *options) { o.stepOverride = f }
}
