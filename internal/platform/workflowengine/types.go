package workflowengine

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// AppContext is the enqueue's context for the engine's "app" command: where the callbacks go and the token they
// carry (WA/Commands/AppCommand/AppCommand.cs:54-82 requires org, app, instanceOwnerPartyId > 0, instanceGuid and
// callbackToken). The engine leaves the context out of its idempotency fingerprint.
type AppContext struct {
	// Actor is optional for the engine, which echoes it in every callback body. preview.15 sends it; the
	// c2519eb667 source carries the actor in the token instead. Nil leaves it out.
	Actor                json.RawMessage `json:"actor,omitempty"`
	Org                  string          `json:"org"`
	App                  string          `json:"app"`
	InstanceOwnerPartyID int             `json:"instanceOwnerPartyId"`
	InstanceGUID         string          `json:"instanceGuid"` // D format
	CallbackToken        string          `json:"callbackToken"`
}

// EnqueueRequest is the body of POST {ns}/workflows.
type EnqueueRequest struct {
	Labels    map[string]string `json:"labels,omitempty"`
	Context   AppContext        `json:"context"`
	Workflows []Workflow        `json:"workflows"`
}

// CommandKeys returns the distinct command keys of the app steps of every workflow, sorted ordinally: the
// commands claim of the callback token minted for this enqueue (WorkflowCallbackTokenGenerator.cs:72-91).
func (r EnqueueRequest) CommandKeys() []string {
	var keys []string
	for _, w := range r.Workflows {
		for _, s := range w.Steps {
			if s.Command.Type == CommandTypeApp && s.Command.Data.CommandKey != "" {
				keys = append(keys, s.Command.Data.CommandKey)
			}
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

// Workflow is one workflow of an enqueue. The pointer and slice fields are written as null when unset, as .NET
// writes them.
type Workflow struct {
	Ref         *string    `json:"ref"`
	OperationID string     `json:"operationId"`
	Steps       []Step     `json:"steps"`
	StartAt     *time.Time `json:"startAt"`
	// State is the sealed callback state (workflow.Seal), the first step's input.
	State          *string  `json:"state"`
	DependsOn      []string `json:"dependsOn"`
	Links          []string `json:"links"`
	DependsOnHeads bool     `json:"dependsOnHeads"`
	IsHead         *bool    `json:"isHead"`
	// Mailbox is not used in M3; nil is written as null.
	Mailbox json.RawMessage `json:"mailbox"`
}

// Step is one step of a workflow.
type Step struct {
	OperationID string  `json:"operationId"`
	Command     Command `json:"command"`
	// RetryStrategy is not used in M3 (the engine's default applies); nil is written as null.
	RetryStrategy json.RawMessage   `json:"retryStrategy"`
	Labels        map[string]string `json:"labels"`
}

// CommandTypeApp is the only command type the engine accepts from an app.
const CommandTypeApp = "app"

// Command is a step's command.
type Command struct {
	Type string `json:"type"` // CommandTypeApp
	// MaxExecutionTime and WaitBudget are .NET TimeSpans in constant format, e.g. "00:10:00"; see TimeSpan.
	MaxExecutionTime *string     `json:"maxExecutionTime"`
	WaitBudget       *string     `json:"waitBudget"`
	Data             CommandData `json:"data"`
}

// CommandData routes a callback: the engine posts to the command endpoint + CommandKey and passes Payload
// through verbatim. Payload is part of the idempotency fingerprint.
type CommandData struct {
	CommandKey string  `json:"commandKey"`
	Payload    *string `json:"payload"`
}

// AppCommand returns an app command for key with the given payload (nil for none).
func AppCommand(key string, payload *string) Command {
	return Command{Type: CommandTypeApp, Data: CommandData{CommandKey: key, Payload: payload}}
}

// EnqueuedWorkflow is one created (or matched) workflow, in request order.
type EnqueuedWorkflow struct {
	Ref        *string `json:"ref"`
	DatabaseID string  `json:"databaseId"`
	Namespace  string  `json:"namespace"`
}

// Enqueued is the answer to an enqueue.
type Enqueued struct {
	Workflows []EnqueuedWorkflow `json:"workflows"`
	// Replayed is true when the engine answered 200: the key was used before with the same fingerprint, and
	// Workflows are the original ones.
	Replayed bool `json:"-"`
}

// Head statuses (PersistentItemStatus).
const (
	StatusEnqueued         = "Enqueued"
	StatusProcessing       = "Processing"
	StatusRequeued         = "Requeued"
	StatusCompleted        = "Completed"
	StatusFailed           = "Failed"
	StatusCanceled         = "Canceled"
	StatusDependencyFailed = "DependencyFailed"
	StatusAbandoned        = "Abandoned"
	StatusWaiting          = "Waiting"
	StatusHeld             = "Held"
)

// Active reports whether a workflow in this status still has work ahead (the engine's "not settled":
// Enqueued, Processing, Requeued, Waiting, Held).
func Active(status string) bool {
	switch status {
	case StatusEnqueued, StatusProcessing, StatusRequeued, StatusWaiting, StatusHeld:
		return true
	}
	return false
}

// Head is a head workflow of a collection (CollectionHeadStatus).
type Head struct {
	DatabaseID     string            `json:"databaseId"`
	Status         string            `json:"status"`
	Labels         map[string]string `json:"labels"`
	StepsCompleted *int              `json:"stepsCompleted"`
	StepsTotal     *int              `json:"stepsTotal"`
	CreatedAt      *time.Time        `json:"createdAt"`
	ResumedAt      *time.Time        `json:"resumedAt"`
	WaitingReason  *string           `json:"waitingReason"`
	FailedAttempts *int              `json:"failedAttempts"`
	FirstFailedAt  *time.Time        `json:"firstFailedAt"`
}

// Collection is GET collections/{key} (WorkflowCollectionDetailResponse), and one snapshot of its event stream.
type Collection struct {
	Key         string     `json:"key"`
	Namespace   string     `json:"namespace"`
	Heads       []Head     `json:"heads"`
	CurrentTime *time.Time `json:"currentTime"`
	CreatedAt   *time.Time `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
}

// WorkflowStatus is GET workflows/{id} and one entry of GET workflows (WorkflowStatusResponse).
type WorkflowStatus struct {
	DatabaseID         string            `json:"databaseId"`
	CollectionKey      string            `json:"collectionKey,omitempty"`
	OperationID        string            `json:"operationId"`
	IdempotencyKey     string            `json:"idempotencyKey"`
	Namespace          string            `json:"namespace"`
	CreatedAt          *time.Time        `json:"createdAt"`
	UpdatedAt          *time.Time        `json:"updatedAt,omitempty"`
	ExecutionStartedAt *time.Time        `json:"executionStartedAt,omitempty"`
	StartAt            *time.Time        `json:"startAt,omitempty"`
	BackoffUntil       *time.Time        `json:"backoffUntil,omitempty"`
	Labels             map[string]string `json:"labels,omitempty"`
	OverallStatus      string            `json:"overallStatus"`
	// Dependencies, Dependents and Links map workflow ids to their status.
	Dependencies map[string]string `json:"dependencies,omitempty"`
	Dependents   map[string]string `json:"dependents,omitempty"`
	Links        map[string]string `json:"links,omitempty"`
	// InitialState is only sent when the state was asked for (ListQuery.IncludeState).
	InitialState *string      `json:"initialState,omitempty"`
	IsHead       *bool        `json:"isHead,omitempty"`
	Role         string       `json:"role"` // "Primary" or "Auxiliary"
	Steps        []StepStatus `json:"steps"`
}

// StepStatus is one step of a WorkflowStatus.
type StepStatus struct {
	DatabaseID         string            `json:"databaseId"`
	OperationID        string            `json:"operationId"`
	ProcessingOrder    int               `json:"processingOrder"`
	UpdatedAt          *time.Time        `json:"updatedAt,omitempty"`
	ExecutionStartedAt *time.Time        `json:"executionStartedAt,omitempty"`
	Labels             map[string]string `json:"labels,omitempty"`
	Command            struct {
		Type string `json:"type"`
	} `json:"command"`
	Status          string     `json:"status"`
	RetryCount      int        `json:"retryCount"`
	FirstFailedAt   *time.Time `json:"firstFailedAt,omitempty"`
	DeferCount      int        `json:"deferCount"`
	FirstDeferredAt *time.Time `json:"firstDeferredAt,omitempty"`
	LastDeferReason *string    `json:"lastDeferReason,omitempty"`
	StateOut        *string    `json:"stateOut,omitempty"`
	// RetryStrategy is the step's own strategy, when it has one.
	RetryStrategy json.RawMessage `json:"retryStrategy,omitempty"`
	ErrorHistory  []ErrorEntry    `json:"errorHistory,omitempty"`
}

// ErrorEntry is one failed attempt of a step.
type ErrorEntry struct {
	Timestamp      *time.Time `json:"timestamp"`
	Message        string     `json:"message"`
	HTTPStatusCode *int       `json:"httpStatusCode"`
	WasRetryable   bool       `json:"wasRetryable"`
}

// ListQuery filters GET workflows. Empty fields are not sent.
type ListQuery struct {
	CollectionKey string
	// Labels are sent as label=key:value, all must match.
	Labels   map[string]string
	Statuses []string
	Role     string // "primary" or "auxiliary"
	// PageSize is the engine's page size (1-100, engine default 25). ListWorkflows reads every page.
	PageSize int
	// IncludeState asks for initialState and stateOut. The engine includes them by default; the client sends
	// includeState=false unless this is set, since they carry the form data and are large.
	IncludeState bool
}

// CallbackRequest is the body of the engine's POST to the app for one step (AppCallbackPayload.cs:12-91).
type CallbackRequest struct {
	CommandKey string `json:"commandKey"`
	// Actor is echoed from the enqueue's context.actor; the app takes the actor from the token instead.
	Actor   json.RawMessage `json:"actor,omitempty"`
	Payload *string         `json:"payload"`
	// WorkflowID and StepID are engine ids; StepID is also the callback's Idempotency-Key header and the
	// Idempotency-Key of the step's Storage save.
	WorkflowID string `json:"workflowId"`
	StepID     string `json:"stepId"`
	// ExecutionReferenceTime is the workflow's startAt, else the step's createdAt: stable across retries.
	ExecutionReferenceTime time.Time `json:"executionReferenceTime"`
	// State is the sealed state; nil on an illegitimate callback.
	State             *string    `json:"state"`
	RetryCount        int        `json:"retryCount"`
	ExecutionDeadline *time.Time `json:"executionDeadline"`
	DeferCount        int        `json:"deferCount"`
	FirstDeferredAt   *time.Time `json:"firstDeferredAt"`
	WaitDeadline      *time.Time `json:"waitDeadline"`
	IsFinalWaitCheck  bool       `json:"isFinalWaitCheck"`
	// Mailbox is set only on a receive workflow's first step; not used in M3.
	Mailbox json.RawMessage `json:"mailbox,omitempty"`
}

// CallbackResponse is the app's 200 answer to a callback: always an object, since any other 2xx body fails the
// step for good (P12). A nil State keeps the previous state for the next step.
type CallbackResponse struct {
	State *string `json:"state"`
	Defer *Defer  `json:"defer"`
}

// Defer parks the step. Delay is a TimeSpan in constant format and must be positive.
type Defer struct {
	Delay  string `json:"delay"`
	Reason string `json:"reason,omitempty"`
}

// TimeSpan formats d as a .NET TimeSpan in constant ("c") format: [d.]hh:mm:ss[.fffffff]. A negative duration
// is written as zero; precision is 100 ns.
func TimeSpan(d time.Duration) string {
	d = max(d, 0)
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	out := fmt.Sprintf("%02d:%02d:%02d", d/time.Hour, d%time.Hour/time.Minute, d%time.Minute/time.Second)
	if days > 0 {
		out = fmt.Sprintf("%d.%s", days, out)
	}
	if ticks := d % time.Second / 100; ticks > 0 {
		out += fmt.Sprintf(".%07d", ticks)
	}
	return out
}
