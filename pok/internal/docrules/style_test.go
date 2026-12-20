package docrules

import (
	"strings"
	"testing"

	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

func testStyleConfig() StyleConfig {
	return StyleConfig{
		MaxSentenceLength:                      map[string]int{"procedure": 20, "description": 25},
		MaxParagraphLength:                     6,
		BannedWords:                            map[string]string{"utilize": "use"},
		PassiveVoiceLimit:                      0,
		OneInstructionPerSentenceForProcedures: true,
		DocTypeMap:                             map[string]string{"**/*.md": "description", "**/workflows/**": "procedure"},
	}
}

func TestStyleMutationFindings(t *testing.T) {
	c := testStyleConfig()
	if got := styleDocType("workflows/test.md", c); got != "procedure" {
		t.Fatalf("procedure path mapped to %q", got)
	}
	long := strings.Repeat("word ", 40)
	src := "# Test\n\n" + long + " end.\n\nUtilize the tool.\n\nThe file is written by the tool.\n\n## Steps\n\n1. Run tests and check the output.\n"
	d := markdown.Parse("workflows/test.md", []byte(src))
	fs := checkStyleDoc(d, c)
	got := strings.Join([]string{}, "")
	for _, f := range fs {
		got += f.Problem + "\n"
	}
	for _, rule := range []string{"sentence_length", "banned_word", "passive_voice", "one_instruction"} {
		if !strings.Contains(got, rule) {
			t.Errorf("missing %s finding: %v", rule, got)
		}
	}
}

func TestStyleMutationSkipsQuotesAndCode(t *testing.T) {
	c := testStyleConfig()
	src := "# Test\n\n> Utilize the tool and the file is written.\n\n```sh\nutilize\n```\n\nRun `utilize the tool and the file is written` now.\n"
	d := markdown.Parse("test.md", []byte(src))
	fs := checkStyleDoc(d, c)
	if len(fs) != 0 {
		t.Fatalf("quote, code block or inline code reported: %+v", fs)
	}
}

func TestStyleExemptAndHTML(t *testing.T) {
	c := testStyleConfig()
	src := "# Test\n\n<!-- ste:exempt -->\nUtilize the tool.\n<!-- ste:end -->\n\n<blockquote>Utilize the tool.</blockquote>\n<p>Run the tool.</p>\n"
	d := markdown.Parse("test.html", []byte(src))
	fs := checkStyleDoc(d, c)
	if len(fs) != 0 {
		t.Fatalf("exempt or quoted HTML reported: %+v", fs)
	}
}
