package main

import (
	"strings"
	"testing"
)

func TestRenderDotProjectMaintainers(t *testing.T) {
	out := renderDotProjectMaintainers("org", "proj", []maintainerSection{
		{comment: "core", members: []string{"bob", "alice"}},
		{comment: "sdk-a", members: []string{"Alice", "carol"}},
		{comment: "sdk-b", members: []string{"bob"}},
	})

	if strings.Count(strings.ToLower(out), "- alice") != 1 {
		t.Errorf("expected alice once (case-insensitive dedupe):\n%s", out)
	}
	if !strings.Contains(out, "# sdk-b: all maintainers already listed above") {
		t.Errorf("expected fully-deduped section note:\n%s", out)
	}
	if strings.Index(out, "- alice") > strings.Index(out, "- bob") {
		t.Errorf("expected members sorted within section:\n%s", out)
	}
}
