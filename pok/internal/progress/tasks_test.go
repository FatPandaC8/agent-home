package progress

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseValid(t *testing.T) {
	raw := `{"tasks": [
  {"id": "a", "goal": "g", "acceptance": ["x"], "verify": "true", "status": "done"},
  {"id": "b", "goal": "g", "acceptance": ["x"], "status": "blocked", "notes": "waiting on API key"}
]}`
	f, fs := Parse("tasks.json", []byte(raw))
	if len(fs) != 0 || f == nil || len(f.Tasks) != 2 {
		t.Fatalf("unexpected: %v %v", f, fs)
	}
}

func TestParseInvalid(t *testing.T) {
	cases := map[string]string{
		`{"tasks": [`: "invalid tasks file",
		`{}`:          `missing "tasks" array`,
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": ["x"], "status": "todo", "owner": "me"}]}`:                                                   "unknown field",
		`{"tasks": [{"id": "Bad_ID", "goal": "g", "acceptance": ["x"], "status": "todo"}]}`:                                                             "kebab-case",
		`{"tasks": [{"id": "a", "goal": "", "acceptance": ["x"], "status": "todo"}]}`:                                                                   "missing goal",
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": [], "status": "todo"}]}`:                                                                     "no acceptance",
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": ["x"], "status": "finished"}]}`:                                                              "invalid status",
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": ["x"], "status": "done"}]}`:                                                                  "done without a verify",
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": ["x"], "status": "blocked"}]}`:                                                               "blocked without notes",
		`{"tasks": [{"id": "a", "goal": "g", "acceptance": ["x"], "status": "todo"}, {"id": "a", "goal": "g", "acceptance": ["x"], "status": "todo"}]}`: "duplicate id",
	}
	for raw, want := range cases {
		_, fs := Parse("tasks.json", []byte(raw))
		if len(fs) != 1 || !strings.Contains(fs[0].Problem, want) {
			t.Errorf("%s: got %v, want one finding containing %q", raw, fs, want)
		}
	}
}

func TestFindingLine(t *testing.T) {
	raw := "{\n  \"tasks\": [\n    {\"id\": \"ok\", \"goal\": \"g\", \"acceptance\": [\"x\"], \"status\": \"todo\"},\n    {\"id\": \"bad\", \"goal\": \"g\", \"acceptance\": [\"x\"], \"status\": \"nope\"}\n  ]\n}"
	_, fs := Parse("tasks.json", []byte(raw))
	if len(fs) != 1 || fs[0].Line != 4 {
		t.Fatalf("want one finding on line 4, got %v", fs)
	}
}

func TestRunAndReport(t *testing.T) {
	f := &File{Tasks: []Task{
		{ID: "ok", Status: Done, Verify: "true"},
		{ID: "regressed", Status: Done, Verify: "echo boom; false"},
		{ID: "wip", Status: InProgress, Verify: "false"},
		{ID: "ready", Status: InProgress, Verify: "true"},
		{ID: "slow", Status: Todo, Verify: "sleep 5"},
		{ID: "unproven", Status: Todo},
	}}
	rs := Run(t.TempDir(), f, 200*time.Millisecond)
	if len(rs) != 5 {
		t.Fatalf("want 5 results, got %d", len(rs))
	}
	var buf bytes.Buffer
	if code := ReportRun(&buf, rs); code != 1 {
		t.Errorf("want exit 1, got %d", code)
	}
	out := buf.String()
	for _, want := range []string{"PASS  ok\n", "FAIL  regressed", "      boom", "OPEN  wip", "confirm acceptance and mark done", "timed out", "5 proofs run, 1 regressions"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestSummary(t *testing.T) {
	var buf bytes.Buffer
	Summary(&buf, &File{Tasks: []Task{
		{ID: "d", Status: Done, Goal: "done thing"},
		{ID: "w", Status: InProgress, Goal: "current thing"},
	}})
	out := buf.String()
	if strings.Index(out, "current thing") > strings.Index(out, "done thing") {
		t.Errorf("in-progress should be listed first:\n%s", out)
	}
	if !strings.Contains(out, "2 tasks: 1 in-progress, 0 blocked, 0 todo, 1 done") {
		t.Errorf("bad summary:\n%s", out)
	}
}
