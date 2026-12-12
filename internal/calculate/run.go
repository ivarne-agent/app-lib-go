package calculate

import (
	"fmt"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/layout"
)

// rowIDKey is the property that holds the id of a row.
const rowIDKey = "altinnRowId"

// Level is the log level .NET gives an Event.
type Level uint8

const (
	// LevelWarning is a result that could not be written: the field keeps its value.
	LevelWarning Level = iota + 1
	// LevelError is an expression that failed to evaluate, or a list result whose rows cannot be matched; the
	// field keeps its value.
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelWarning:
		return "warning"
	case LevelError:
		return "error"
	}
	return "Level(" + strconv.Itoa(int(l)) + ")"
}

// Event is a problem .NET logs while it calculates, with its message. The calculation goes on.
type Event struct {
	Level Level
	// Field is the field of the calculation, with its row indexes, such as rows[1].total.
	Field string
	// Message is the .NET log message with its arguments filled in.
	Message string
	// Err is the error of an expression that failed to evaluate.
	Err error
}

// String is the message, followed by the error when there is one.
func (e Event) String() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Run runs the calculations on the data element dataElementID of state, in file order, and writes the results
// into its document, which every later calculation then reads. A base field is calculated for each of its
// resolved fields (every row of the lists on its path, as layout.State.ResolvedKeys gives them), in a context
// with the row indexes of the resolved field and the resolved field as the first positional argument (argv 0).
//
// A result is written as .NET writes it, which is also what the frontend does:
//
//   - A scalar, or a list without objects, replaces the field when it can be converted to the type the schema
//     gives the field: a number to a string field as its .NET text, a string holding a number (surrounding
//     spaces ignored, exponent allowed) to a number field, 1, 0, "1", "0", "true" and "false" to a boolean
//     field, a boolean to a string field as "true" or "false"; a number field takes the shortest text that
//     reads back as the same double, an integer field only a whole number. A list is converted item by item.
//     null clears the field, but not an item of a list of numbers or booleans that cannot be null. Without a
//     schema, or where the schema does not constrain the field, the value is written as it is.
//   - An object sets the properties it has, each written by these rules, and leaves the others alone. An
//     altinnRowId that is not a GUID other than the empty one is not written.
//   - A list with an object in it is merged into the rows of the list field: when every row of the result has an
//     altinnRowId each merges into the row with that id, or becomes a new row with it; when none has, each
//     merges into the row at its position, or becomes a new row with a new id. The rows end up in the order of
//     the result, and rows it does not name are removed.
//
// What cannot be written is reported to log, if it is not nil, and leaves the field as it was: an expression
// that fails to evaluate (LevelError), a list result with a row that is not an object, with two rows with the
// same id, or where some rows have an id and some do not (LevelError), and a value that cannot be converted or a
// field the schema does not have (LevelWarning). The error is for form data that cannot be read.
func (c *Config) Run(state *layout.State, dataElementID string, log func(Event)) error {
	doc, err := state.FormData(dataElementID)
	if err != nil {
		return err
	}
	if log == nil {
		log = func(Event) {}
	}
	for _, calc := range c.calcs {
		refs, err := state.ResolvedKeys(layout.DataReference{DataElementID: dataElementID, Field: calc.Field})
		if err != nil {
			return fmt.Errorf("resolving the field %s of a calculation: %w", calc.Field, err)
		}
		for _, ref := range refs {
			ctx := state.NewContext(rowIndices(ref.Field), dataElementID)
			v, err := state.Evaluate(calc.Expression, ctx, []expr.Value{expr.String(ref.Field)})
			if err != nil {
				log(Event{Level: LevelError, Field: ref.Field, Err: err,
					Message: "Error while evaluating calculation for field " + ref.Field})
				continue
			}
			result, err := fromExpr(v)
			if err != nil {
				log(Event{Level: LevelError, Field: ref.Field, Err: err,
					Message: "Error while evaluating calculation for field " + ref.Field})
				continue
			}
			w := writer{doc: doc, field: ref.Field, elementID: dataElementID, log: log}
			w.setResult(ref.Field, result)
		}
	}
	return nil
}

// rowIndices are the row indexes in a resolved field, outermost first (ExpressionHelper.GetRowIndices).
func rowIndices(field string) []int {
	var out []int
	for {
		open := strings.IndexByte(field, '[')
		if open < 0 {
			return out
		}
		end := strings.IndexByte(field[open:], ']')
		if end < 0 {
			return out
		}
		if n, err := strconv.Atoi(field[open+1 : open+end]); err == nil {
			out = append(out, n)
		}
		field = field[open+end+1:]
	}
}

// writer writes the result of one calculation for one resolved field.
type writer struct {
	doc       *formdata.Document
	field     string
	elementID string
	log       func(Event)
}

func (w writer) setResult(path string, v node) {
	switch {
	case v.kind == kObject:
		w.mergeObject(path, v)
	case v.kind == kArray && hasObject(v):
		w.mergeRows(path, v.items)
	default:
		w.setLeaf(path, v)
	}
}

func hasObject(list node) bool {
	for _, it := range list.items {
		if it.kind == kObject {
			return true
		}
	}
	return false
}

func (w writer) mergeObject(path string, obj node) {
	for _, m := range obj.members {
		p := path + "." + m.key
		if m.key == rowIDKey {
			id, ok := resultRowID(m.val)
			if !ok {
				w.setFailed(p)
				continue
			}
			w.setRowID(path, p, id)
			continue
		}
		w.setResult(p, m.val)
	}
}

// setLeaf writes a scalar, or a list without objects, converted to the type of the field.
func (w writer) setLeaf(path string, v node) {
	t, ok := w.typeAt(path)
	if !ok {
		w.setFailed(path)
		return
	}
	text, ok := convert(v, t, strings.HasSuffix(path, "]"))
	if !ok {
		w.setFailed(path)
		return
	}
	if err := w.doc.Set(path, rawJSON(text)); err != nil {
		w.setFailed(path)
	}
}

// setRowID writes the id of a row, the one property of a row that the schema does not have. On anything that is
// not a row it fails, as the .NET model has no such property there.
func (w writer) setRowID(rowPath, path, id string) {
	if !strings.HasSuffix(rowPath, "]") {
		w.setFailed(path)
		return
	}
	row := w.doc.Get(rowPath)
	if row.Err() != nil || !row.IsObject() {
		w.setFailed(path)
		return
	}
	if t, ok := w.typeAt(rowPath); !ok || t != nil && t.Kind() != formdata.KindObject && t.Kind() != formdata.KindAny {
		w.setFailed(path)
		return
	}
	n, err := parseNode(row.JSON())
	if err != nil {
		w.setFailed(path)
		return
	}
	if cur, ok := rowIDOf(n); ok && cur.kind == kString && cur.s == id {
		return
	}
	var b strings.Builder
	b.WriteString(`{"` + rowIDKey + `":"` + id + `"`)
	for _, m := range n.members {
		if m.key == rowIDKey {
			continue
		}
		b.WriteByte(',')
		m.encodeKey(&b)
		m.val.encode(&b)
	}
	b.WriteByte('}')
	if err := w.doc.Set(rowPath, rawJSON(b.String())); err != nil {
		w.setFailed(path)
	}
}

// rowIDOf is the last altinnRowId property of an object, matched by exact name as JsonElement.TryGetProperty does.
func rowIDOf(obj node) (node, bool) {
	var out node
	found := false
	for _, m := range obj.members {
		if m.key == rowIDKey {
			out, found = m.val, true
		}
	}
	return out, found
}

// mergeRows is MergeRows of DataModelFieldCalculator: a list of objects merged into the rows of the list at path.
func (w writer) mergeRows(path string, rows []node) {
	// The result is checked before anything is written.
	ids := make([]string, len(rows)) // "" for a row without a usable id
	seen := map[string]bool{}
	for i, r := range rows {
		if r.kind != kObject {
			w.error(fmt.Sprintf("The calculation for %s gives a list where row %d in %s is %s, not an object",
				w.field, i, path, r.valueKind()))
			return
		}
		if v, ok := rowIDOf(r); ok {
			ids[i], _ = resultRowID(v)
		}
		if ids[i] != "" {
			if seen[ids[i]] {
				w.error(fmt.Sprintf("The calculation for %s gives more than one row in %s the altinnRowId %s",
					w.field, path, ids[i]))
				return
			}
			seen[ids[i]] = true
		}
	}
	if len(seen) > 0 && len(seen) < len(rows) {
		w.error(fmt.Sprintf("The calculation for %s gives a list where some rows in %s have an altinnRowId and some do not. "+
			"Rows are merged by id when all of them have one, and by position when none has.", w.field, path))
		return
	}

	// The field must be a list that can hold objects.
	t, ok := w.typeAt(path)
	if !ok || t != nil && t.Kind() != formdata.KindAny &&
		(t.Kind() != formdata.KindArray || t.Elem() != nil && t.Elem().Kind() != formdata.KindObject && t.Elem().Kind() != formdata.KindAny) {
		w.rowsNotWritten(path)
		return
	}
	list := w.doc.Get(path)
	if list.Err() != nil || list.Exists() && !list.IsNull() && !list.IsArray() {
		w.rowsNotWritten(path)
		return
	}
	count := 0
	if list.IsArray() {
		count = list.Len()
	}
	current := make([]node, count)
	present := make([]bool, count)
	byID := map[string]int{}
	for i := range count {
		row := w.doc.Get(rowPath(path, i))
		if row.IsNull() || !row.Exists() {
			continue
		}
		if !row.IsObject() {
			if !row.IsArray() {
				w.rowsNotWritten(path)
				return
			}
			present[i] = true
			continue
		}
		n, err := parseNode(row.JSON())
		if err != nil {
			w.rowsNotWritten(path)
			return
		}
		current[i], present[i] = n, true
		if v, ok := rowIDOf(n); ok && v.kind == kString {
			if id, ok := parseGUID(v.s); ok {
				if _, dup := byID[id]; !dup {
					byID[id] = i
				}
			}
		}
	}

	// Where each result row comes from: an index of the current rows, or -1 for a new row.
	sources := make([]int, len(rows))
	for i := range rows {
		switch {
		case ids[i] != "":
			if at, ok := byID[ids[i]]; ok {
				sources[i] = at
			} else {
				sources[i] = -1
			}
		case i < count && present[i]:
			sources[i] = i
		default:
			sources[i] = -1
		}
	}
	inPlace := true
	for i, src := range sources {
		inPlace = inPlace && (src == i || src == -1 && (i >= count || !present[i]))
	}

	newRow := func(i int) string {
		id := ids[i]
		if id == "" {
			id = guid.New()
		}
		return `{"` + rowIDKey + `":"` + id + `"}`
	}
	if inPlace {
		// Rows are only added at the end, or replace a null row, so the rows that stay are not touched.
		for i, src := range sources {
			if src != -1 {
				continue
			}
			var err error
			if i >= count {
				_, err = w.doc.AddRow(path, rawJSON(newRow(i)))
			} else {
				err = w.doc.Set(rowPath(path, i), rawJSON(newRow(i)))
			}
			if err != nil {
				// Stop before the rows beyond the result are removed.
				w.rowsNotWritten(path)
				return
			}
		}
		for i := count - 1; i >= len(sources); i-- {
			if err := w.doc.Remove(rowPath(path, i), formdata.DeleteRow); err != nil {
				w.rowsNotWritten(path)
				return
			}
		}
	} else {
		// Rows move, so the list is written again in the new order, with new rows added.
		var b strings.Builder
		b.WriteByte('[')
		for i, src := range sources {
			if i > 0 {
				b.WriteByte(',')
			}
			if src == -1 {
				b.WriteString(newRow(i))
			} else {
				b.Write(w.doc.Get(rowPath(path, src)).JSON())
			}
		}
		b.WriteByte(']')
		if err := w.doc.Set(path, rawJSON(b.String())); err != nil {
			w.rowsNotWritten(path)
			return
		}
	}
	for i, r := range rows {
		w.mergeObject(rowPath(path, i), r)
	}
}

func rowPath(path string, i int) string { return path + "[" + strconv.Itoa(i) + "]" }

// typeAt is the schema type of a path: nil for a document without a schema, and false for a path the schema does
// not have.
func (w writer) typeAt(path string) (*formdata.Type, bool) {
	sc := w.doc.Schema()
	if sc == nil {
		return nil, true
	}
	p, err := formdata.ParseDotted(path)
	if err != nil {
		return nil, false
	}
	t, err := sc.Lookup(p)
	if err != nil {
		return nil, false
	}
	return t, true
}

func (w writer) setFailed(path string) {
	w.log(Event{Level: LevelWarning, Field: w.field, Message: fmt.Sprintf(
		"Could not set calculated value for field %s in data element %s. "+
			"The field does not exist in the data model, or the value could not be converted to its type.", path, w.elementID)})
}

func (w writer) rowsNotWritten(path string) {
	w.log(Event{Level: LevelWarning, Field: w.field, Message: fmt.Sprintf(
		"Could not set calculated value for field %s in data element %s. "+
			"The result is a list of objects, and the rows of the field cannot be set to objects.", path, w.elementID)})
}

func (w writer) error(msg string) {
	w.log(Event{Level: LevelError, Field: w.field, Message: msg})
}

// resultRowID is the row id of a result row: a GUID in the 8-4-4-4-12 form, surrounding white space ignored, that
// is not the empty GUID (Guid.TryParseExact with "D"). It is returned in lower case, as .NET writes a Guid.
func resultRowID(v node) (string, bool) {
	if v.kind != kString {
		return "", false
	}
	s := strings.TrimSpace(v.s)
	if !guid.Valid(s) {
		return "", false
	}
	s = strings.ToLower(s)
	if s == emptyGUID {
		return "", false
	}
	return s, true
}

const emptyGUID = "00000000-0000-0000-0000-000000000000"

// parseGUID reads the row id of a current row as Guid.TryParse does for the forms a Guid is written in: 8-4-4-4-12,
// in braces or parentheses, or 32 digits without hyphens. The empty GUID is not an id.
func parseGUID(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) == 38 && (s[0] == '{' && s[37] == '}' || s[0] == '(' && s[37] == ')') {
		s = s[1:37]
	}
	if len(s) == 32 {
		s = s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
	}
	if !guid.Valid(s) {
		return "", false
	}
	s = strings.ToLower(s)
	return s, s != emptyGUID
}
