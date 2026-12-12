package sharedtests

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"
)

// counts is what the summary reports for one folder.
type counts struct {
	files, skippedDisabled, skippedFolder, skippedMap int
	casesRun, casesPassed, casesFailed, casesSkipped  int
}

func (c *counts) add(o counts) {
	c.files += o.files
	c.skippedDisabled += o.skippedDisabled
	c.skippedFolder += o.skippedFolder
	c.skippedMap += o.skippedMap
	c.casesRun += o.casesRun
	c.casesPassed += o.casesPassed
	c.casesFailed += o.casesFailed
	c.casesSkipped += o.casesSkipped
}

// stats collects counts per folder. It is safe for concurrent use.
type stats struct {
	mu      sync.Mutex
	folders map[string]*counts
}

func newStats() *stats { return &stats{folders: map[string]*counts{}} }

func (s *stats) update(folder string, f func(c *counts)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.folders[folder]
	if c == nil {
		c = &counts{}
		s.folders[folder] = c
	}
	f(c)
}

func (s *stats) file(folder string) { s.update(folder, func(c *counts) { c.files++ }) }

// skippedFile counts a file that is not run, with the cases it holds.
func (s *stats) skippedFile(folder, reason string, cases int) {
	s.update(folder, func(c *counts) {
		c.files++
		switch reason {
		case "disabled":
			c.skippedDisabled++
		case "folder":
			c.skippedFolder++
		default:
			c.skippedMap++
		}
		c.casesSkipped += cases
	})
}

// caseDone records the outcome of a case from inside its subtest.
func (s *stats) caseDone(folder string, t *testing.T) {
	s.update(folder, func(c *counts) {
		switch {
		case t.Skipped():
			c.casesSkipped++
		case t.Failed():
			c.casesRun++
			c.casesFailed++
		default:
			c.casesRun++
			c.casesPassed++
		}
	})
}

// log writes the summary table with t.Logf.
func (s *stats) log(t *testing.T, title string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	names := make([]string, 0, len(s.folders))
	for n := range s.folders {
		names = append(names, n)
	}
	sort.Strings(names)
	width := len("total")
	for _, n := range names {
		width = max(width, len(n))
	}
	var total counts
	var b strings.Builder
	row := func(name string, c counts) {
		fmt.Fprintf(&b, "%-*s %6d %8d %7d %5d %6d %7d %7d %8d\n", width, name,
			c.files, c.skippedDisabled, c.skippedFolder, c.skippedMap,
			c.casesRun, c.casesPassed, c.casesFailed, c.casesSkipped)
	}
	fmt.Fprintf(&b, "%s summary\n", title)
	fmt.Fprintf(&b, "%-*s %6s %8s %7s %5s %6s %7s %7s %8s\n", width, "folder",
		"files", "disabled", "folder", "map", "run", "passed", "failed", "skipped")
	for _, n := range names {
		row(n, *s.folders[n])
		total.add(*s.folders[n])
	}
	row("total", total)
	t.Logf("\n%s", b.String())
}
