package docrules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// STE limits, from ASD-STE100 (Simplified Technical English) writing rules
// that can be checked without its licensed dictionary.
const (
	STEProcedureWords   = 20   // rule: procedural sentences are at most 20 words
	STEDescriptiveWords = 25   // rule: descriptive sentences are at most 25 words
	STEParagraphMax     = 6    // rule: a paragraph has at most 6 sentences
	STEMinScore         = 0.80 // share of sentences that must comply
)

// Sentence is one prose sentence and the STE rules it breaks.
type Sentence struct {
	Line       int
	Text       string
	Procedural bool
	Words      int
	Problems   []string
}

var (
	codeSpanRe   = regexp.MustCompile("`[^`]*`")
	linkRe       = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	autolinkRe   = regexp.MustCompile(`<https?://[^>]+>`)
	emphasisRe   = regexp.MustCompile(`\*\*|__|\*`)
	numberedRe   = regexp.MustCompile(`^\d+\.\s+`)
	bulletRe     = regexp.MustCompile(`^[-*+]\s+`)
	sentenceEnd  = regexp.MustCompile(`[.!?](\s+|$)`)
	passiveRe    = regexp.MustCompile(`(?i)\b(is|are|was|were|be|been|being)\s+(\w+ly\s+)?(\w+ed|built|chosen|done|driven|found|given|held|hidden|kept|known|left|made|read|run|seen|sent|set|shown|split|taken|told|written)\b`)
	notPassiveRe = regexp.MustCompile(`(?i)\b(is|are|was|were|be|been)\s+(need|used to|based|supposed|able)\b`)
)

// Sentences extracts prose sentences from d, skipping frontmatter, code,
// tables, headings and HTML comments, and joining wrapped lines.
func Sentences(d *markdown.Doc) []Sentence {
	var out []Sentence
	var para []string
	paraLine, procedural := 0, false

	flush := func() {
		if len(para) == 0 {
			return
		}
		text := strings.Join(para, " ")
		var ss []Sentence
		for _, s := range splitSentences(text) {
			w := wordCount(s)
			if w == 0 {
				continue
			}
			ss = append(ss, Sentence{Line: paraLine, Text: s, Procedural: procedural, Words: w})
		}
		for i := range ss {
			limit := STEDescriptiveWords
			if ss[i].Procedural {
				limit = STEProcedureWords
			}
			if ss[i].Words > limit {
				ss[i].Problems = append(ss[i].Problems, fmt.Sprintf("%d words (max %d)", ss[i].Words, limit))
			}
			if passiveRe.MatchString(ss[i].Text) && !notPassiveRe.MatchString(ss[i].Text) {
				ss[i].Problems = append(ss[i].Problems, "passive voice")
			}
			if !ss[i].Procedural && i >= STEParagraphMax {
				ss[i].Problems = append(ss[i].Problems, fmt.Sprintf("paragraph over %d sentences", STEParagraphMax))
			}
		}
		out = append(out, ss...)
		para = nil
	}

	start := 0
	if d.Frontmatter != nil {
		for i := 1; i < len(d.Lines); i++ {
			if d.Lines[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	inFence, inComment := false, false
	for i := start; i < len(d.Lines); i++ {
		raw := d.Lines[i]
		t := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			flush()
			inFence = !inFence
			continue
		case inFence:
			continue
		case inComment:
			if strings.Contains(t, "-->") {
				inComment = false
			}
			continue
		case strings.HasPrefix(t, "<!--"):
			flush()
			inComment = !strings.Contains(t, "-->")
			continue
		case t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|"):
			flush()
			continue
		}
		item := numberedRe.MatchString(t) || bulletRe.MatchString(t)
		if item {
			flush()
			procedural = numberedRe.MatchString(t)
			t = bulletRe.ReplaceAllString(numberedRe.ReplaceAllString(t, ""), "")
		} else if len(para) == 0 {
			procedural = false
		}
		if len(para) == 0 {
			paraLine = i + 1
		}
		para = append(para, strings.TrimPrefix(t, "> "))
	}
	flush()
	return out
}

func splitSentences(text string) []string {
	var out []string
	last := 0
	for _, m := range sentenceEnd.FindAllStringIndex(text, -1) {
		s := strings.TrimSpace(text[last:m[1]])
		if isAbbreviationEnd(s) {
			continue
		}
		out = append(out, s)
		last = m[1]
	}
	if rest := strings.TrimSpace(text[last:]); rest != "" {
		out = append(out, rest)
	}
	return out
}

// isAbbreviationEnd keeps "e.g." and "i.e." from ending a sentence.
func isAbbreviationEnd(s string) bool {
	l := strings.ToLower(s)
	return strings.HasSuffix(l, "e.g.") || strings.HasSuffix(l, "i.e.")
}

func wordCount(s string) int {
	s = codeSpanRe.ReplaceAllString(s, "code")
	s = autolinkRe.ReplaceAllString(s, "link")
	s = linkRe.ReplaceAllString(s, "$1")
	s = emphasisRe.ReplaceAllString(s, "")
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.IndexFunc(f, func(r rune) bool { return r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }) >= 0 {
			n++
		}
	}
	return n
}

// STEScore is the share of sentences in d that break no checked STE rule;
// a document without prose scores 1.
func STEScore(ss []Sentence) float64 {
	if len(ss) == 0 {
		return 1
	}
	ok := 0
	for _, s := range ss {
		if len(s.Problems) == 0 {
			ok++
		}
	}
	return float64(ok) / float64(len(ss))
}

// CheckSTE fails a document whose STE score is below STEMinScore and points
// at the sentences to rewrite first.
func CheckSTE(d *markdown.Doc) []cli.Finding {
	ss := Sentences(d)
	score := STEScore(ss)
	if score >= STEMinScore {
		return nil
	}
	var bad []Sentence
	for _, s := range ss {
		if len(s.Problems) > 0 {
			bad = append(bad, s)
		}
	}
	// Rewriting this many sentences brings the document to the threshold.
	need := len(bad) - allowedBad(len(ss))
	out := []cli.Finding{{File: d.Path,
		Problem: fmt.Sprintf("ASD-STE100 score %.0f%% (%d of %d sentences comply), minimum %.0f%%",
			score*100, len(ss)-len(bad), len(ss), STEMinScore*100),
		Fix: fmt.Sprintf("rewrite at least %d sentence(s): short, active, one idea each; the first are listed below", need)}}
	for i, s := range bad {
		if i == 3 {
			break
		}
		out = append(out, cli.Finding{File: d.Path, Line: s.Line,
			Problem: "STE: " + strings.Join(s.Problems, ", ") + ": \"" + abbreviate(s.Text, 60) + "\"",
			Fix:     "split it, or name who does what"})
	}
	return out
}

// allowedBad is how many of n sentences may break a rule while the score
// stays at STEMinScore. The epsilon absorbs float error in 1-STEMinScore.
func allowedBad(n int) int {
	return int(float64(n)*(1-STEMinScore) + 1e-9)
}

func abbreviate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
