package authorization

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The golden files in testdata/golden were produced by running the real .NET code (Altinn.Common.PEP 5.0.0
// DecisionHelper and Altinn.App.Core 9.0.0-preview.15 MultiDecisionHelper) with testdata/dotnet-generator.

func loadGolden(t *testing.T, name string, v any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func goldenClaims(t *testing.T, payload json.RawMessage) []Claim {
	t.Helper()
	claims, err := ClaimsFromPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	return claims
}

func TestRequestsEqualDotNet(t *testing.T) {
	var cases []struct {
		Name   string          `json:"name"`
		Claims json.RawMessage `json:"claims"`
		Kind   string          `json:"kind"`
		Call   struct {
			Org          string `json:"org"`
			App          string `json:"app"`
			Action       string `json:"action"`
			Party        int    `json:"party"`
			InstanceGUID string `json:"instanceGuid"`
			Task         string `json:"task"`
			Instance     struct {
				ID           string `json:"id"`
				AppID        string `json:"appId"`
				OwnerPartyID string `json:"ownerPartyId"`
				Task         string `json:"task"`
				EndEvent     string `json:"endEvent"`
			} `json:"instance"`
			Actions []string `json:"actions"`
		} `json:"call"`
		Wire string `json:"wire"`
	}
	loadGolden(t, "requests.json", &cases)
	if len(cases) < 50 {
		t.Fatalf("only %d golden requests", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			claims := goldenClaims(t, c.Claims)
			var root RequestRoot
			var err error
			switch c.Kind {
			case "decision":
				root, err = BuildRequest(claims, Request{Org: c.Call.Org, App: c.Call.App, Action: c.Call.Action,
					PartyID: c.Call.Party, InstanceGUID: c.Call.InstanceGUID, Task: c.Call.Task})
			case "multi":
				i := c.Call.Instance
				root, err = BuildMultiRequest(claims, InstanceRef{ID: i.ID, AppID: i.AppID, OwnerPartyID: i.OwnerPartyID,
					Task: i.Task, EndEvent: i.EndEvent}, c.Call.Actions)
			default:
				t.Fatalf("unknown kind %q", c.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := Marshal(root)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.Wire {
				t.Errorf("request differs from .NET\n got: %s\nwant: %s", got, c.Wire)
			}
		})
	}
}

func TestDecisionsEqualDotNet(t *testing.T) {
	var cases []struct {
		Name                        string          `json:"name"`
		Claims                      json.RawMessage `json:"claims"`
		Response                    Response        `json:"response"`
		Authorized                  string          `json:"authorized"`
		RequiredAuthenticationLevel *string         `json:"requiredAuthenticationLevel"`
	}
	loadGolden(t, "decisions.json", &cases)
	if len(cases) < 100 {
		t.Fatalf("only %d golden decisions", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := Evaluate(c.Response.Response, goldenClaims(t, c.Claims))
			if want := c.Authorized == "true"; got.Authorized != want {
				t.Errorf("Authorized = %v, .NET says %s", got.Authorized, c.Authorized)
			}
			wantLevel := ""
			if c.RequiredAuthenticationLevel != nil {
				wantLevel = *c.RequiredAuthenticationLevel
			}
			if got.RequiredAuthenticationLevel != wantLevel {
				t.Errorf("RequiredAuthenticationLevel = %q, .NET says %q", got.RequiredAuthenticationLevel, wantLevel)
			}
		})
	}
}

func TestMultiDecisionsEqualDotNet(t *testing.T) {
	var cases []struct {
		Name      string          `json:"name"`
		Claims    json.RawMessage `json:"claims"`
		Requested []string        `json:"requested"`
		Response  Response        `json:"response"`
		Result    map[string]bool `json:"result"`
	}
	loadGolden(t, "multidecisions.json", &cases)
	if len(cases) == 0 {
		t.Fatal("no golden multi decisions")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			actions := map[string]bool{}
			for _, a := range c.Requested {
				actions[a] = false
			}
			got := EvaluateMulti(actions, c.Response.Response, goldenClaims(t, c.Claims))
			if len(got) != len(c.Result) {
				t.Errorf("got %v, .NET %v", got, c.Result)
			}
			for k, want := range c.Result {
				if got[k] != want {
					t.Errorf("%s = %v, .NET says %v (all: %v)", k, got[k], want, c.Result)
				}
			}
		})
	}
}
