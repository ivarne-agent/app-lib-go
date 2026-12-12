package process

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/expr"
)

// The captured .NET run (docs/m3-reference) is the reference for the transitions: these tests replay each captured
// process/next with the reference app's process.bpmn and compare the acquire payload, the primary workflow's steps
// and the labels, keys and operation ids with what .NET enqueued.

const refDir = "../../docs/m3-reference/"

// capturedEnqueue is one captured POST workflows.
type capturedEnqueue struct {
	idempotencyKey  string
	instanceVersion int64 // from the state summary the capture writes in place of the signed state
	body            struct {
		Labels    map[string]string `json:"labels"`
		Workflows []struct {
			OperationID string `json:"operationId"`
			Steps       []struct {
				OperationID string `json:"operationId"`
				Command     struct {
					MaxExecutionTime *string `json:"maxExecutionTime"`
					Data             struct {
						CommandKey string          `json:"commandKey"`
						Payload    json.RawMessage `json:"payload"`
					} `json:"data"`
				} `json:"command"`
				Labels map[string]string `json:"labels"`
			} `json:"steps"`
			State string `json:"state"`
		} `json:"workflows"`
	}
	databaseID string // from the response
}

var (
	codeBlock    = regexp.MustCompile("(?s)```(?:json)?\n(.*?)\n```")
	stateVersion = regexp.MustCompile(`instanceVersion=(\d+)`)
)

// readEnqueues returns the engine enqueues of one exchange file, in order.
func readEnqueues(t *testing.T, file string) []capturedEnqueue {
	t.Helper()
	data, err := os.ReadFile(refDir + "exchanges/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var out []capturedEnqueue
	for _, section := range strings.Split(string(data), "\n### seq ") {
		head, _, _ := strings.Cut(section, "\n")
		if !strings.Contains(head, "App -> Engine: POST") || !strings.HasSuffix(head, "/workflows") {
			continue
		}
		blocks := codeBlock.FindAllStringSubmatch(section, -1)
		if len(blocks) != 3 {
			t.Fatalf("%s seq %s: %d code blocks", file, head, len(blocks))
		}
		var e capturedEnqueue
		for _, line := range strings.Split(blocks[0][1], "\n") {
			if v, ok := strings.CutPrefix(line, "idempotency-key: "); ok {
				e.idempotencyKey = v
			}
		}
		if err := json.Unmarshal([]byte(blocks[1][1]), &e.body); err != nil {
			t.Fatalf("%s seq %s: %v", file, head, err)
		}
		if m := stateVersion.FindStringSubmatch(e.body.Workflows[0].State); m != nil {
			fmt.Sscan(m[1], &e.instanceVersion)
		}
		var resp struct {
			Workflows []struct {
				DatabaseID string `json:"databaseId"`
			} `json:"workflows"`
		}
		if err := json.Unmarshal([]byte(blocks[2][1]), &resp); err != nil || len(resp.Workflows) != 1 {
			t.Fatalf("%s seq %s: response %v", file, head, err)
		}
		e.databaseID = resp.Workflows[0].DatabaseID
		out = append(out, e)
	}
	return out
}

func referenceModel(t *testing.T) *Model {
	t.Helper()
	data, err := os.ReadFile(refDir + "config/process.bpmn")
	if err != nil {
		t.Fatal(err)
	}
	p, err := appfiles.ParseProcess(data)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewModel(p, DefaultTaskTypes(), func(string) bool { return false },
		func(id string) bool { return id == "skjema" || id == PDFDataType })
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// referenceCondition evaluates the reference app's two conditions without data: harKommentar is given, the
// action is the request's.
func referenceCondition(harKommentar, action string) Condition {
	return func(_ context.Context, gw Gateway, cond expr.Expr) (bool, error) {
		switch s := cond.String(); {
		case strings.Contains(s, "gatewayAction"):
			return action == "reject", nil
		case strings.Contains(s, "harKommentar"):
			return harKommentar == "ja", nil
		default:
			return false, fmt.Errorf("unexpected condition %s on %s", s, gw.ID)
		}
	}
}

// withoutNulls drops null members recursively: .NET writes null properties, Go leaves them out.
func withoutNulls(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, x := range v {
			if x != nil {
				out[k] = withoutNulls(x)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = withoutNulls(x)
		}
		return out
	}
	return v
}

func sameJSON(t *testing.T, what string, got, want json.RawMessage) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil && len(got) > 0 {
		t.Fatalf("%s: got invalid JSON %s", what, got)
	}
	if err := json.Unmarshal(want, &w); err != nil && len(want) > 0 {
		t.Fatalf("%s: captured invalid JSON %s", what, want)
	}
	if !reflect.DeepEqual(withoutNulls(g), withoutNulls(w)) {
		t.Errorf("%s:\n got %s\nwant %s", what, got, want)
	}
}

func netTimeSpan(d time.Duration) *string {
	if d == 0 {
		return nil
	}
	s := fmt.Sprintf("%02d:%02d:%02d", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
	return &s
}

// compareSteps compares planned steps with a captured workflow's steps.
func compareSteps(t *testing.T, steps []Step, e capturedEnqueue) {
	t.Helper()
	captured := e.body.Workflows[0].Steps
	if len(steps) != len(captured) {
		var got, want []string
		for _, s := range steps {
			got = append(got, s.OperationID)
		}
		for _, s := range captured {
			want = append(want, s.OperationID)
		}
		t.Fatalf("steps\n got %v\nwant %v", got, want)
	}
	for i, s := range steps {
		c := captured[i]
		if s.OperationID != c.OperationID || s.Key != c.Command.Data.CommandKey {
			t.Errorf("step %d = %s/%s, want %s/%s", i, s.OperationID, s.Key, c.OperationID, c.Command.Data.CommandKey)
		}
		if got, want := netTimeSpan(s.MaxExecutionTime), c.Command.MaxExecutionTime; !reflect.DeepEqual(got, want) {
			t.Errorf("step %d %s maxExecutionTime = %v, want %v", i, s.Key, got, want)
		}
		if !reflect.DeepEqual(s.Labels(), c.Labels) {
			t.Errorf("step %d %s labels = %v, want %v", i, s.Key, s.Labels(), c.Labels)
		}
		if string(c.Command.Data.Payload) == "null" {
			if s.Payload != nil {
				t.Errorf("step %d %s payload = %s, want none", i, s.Key, s.Payload)
			}
			continue
		}
		sameJSON(t, fmt.Sprintf("step %d %s payload", i, s.Key), s.Payload, c.Command.Data.Payload)
	}
}

// commitChange returns the captured CommitProcessState transition of a primary workflow.
func commitChange(t *testing.T, e capturedEnqueue) Transition {
	t.Helper()
	for _, s := range e.body.Workflows[0].Steps {
		if s.Command.Data.CommandKey == KeyCommitProcessState {
			var p CommitPayload
			if err := json.Unmarshal(s.Command.Data.Payload, &p); err != nil {
				t.Fatal(err)
			}
			return p.Change
		}
	}
	t.Fatal("no CommitProcessState step")
	return Transition{}
}

// stampTime is the time .NET stamped the transition with: the entered task's start or the process end.
func stampTime(t *testing.T, tr Transition) time.Time {
	t.Helper()
	switch {
	case tr.New.CurrentTask != nil && tr.New.CurrentTask.Started != nil:
		return *tr.New.CurrentTask.Started
	case tr.New.Ended != nil:
		return *tr.New.Ended
	}
	t.Fatal("captured transition is not stamped")
	return time.Time{}
}

var capturedUser = instance.PlatformUser{UserID: new(30001), AuthenticationLevel: 3, NationalIdentityNumber: "01019050188"}

func TestCapturedTransitions(t *testing.T) {
	m := referenceModel(t)
	tests := []struct {
		file         string
		harKommentar string
		action       string
		target       string
		release      bool // the primary releases (no service task)
	}{
		{"A-12-put-process-next.md", "nei", "", "Task_Pdf", false}, // data -> gateway default -> PDF -> end
		{"B-13-put-process-next.md", "ja", "", "Task_2", true},     // data -> gateway -> confirmation
		{"B-16-put-process-next.md", "ja", "reject", "Task_1", true},
		{"B-20-put-process-next.md", "ja", "", "Task_2", true}, // second visit, flow 4
		{"B-23-put-process-next.md", "ja", "confirm", "Task_Pdf", false},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			enq := readEnqueues(t, tt.file)
			acquire, primary := enq[0], enq[1]

			// The request: the instance as it was, the target through the gateways, the acquire payload.
			var captured AcquirePayload
			if err := json.Unmarshal(acquire.body.Workflows[0].Steps[0].Command.Data.Payload, &captured); err != nil {
				t.Fatal(err)
			}
			guid := captured.Change.Events[0].InstanceID[strings.Index(captured.Change.Events[0].InstanceID, "/")+1:]
			old := captured.Change.Old
			old.Status = instance.ProcessStatusIdle
			in := &instance.Instance{ID: "530001/" + guid, InstanceOwner: instance.InstanceOwner{PartyID: "530001"}, Process: &old}
			from := old.CurrentTask.ElementID
			target, err := m.Next(context.Background(), from, referenceCondition(tt.harKommentar, tt.action))
			if err != nil || target.ID != tt.target {
				t.Fatalf("Next(%s) = %+v, %v; want %s", from, target, err, tt.target)
			}
			tr, err := Compute(in, target, tt.action)
			if err != nil {
				t.Fatal(err)
			}
			step := AcquireStep(tr)
			if step.Key != KeyAcquireProcessingStatus || step.OperationID != acquire.body.Workflows[0].Steps[0].OperationID {
				t.Errorf("acquire step = %s/%s", step.Key, step.OperationID)
			}
			sameJSON(t, "acquire payload", step.Payload, acquire.body.Workflows[0].Steps[0].Command.Data.Payload)
			if got := acquire.body.Workflows[0].OperationID; got != AcquireOperationID {
				t.Errorf("acquire operationId %q", got)
			}
			if got := AcquireIdempotencyKey(guid, acquire.instanceVersion); got != acquire.idempotencyKey {
				t.Errorf("acquire key = %s, want %s", got, acquire.idempotencyKey)
			}
			if got := Labels(tr, guid); !reflect.DeepEqual(got, acquire.body.Labels) {
				t.Errorf("acquire labels = %v, want %v", got, acquire.body.Labels)
			}

			// The acquire callback: the transition read back from the payload, stamped, planned.
			var back AcquirePayload
			if err := json.Unmarshal(step.Payload, &back); err != nil {
				t.Fatal(err)
			}
			if back.Change.Target != tr.Target || back.Change.Reject != (tt.action == "reject") {
				t.Errorf("read back: target %+v reject %v, computed %+v", back.Change.Target, back.Change.Reject, tr.Target)
			}
			at := stampTime(t, commitChange(t, primary))
			back.Change.Stamp(at, capturedUser)
			steps, release := Plan(back.Change, PlanOptions{RemoveHiddenData: true})
			if release != tt.release {
				t.Errorf("release = %v", release)
			}
			compareSteps(t, steps, primary)
			if got, want := OperationID(back.Change), primary.body.Workflows[0].OperationID; got != want {
				t.Errorf("operationId = %q, want %q", got, want)
			}
			if got := Labels(back.Change, guid); !reflect.DeepEqual(got, primary.body.Labels) {
				t.Errorf("primary labels = %v, want %v", got, primary.body.Labels)
			}
			if got := DependentIdempotencyKey(acquire.databaseID); got != primary.idempotencyKey {
				t.Errorf("primary key = %s, want %s", got, primary.idempotencyKey)
			}
			if tt.release {
				if len(enq) != 2 {
					t.Fatalf("%d enqueues", len(enq))
				}
				return
			}

			// ExecuteServiceTask: the next transition from the service task, stamped with that step's time.
			cont := enq[2]
			in.Process = &back.Change.New
			target, err = m.Next(context.Background(), target.ID, nil)
			if err != nil || target.Kind != TargetEndEvent {
				t.Fatalf("Next(%s) = %+v, %v", tt.target, target, err)
			}
			next, err := Compute(in, target, "")
			if err != nil {
				t.Fatal(err)
			}
			next.Stamp(stampTime(t, commitChange(t, cont)), capturedUser)
			steps, release = Plan(next, PlanOptions{})
			if !release {
				t.Error("the process end releases")
			}
			compareSteps(t, steps, cont)
			if got, want := OperationID(next), cont.body.Workflows[0].OperationID; got != want {
				t.Errorf("continuation operationId = %q, want %q", got, want)
			}
			if got := Labels(next, guid); !reflect.DeepEqual(got, cont.body.Labels) {
				t.Errorf("continuation labels = %v, want %v", got, cont.body.Labels)
			}
			if got := DependentIdempotencyKey(primary.databaseID); got != cont.idempotencyKey {
				t.Errorf("continuation key = %s, want %s", got, cont.idempotencyKey)
			}
		})
	}
}
