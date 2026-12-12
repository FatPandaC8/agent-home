package docrules

import (
	"strings"
	"testing"
)

func TestSentencesSkipsNonProse(t *testing.T) {
	src := "---\nname: x\n---\n# Title\n\nOne sentence here. Two\nwraps here.\n\n" +
		"```sh\nnot prose. at all.\n```\n\n| a | b |\n| --- | --- |\n| c. | d. |\n\n<!-- hidden. -->\n"
	ss := Sentences(doc("a.md", src))
	if len(ss) != 2 {
		t.Fatalf("want 2 sentences, got %d: %+v", len(ss), ss)
	}
	if ss[1].Text != "Two wraps here." || ss[1].Line != 6 {
		t.Errorf("wrapped sentence: got %q at line %d", ss[1].Text, ss[1].Line)
	}
}

func TestSentenceRules(t *testing.T) {
	long := strings.Repeat("word ", 22) + "end."
	cases := []struct {
		name, src, want string
	}{
		{"short active", "The tool checks the file.", ""},
		{"long step", "1. " + long, "words"},
		{"long descriptive ok", long, ""},
		{"too long descriptive", strings.Repeat("word ", 27) + "end.", "words"},
		{"passive", "The file is written by the tool.", "passive"},
		{"not passive", "The file is based on the template.", ""},
		{"code span words do not count", "Run `" + strings.Repeat("a ", 30) + "` now.", ""},
	}
	for _, c := range cases {
		ss := Sentences(doc("a.md", "# T\n\n"+c.src+"\n"))
		if len(ss) != 1 {
			t.Fatalf("%s: want 1 sentence, got %+v", c.name, ss)
		}
		got := strings.Join(ss[0].Problems, ",")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: problems %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParagraphLimit(t *testing.T) {
	para := strings.Repeat("The tool runs. ", STEParagraphMax+1)
	ss := Sentences(doc("a.md", "# T\n\n"+para+"\n"))
	bad := 0
	for _, s := range ss {
		if len(s.Problems) > 0 {
			bad++
		}
	}
	if bad == 0 {
		t.Errorf("paragraph of %d sentences: no finding", len(ss))
	}
}

func TestCheckSTEThreshold(t *testing.T) {
	good := "The tool checks the file.\n\n"
	bad := "The file is written by the tool.\n\n"
	// 8 of 10 comply: exactly at the threshold.
	src := "# T\n\n" + strings.Repeat(good, 8) + strings.Repeat(bad, 2)
	if fs := CheckSTE(doc("a.md", src)); len(fs) != 0 {
		t.Errorf("80%% must pass, got %v", findings(fs))
	}
	// 7 of 10 comply: one rewrite reaches the threshold.
	src = "# T\n\n" + strings.Repeat(good, 7) + strings.Repeat(bad, 3)
	fs := findings(CheckSTE(doc("a.md", src)))
	if len(fs) != 4 || !strings.Contains(fs[0], "70%") || !strings.Contains(fs[0], "at least 1 sentence") {
		t.Errorf("70%%: got %v", fs)
	}
}

func TestAllowedBad(t *testing.T) {
	for n, want := range map[int]int{0: 0, 4: 0, 5: 1, 10: 2, 15: 3, 99: 19} {
		if got := allowedBad(n); got != want {
			t.Errorf("allowedBad(%d) = %d, want %d", n, got, want)
		}
	}
}
