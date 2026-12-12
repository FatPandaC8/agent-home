package cli

import (
	"bytes"
	"testing"
)

func TestFindingString(t *testing.T) {
	cases := []struct {
		f    Finding
		want string
	}{
		{Finding{File: "a.md", Line: 3, Problem: "broken", Fix: "repair"}, "a.md:3: broken → repair"},
		{Finding{File: "a.md", Problem: "broken"}, "a.md: broken"},
		{Finding{Problem: "missing AGENTS.md", Fix: "create it"}, ".: missing AGENTS.md → create it"},
	}
	for _, c := range cases {
		if got := c.f.String(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestReport(t *testing.T) {
	var buf bytes.Buffer
	if code := Report(&buf, "x", nil); code != ExitOK || buf.String() != "x: ok\n" {
		t.Fatalf("clean report: code=%d out=%q", code, buf.String())
	}
	buf.Reset()
	fs := []Finding{{File: "b", Line: 2, Problem: "p"}, {File: "a", Line: 9, Problem: "q"}}
	if code := Report(&buf, "x", fs); code != ExitFail {
		t.Fatalf("want ExitFail, got %d", code)
	}
	want := "a:9: q\nb:2: p\nx: 2 problems\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}
