package docrules

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
	"go.yaml.in/yaml/v3"
)

// StyleConfig defines this project's small, own writing rules.
type StyleConfig struct {
	MaxSentenceLength                      map[string]int    `yaml:"max_sentence_length"`
	MaxParagraphLength                     int               `yaml:"max_paragraph_length"`
	BannedWords                            map[string]string `yaml:"banned_words"`
	AllowedTechnicalTerms                  []string          `yaml:"allowed_technical_terms"`
	PassiveVoiceLimit                      int               `yaml:"passive_voice_limit"`
	OneInstructionPerSentenceForProcedures bool              `yaml:"one_instruction_per_sentence_for_procedures"`
	DocTypeMap                             map[string]string `yaml:"doc_type_map"`
	FailRules                              []string          `yaml:"fail_rules"`
}

type StyleBaseline struct {
	Violations map[string]map[string]int `yaml:"violations"`
}

type styleFinding struct {
	finding cli.Finding
	words   int
}

var stylePassiveRe = regexp.MustCompile(`(?i)\b(is|are|was|were|be|been|being)\s+(?:\w+ly\s+)?(?:\w+ed|built|chosen|done|driven|found|given|held|hidden|kept|known|left|made|read|run|seen|sent|set|shown|split|taken|told|written)\b`)
var styleNumberRe = regexp.MustCompile(`^\d+[.)]\s+`)
var styleBulletRe = regexp.MustCompile(`^[-*+]\s+`)

func LoadStyleConfig(root string) (StyleConfig, error) {
	var c StyleConfig
	raw, err := os.ReadFile(filepath.Join(root, "style", "ste.yaml"))
	if err != nil {
		return c, err
	}
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	return c, nil
}

func LoadStyleBaseline(root string) (StyleBaseline, error) {
	var b StyleBaseline
	raw, err := os.ReadFile(filepath.Join(root, "style", "ste-baseline.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return StyleBaseline{Violations: map[string]map[string]int{}}, nil
		}
		return b, err
	}
	if err := yaml.Unmarshal(raw, &b); err != nil {
		return b, err
	}
	if b.Violations == nil {
		b.Violations = map[string]map[string]int{}
	}
	return b, nil
}

func UpdateStyleBaseline(root string) error {
	c, err := LoadStyleConfig(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	b := StyleBaseline{Violations: map[string]map[string]int{}}
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.Contains(filepath.ToSlash(path), "/.git/") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".html" && ext != ".htm" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		d := markdown.Parse(filepath.ToSlash(rel), raw)
		fs := checkStyleDoc(d, c)
		for _, f := range fs {
			rule := styleRuleName(f.Problem)
			if b.Violations[filepath.ToSlash(rel)] == nil {
				b.Violations[filepath.ToSlash(rel)] = map[string]int{}
			}
			b.Violations[filepath.ToSlash(rel)][rule]++
		}
		return nil
	})
	if err != nil {
		return err
	}
	raw, err := yaml.Marshal(&b)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, "style"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "style", "ste-baseline.yaml"), raw, 0o644)
}

func styleRuleName(problem string) string {
	if i := strings.Index(problem, "]"); i > 0 && strings.HasPrefix(problem, "[") {
		return problem[1:i]
	}
	for _, rule := range []string{"paragraph_length", "sentence_length", "banned_word", "passive_voice", "one_instruction"} {
		if strings.HasPrefix(problem, rule+":") {
			return rule
		}
	}
	return "style"
}

// CheckStyle checks Markdown and the visible text of HTML.
func CheckStyle(root string, paths []string) ([]cli.Finding, error) {
	c, err := LoadStyleConfig(root)
	if err != nil {
		return nil, err
	}
	b, err := LoadStyleBaseline(root)
	if err != nil {
		return nil, err
	}
	failSet := map[string]bool{}
	for _, r := range c.FailRules {
		failSet[r] = true
	}
	var out []styleFinding
	seen := map[string]bool{}
	for _, p := range paths {
		full := p
		if !filepath.IsAbs(full) {
			full = filepath.Join(root, p)
		}
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		if info.IsDir() {
			_ = filepath.Walk(full, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(root, path)
				if styleDocFile(path) {
					addStyleFile(root, filepath.ToSlash(rel), c, b, failSet, seen, &out)
				}
				return nil
			})
		} else if styleDocFile(full) {
			rel, _ := filepath.Rel(root, full)
			addStyleFile(root, filepath.ToSlash(rel), c, b, failSet, seen, &out)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].words != out[j].words {
			return out[i].words < out[j].words
		}
		if out[i].finding.File != out[j].finding.File {
			return out[i].finding.File < out[j].finding.File
		}
		return out[i].finding.Line < out[j].finding.Line
	})
	if len(out) > 50 {
		out = out[:50]
	}
	fs := make([]cli.Finding, 0, len(out))
	logWarnings := make([]map[string]any, 0)
	for _, sf := range out {
		text := sf.finding.Problem
		if len([]rune(text)) > 240 {
			text = string([]rune(text)[:237]) + "..."
		}
		sf.finding.Problem = text
		fs = append(fs, sf.finding)
		if strings.Contains(text, "[WARN]") {
			logWarnings = append(logWarnings, map[string]any{
				"file": sf.finding.File, "line": sf.finding.Line,
				"rule": styleRuleName(text),
			})
		}
	}
	if len(logWarnings) > 0 {
		appendStyleWarnings(root, logWarnings)
	}
	return fs, nil
}

func appendStyleWarnings(root string, warnings []map[string]any) {
	p := filepath.Join(root, "progress", "style-warnings.jsonl")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	for _, w := range warnings {
		raw, _ := json.Marshal(w)
		_, _ = f.Write(append(raw, '\n'))
	}
}

func styleDocFile(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".html", ".htm":
		return true
	default:
		return false
	}
}

func addStyleFile(root, rel string, c StyleConfig, b StyleBaseline, failSet map[string]bool, seen map[string]bool, out *[]styleFinding) {
	if seen[rel] {
		return
	}
	seen[rel] = true
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return
	}
	d := markdown.Parse(rel, raw)
	fs := checkStyleDoc(d, c)
	countSeen := map[string]int{}
	for _, f := range fs {
		rule := styleRuleName(f.Problem)
		countSeen[rule]++
		// Baseline suppresses the existing count. A later finding is new.
		if countSeen[rule] <= b.Violations[rel][rule] {
			continue
		}
		severity := "WARN"
		if failSet[rule] {
			severity = "FAIL"
		}
		f.Problem = "[" + rule + "] [" + severity + "] " + f.Problem
		// The regular check reports WARN too. The verify exit sees promoted FAILs.
		if severity == "WARN" {
			fix := f.Fix
			*out = append(*out, styleFinding{finding: cli.Finding{File: f.File, Line: f.Line, Problem: f.Problem, Fix: fix}, words: styleWords(f.Problem)})
			continue
		}
		*out = append(*out, styleFinding{finding: f, words: styleWords(f.Problem)})
	}
}

func styleWords(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if unicode.IsLetter(rune(f[0])) || unicode.IsDigit(rune(f[0])) {
			n++
		}
	}
	return n
}

func checkStyleDoc(d *markdown.Doc, c StyleConfig) []cli.Finding {
	docType := styleDocType(d.Path, c)
	exempt := false
	var out []cli.Finding
	inFence := false
	inComment := false
	inBlockQuote := false
	inHTMLSkip := false
	paragraphSentences := 0
	passiveCount := 0
	var paragraph []string
	paragraphLine := 0
	flush := func() {
		if len(paragraph) == 0 {
			return
		}
		text := strings.Join(paragraph, " ")
		for _, s := range styleSplitSentences(text) {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			words := styleWordCount(s)
			paragraphSentences++
			if paragraphSentences > c.MaxParagraphLength && c.MaxParagraphLength > 0 {
				out = append(out, cli.Finding{File: d.Path, Line: paragraphLine,
					Problem: "paragraph_length: paragraph has more than " + fmt.Sprint(c.MaxParagraphLength) + " sentences",
					Fix:     "split the paragraph"})
			}
			limit := c.MaxSentenceLength["description"]
			if docType == "procedure" {
				limit = c.MaxSentenceLength["procedure"]
			}
			if words > limit && limit > 0 {
				out = append(out, cli.Finding{File: d.Path, Line: paragraphLine,
					Problem: fmt.Sprintf("sentence_length: %d words (max %d)", words, limit),
					Fix:     "shorten or split the sentence"})
			}
			for _, term := range c.AllowedTechnicalTerms {
				s = strings.ReplaceAll(s, term, strings.Repeat(" ", len(term)))
			}
			for word, replacement := range c.BannedWords {
				re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(word) + `\b`)
				if re.MatchString(s) {
					out = append(out, cli.Finding{File: d.Path, Line: paragraphLine,
						Problem: fmt.Sprintf("banned_word: %q; use %q", word, replacement),
						Fix:     "replace the banned word"})
				}
			}
			if stylePassiveRe.MatchString(s) {
				passiveCount++
				if passiveCount > c.PassiveVoiceLimit {
					out = append(out, cli.Finding{File: d.Path, Line: paragraphLine,
						Problem: "passive_voice: sentence uses passive voice",
						Fix:     "name the person or tool that does the action"})
				}
			}
			if c.OneInstructionPerSentenceForProcedures && docType == "procedure" && styleNumberRe.MatchString(strings.TrimSpace(s)) {
				if regexp.MustCompile(`(?i)\b(and|then|before|after)\b|[;,]`).MatchString(s) {
					out = append(out, cli.Finding{File: d.Path, Line: paragraphLine,
						Problem: "one_instruction: step has more than one action",
						Fix:     "use one action in each numbered step"})
				}
			}
		}
		paragraph = nil
		paragraphSentences = 0
	}

	for i, raw := range d.Lines {
		lineNo := i + 1
		t := strings.TrimSpace(raw)
		if strings.Contains(t, "<!-- ste:exempt -->") {
			exempt = true
			continue
		}
		if strings.Contains(t, "<!-- ste:end -->") {
			exempt = false
			continue
		}
		if strings.Contains(t, "<!-- ste:doc-type:procedure -->") {
			docType = "procedure"
			continue
		}
		if strings.Contains(t, "<!-- ste:doc-type:description -->") {
			docType = "description"
			continue
		}
		if exempt {
			continue
		}
		if strings.HasPrefix(t, "<!--") {
			inComment = !strings.Contains(t, "-->")
			continue
		}
		if inComment {
			if strings.Contains(t, "-->") {
				inComment = false
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			flush()
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(t, "> ") {
			flush()
			continue
		}
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") {
			flush()
			continue
		}
		if strings.EqualFold(filepath.Ext(d.Path), ".html") || strings.EqualFold(filepath.Ext(d.Path), ".htm") {
			if strings.Contains(strings.ToLower(t), "<blockquote") {
				inBlockQuote = true
			}
			if strings.Contains(strings.ToLower(t), "</blockquote>") {
				inBlockQuote = false
				continue
			}
			if inBlockQuote {
				continue
			}
			if regexp.MustCompile(`(?i)<(pre|code|script|style)\b`).MatchString(t) {
				inHTMLSkip = true
				continue
			}
			if regexp.MustCompile(`(?i)</(pre|code|script|style)>`).MatchString(t) {
				inHTMLSkip = false
				continue
			}
			if inHTMLSkip {
				continue
			}
			t = regexp.MustCompile(`(?s)<[^>]+>`).ReplaceAllString(t, " ")
			t = html.UnescapeString(t)
			if strings.TrimSpace(t) == "" {
				continue
			}
		}
		if strings.Contains(t, "`") {
			t = regexp.MustCompile("`[^`]*`").ReplaceAllString(t, "")
			if strings.TrimSpace(t) == "" {
				continue
			}
		}
		if strings.Contains(t, "](") {
			t = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(t, "$1")
		}
		if regexp.MustCompile(`(?:^|[\s(` + "`" + `])(?:[A-Za-z0-9_.~-]+/)+[A-Za-z0-9_.~/-]+`).MatchString(t) {
			continue
		}
		numbered := styleNumberRe.MatchString(t)
		if numbered {
			flush()
			t = styleNumberRe.ReplaceAllString(t, "")
			t = "1. " + t
		} else if styleBulletRe.MatchString(t) {
			flush()
			t = styleBulletRe.ReplaceAllString(t, "")
		}
		if len(paragraph) == 0 {
			paragraphLine = lineNo
		}
		paragraph = append(paragraph, t)
	}
	flush()
	return out
}

func styleDocType(path string, c StyleConfig) string {
	p := filepath.ToSlash(path)
	patterns := make([]string, 0, len(c.DocTypeMap))
	for pattern := range c.DocTypeMap {
		patterns = append(patterns, pattern)
	}
	sort.Slice(patterns, func(i, j int) bool {
		return len(patterns[i]) > len(patterns[j])
	})
	for _, pattern := range patterns {
		if styleGlobMatch(pattern, p) {
			return c.DocTypeMap[pattern]
		}
	}
	return "description"
}

func styleGlobMatch(pattern, path string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	if strings.HasPrefix(pattern, "**/") {
		prefix := regexp.QuoteMeta(strings.TrimPrefix(pattern, "**/"))
		re := "^(?:.*/)?"
		re += strings.ReplaceAll(prefix, `\*\*`, `.*`)
		re = strings.ReplaceAll(re, `\*`, `[^/]*`)
		return regexp.MustCompile(re + "$").MatchString(path)
	}
	re := regexp.QuoteMeta(pattern)
	re = strings.ReplaceAll(re, `\*\*`, `.*`)
	re = strings.ReplaceAll(re, `\*`, `[^/]*`)
	re = "^" + re + "$"
	ok, _ := regexp.MatchString(re, path)
	return ok
}

func styleSplitSentences(text string) []string {
	var out []string
	last := 0
	re := regexp.MustCompile(`[.!?](?:\s+|$)`)
	for _, m := range re.FindAllStringIndex(text, -1) {
		dotPos := m[0]
		if dotPos > 0 && unicode.IsDigit(rune(text[dotPos-1])) {
			continue
		}
		s := strings.TrimSpace(text[last:m[1]])
		out = append(out, s)
		last = m[1]
	}
	if rest := strings.TrimSpace(text[last:]); rest != "" {
		out = append(out, rest)
	}
	return out
}

func styleWordCount(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		trimmed := strings.TrimFunc(f, func(r rune) bool {
			return unicode.IsPunct(r)
		})
		if trimmed != "" {
			n++
		}
	}
	return n
}
