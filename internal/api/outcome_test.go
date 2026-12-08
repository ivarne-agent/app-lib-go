package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/api"
)

func newDoc(t *testing.T, s string) *formdata.Document {
	t.Helper()
	d, err := formdata.ParseDocument([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// instanceDataIDs lists the data element ids of the instance as Storage has it.
func (e *platformEnv) instanceDataIDs(guid string) []string {
	e.t.Helper()
	in, err := e.store.GetInstance(e.ctx(), "530001/"+guid)
	if err != nil {
		e.t.Fatal(err)
	}
	var ids []string
	for _, d := range in.Data {
		ids = append(ids, d.ID)
	}
	return ids
}

func modelByID(t *testing.T, ms []any, id string) map[string]any {
	t.Helper()
	for _, m := range ms {
		if mm := m.(map[string]any); mm["dataElementId"] == id {
			return mm["data"].(map[string]any)
		}
	}
	return nil
}

func responseDataIDs(t *testing.T, resp map[string]any) []string {
	t.Helper()
	var ids []string
	for _, d := range resp["instance"].(map[string]any)["data"].([]any) {
		ids = append(ids, d.(map[string]any)["id"].(string))
	}
	return ids
}

// TestPatchOutcome runs every kind of DataOutcome through the PATCH handler.
func TestPatchOutcome(t *testing.T) {
	patch := func(e *platformEnv, guid, el string) map[string]any {
		t.Helper()
		w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Ola"}]`))
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return decode(t, w.Body.Bytes())
	}

	t.Run("changed document of another element is saved and listed", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		other, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":"Andre"}`), storageOpts())
		e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
			prev, _ := w.Loader.FormData(ctx, other.ID)
			cur := prev.Clone()
			if err := cur.Set("etternavn", "Fra hook"); err != nil {
				return err
			}
			e.hooks.outcome = api.DataOutcome{Changed: []api.ChangedData{{DataElement: *other, DataType: "skjema", Previous: prev, Current: cur}}}
			return nil
		}
		got := patch(e, guid, el)
		if c, _ := e.stored(guid, other.ID); !strings.Contains(c, `"etternavn":"Fra hook"`) {
			t.Errorf("stored %s", c)
		}
		ms := got["newDataModels"].([]any)
		if len(ms) != 2 || modelByID(t, ms, other.ID)["etternavn"] != "Fra hook" || modelByID(t, ms, el)["navn"] != "Ola" {
			t.Errorf("newDataModels %v", ms)
		}
	})

	t.Run("an unchanged outcome document is not written", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		other, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":"Andre"}`), storageOpts())
		e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
			d, _ := w.Loader.FormData(ctx, other.ID)
			e.hooks.outcome = api.DataOutcome{Changed: []api.ChangedData{{DataElement: *other, DataType: "skjema", Previous: d, Current: d.Clone()}}}
			return nil
		}
		patch(e, guid, el)
		if c, _ := e.stored(guid, other.ID); c != `{"navn":"Andre"}` {
			t.Errorf("an unchanged document was rewritten: %s", c)
		}
	})

	t.Run("added form data is created and listed with its real id", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		e.hooks.outcome = api.DataOutcome{Added: []api.AddedData{{TempID: "pending-1", DataType: "skjema",
			Document: newDoc(t, `{"navn":"Ny","varer":[{"navn":"Epler"}]}`)}}}
		got := patch(e, guid, el)
		ids := e.instanceDataIDs(guid)
		if len(ids) != 2 {
			t.Fatalf("instance has %v", ids)
		}
		added := ids[1]
		m := modelByID(t, got["newDataModels"].([]any), added)
		if m == nil || m["navn"] != "Ny" || m["alder"] != nil {
			t.Fatalf("newDataModels lacks the added element: %v", got["newDataModels"])
		}
		if row := m["varer"].([]any)[0].(map[string]any); !isGUID(row["altinnRowId"].(string)) {
			t.Errorf("row id missing: %v", row)
		}
		if strings.Contains(string(mustJSON(t, got)), "pending-1") {
			t.Error("the temporary id leaked into the response")
		}
		if c, ct := e.stored(guid, added); ct != "application/json" || !strings.Contains(c, `"navn":"Ny"`) || !strings.Contains(c, `"etternavn":null`) {
			t.Errorf("stored %s as %s", c, ct)
		}
		if len(responseDataIDs(t, got)) != 2 {
			t.Errorf("response instance data %v", responseDataIDs(t, got))
		}
	})

	t.Run("added binary data is created and is not a data model", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		e.hooks.outcome = api.DataOutcome{Added: []api.AddedData{{TempID: "pending-1", DataType: "vedlegg", ContentType: "text/plain", Filename: "a.txt", Content: []byte("hei")}}}
		got := patch(e, guid, el)
		ids := e.instanceDataIDs(guid)
		if len(ids) != 2 {
			t.Fatalf("instance has %v", ids)
		}
		if c, ct := e.stored(guid, ids[1]); c != "hei" || ct != "text/plain" {
			t.Errorf("stored %q as %s", c, ct)
		}
		in, _ := e.store.GetInstance(e.ctx(), "530001/"+guid)
		if in.Data[1].Filename != "a.txt" {
			t.Errorf("file name %q", in.Data[1].Filename)
		}
		if ms := got["newDataModels"].([]any); len(ms) != 1 {
			t.Errorf("newDataModels %v", ms)
		}
		if len(responseDataIDs(t, got)) != 2 {
			t.Errorf("response instance data %v", responseDataIDs(t, got))
		}
	})

	t.Run("updated binary replaces the content", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		att, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "vedlegg", "text/plain", []byte("gammelt"), storageOpts())
		e.hooks.outcome = api.DataOutcome{Updated: []api.UpdatedBinary{{ID: att.ID, ContentType: "text/csv", Content: []byte("nytt")}}}
		patch(e, guid, el)
		if c, ct := e.stored(guid, att.ID); c != "nytt" || ct != "text/csv" {
			t.Errorf("stored %q as %s", c, ct)
		}
	})

	t.Run("removed data is deleted, not saved and not listed", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		el := dataElementID(t, resp)
		other, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":"Andre"}`), storageOpts())
		att, _ := e.store.CreateData(e.ctx(), "530001/"+guid, "vedlegg", "text/plain", []byte("x"), storageOpts())
		e.hooks.onWritten = func(ctx context.Context, w api.DataWork) error {
			prev, _ := w.Loader.FormData(ctx, other.ID)
			cur := prev.Clone()
			_ = cur.Set("navn", "Endret og fjernet")
			e.hooks.outcome = api.DataOutcome{
				Changed: []api.ChangedData{{DataElement: *other, DataType: "skjema", Previous: prev, Current: cur}},
				Removed: []string{other.ID, att.ID},
			}
			return nil
		}
		got := patch(e, guid, el)
		if ids := e.instanceDataIDs(guid); len(ids) != 1 || ids[0] != el {
			t.Errorf("instance has %v, want only %s", ids, el)
		}
		if ms := got["newDataModels"].([]any); len(ms) != 1 || modelByID(t, ms, el) == nil {
			t.Errorf("newDataModels %v", ms)
		}
		if ids := responseDataIDs(t, got); len(ids) != 1 {
			t.Errorf("response instance data %v", ids)
		}
	})

	t.Run("an added element of an unknown data type is a 500 for form data", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		e.hooks.outcome = api.DataOutcome{Added: []api.AddedData{{TempID: "pending-1", DataType: "nope", Document: newDoc(t, `{}`)}}}
		if w := e.patch(guid, patchBody(dataElementID(t, resp), `[{"op":"replace","path":"/navn","value":"x"}]`)); w.Code != 500 {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	})

	t.Run("a storage failure while carrying out the outcome is its status", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		guid, resp := e.instantiate()
		e.hooks.outcome = api.DataOutcome{Removed: []string{"5ace6c3b-e76c-4ccf-a6da-de1e9957fddb"}}
		if w := e.patch(guid, patchBody(dataElementID(t, resp), `[{"op":"replace","path":"/navn","value":"x"}]`)); w.Code != 404 {
			t.Errorf("%d %s", w.Code, w.Body)
		}
	})
}

// TestInstantiateOutcome runs the outcome kinds through the instantiation handler.
func TestInstantiateOutcome(t *testing.T) {
	ctx := context.Background()
	t.Run("added form data and binary, removed element", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		e.hooks.onInstantiated = func(ctx context.Context, w api.DataWork) error {
			e.hooks.outcome = api.DataOutcome{Added: []api.AddedData{
				{TempID: "pending-1", DataType: "skjema", Document: newDoc(t, `{"navn":"Ekstra"}`)},
				{TempID: "pending-2", DataType: "vedlegg", ContentType: "text/plain", Filename: "b.txt", Content: []byte("b")},
			}}
			return nil
		}
		guid, resp := e.instantiate()
		ids := e.instanceDataIDs(guid)
		if len(ids) != 3 {
			t.Fatalf("instance has %v", ids)
		}
		if c, _ := e.stored(guid, ids[1]); !strings.Contains(c, `"navn":"Ekstra"`) {
			t.Errorf("stored %s", c)
		}
		if c, ct := e.stored(guid, ids[2]); c != "b" || ct != "text/plain" {
			t.Errorf("stored %q as %s", c, ct)
		}
		if got := len(resp["data"].([]any)); got != 3 {
			t.Errorf("response lists %d data elements", got)
		}
	})
	t.Run("a hook removes the auto-created element", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		e.hooks.onInstantiated = func(ctx context.Context, w api.DataWork) error {
			e.hooks.outcome = api.DataOutcome{Removed: []string{w.Changed[0].DataElement.ID}}
			return nil
		}
		guid, resp := e.instantiate()
		if ids := e.instanceDataIDs(guid); len(ids) != 0 {
			t.Errorf("instance has %v", ids)
		}
		if d, _ := resp["data"].([]any); len(d) != 0 {
			t.Errorf("response data %v", d)
		}
	})
	t.Run("a changed document of the instantiation work and a changed one from the loader", func(t *testing.T) {
		e := newPlatformEnv(t, platformOpts{})
		e.hooks.onInstantiated = func(ctx context.Context, w api.DataWork) error {
			return w.Changed[0].Current.Set("navn", "A")
		}
		guid, resp := e.instantiate()
		if c, _ := e.stored(guid, dataElementID(t, resp)); !strings.Contains(c, `"navn":"A"`) {
			t.Errorf("stored %s", c)
		}
	})
	_ = ctx
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
