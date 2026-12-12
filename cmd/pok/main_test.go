package main

import (
	"bytes"
	"strings"
	"testing"
)

const valid = "../../testdata/knowledge/valid"

func TestRun(t *testing.T) {
	cases := []struct {
		args []string
		code int
		out  string // substring expected in stdout+stderr
	}{
		{nil, 2, "Usage:"},
		{[]string{"help"}, 0, "Usage:"},
		{[]string{"bogus"}, 2, `unknown command "bogus"`},
		{[]string{"check", "bogus"}, 2, `unknown command "check bogus"`},
		{[]string{"version"}, 0, "pok "},
		{[]string{"check", "knowledge", valid}, 0, "knowledge: ok"},
		{[]string{"check", "knowledge", "../../templates/engineering"}, 1, "unfilled template section"},
		{[]string{"check", "knowledge", valid, "extra"}, 2, "flags go before dir"},
		{[]string{"check", "knowledge", "/nonexistent"}, 2, "is not a directory"},
		{[]string{"tasks", valid}, 0, "2 tasks: 0 in-progress, 0 blocked, 1 todo, 1 done"},
		{[]string{"tasks", "--run", valid}, 0, "1 proofs run, 0 regressions"},
		{[]string{"tasks", "--progress-dir", "nope", valid}, 1, "missing tasks file"},
		{[]string{"check", "repo", "../.."}, 0, "repo: ok"},
		{[]string{"check", "repo", valid}, 1, "required path is missing"},
		{[]string{"scan", "../../testdata/scan/go-module"}, 0, "test          go test (go.mod)"},
		{[]string{"scan", "--json", "../../testdata/scan/go-module"}, 0, `"category": "lint"`},
		{[]string{"adopt", "--dry-run", "../../testdata/scan/go-module"}, 0, "would create  enforcement/adapters/go.md"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		code := run(c.args, &out, &out)
		if code != c.code || !strings.Contains(out.String(), c.out) {
			t.Errorf("pok %v: code=%d (want %d), output:\n%s\nwant substring %q", c.args, code, c.code, out.String(), c.out)
		}
	}
}
