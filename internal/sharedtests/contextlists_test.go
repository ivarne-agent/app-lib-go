package sharedtests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"altinn.studio/app-lib-go/internal/layout"
)

// contextSpecNode is a context in the test spec: {component, currentLayout, rowIndices, children}.
type contextSpecNode struct {
	Component     string            `json:"component"`
	CurrentLayout string            `json:"currentLayout"`
	RowIndices    []int             `json:"rowIndices"`
	Children      []contextSpecNode `json:"children"`
}

type contextListFile struct {
	scenario
	Name     string            `json:"name"`
	Expected []contextSpecNode `json:"expectedContexts"`
}

// specFromContext converts a context as ComponentContextForTestSpec.FromContext does: the synthetic row
// contexts of repeating groups are replaced by their children.
func specFromContext(c *layout.Context) (contextSpecNode, error) {
	comp := c.Component()
	if comp == nil {
		return contextSpecNode{}, fmt.Errorf("context without component")
	}
	node := contextSpecNode{Component: comp.ID(), CurrentLayout: comp.PageID(), RowIndices: c.RowIndices()}
	for _, child := range c.Children() {
		if cc := child.Component(); cc != nil && cc.IsRow() {
			for _, grand := range child.Children() {
				n, err := specFromContext(grand)
				if err != nil {
					return node, err
				}
				node.Children = append(node.Children, n)
			}
			continue
		}
		n, err := specFromContext(child)
		if err != nil {
			return node, err
		}
		node.Children = append(node.Children, n)
	}
	return node, nil
}

// diffContext compares two contexts strictly in order. An absent and an empty rowIndices or children are equal.
func diffContext(path string, got, want contextSpecNode) string {
	if got.Component != want.Component {
		return fmt.Sprintf("%s: component %q, want %q", path, got.Component, want.Component)
	}
	path += "/" + want.Component
	if got.CurrentLayout != want.CurrentLayout {
		return fmt.Sprintf("%s: currentLayout %q, want %q", path, got.CurrentLayout, want.CurrentLayout)
	}
	if len(got.RowIndices) != len(want.RowIndices) {
		return fmt.Sprintf("%s: rowIndices %v, want %v", path, got.RowIndices, want.RowIndices)
	}
	for i := range got.RowIndices {
		if got.RowIndices[i] != want.RowIndices[i] {
			return fmt.Sprintf("%s: rowIndices %v, want %v", path, got.RowIndices, want.RowIndices)
		}
	}
	return diffContexts(path, got.Children, want.Children)
}

func diffContexts(path string, got, want []contextSpecNode) string {
	for i := 0; i < len(got) && i < len(want); i++ {
		if d := diffContext(fmt.Sprintf("%s[%d]", path, i), got[i], want[i]); d != "" {
			return d
		}
	}
	if len(got) != len(want) {
		return fmt.Sprintf("%s: %d contexts, want %d", path, len(got), len(want))
	}
	return ""
}

// TestSharedContextLists runs context-lists/<group>/*.json, as TestContextList does in .NET.
func TestSharedContextLists(t *testing.T) {
	st := newStats()
	defer st.log(t, "context-lists")

	root := filepath.Join(evaluationDir, "context-lists")
	groups := subDirs(t, root)
	if len(groups) == 0 {
		t.Fatalf("no context-list folders in %s", root)
	}
	for _, group := range groups {
		files := jsonFiles(t, filepath.Join(root, group))
		if len(files) == 0 {
			t.Errorf("context-list folder %q has no test files", group)
		}
		for _, name := range files {
			rel := "context-lists/" + group + "/" + name
			path := filepath.Join(root, group, name)
			disabled, err := isDisabledForBackend(path)
			if err != nil {
				t.Error(err)
				continue
			}
			if disabled {
				st.skippedFile(group, "disabled", 1)
				continue
			}
			if skipFiles[rel] != "" {
				st.skippedFile(group, "map", 1)
				continue
			}
			st.file(group)
			t.Run(rel, func(t *testing.T) {
				defer st.caseDone(group, t)
				runContextListFile(t, path)
			})
		}
	}
}

func runContextListFile(t *testing.T, path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f contextListFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("load: %v", err)
	}
	if f.Expected == nil {
		t.Fatal("file has no expectedContexts")
	}

	got, err := safely(func() ([]contextSpecNode, error) {
		b, err := f.scenario.build(contextNone)
		if err != nil {
			return nil, err
		}
		ctxs, err := b.state.Contexts()
		if err != nil {
			return nil, err
		}
		nodes := make([]contextSpecNode, 0, len(ctxs))
		for _, c := range ctxs {
			n, err := specFromContext(c)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		}
		return nodes, nil
	})
	if err != nil {
		t.Fatalf("contexts: %v", err)
	}
	if d := diffContexts("", got, f.Expected); d != "" {
		t.Error(d)
	}
}
