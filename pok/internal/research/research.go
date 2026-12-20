// Package research adds sources and verifies traceability for research projects.
package research

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

type Ledger struct {
	Sources []Source `yaml:"sources"`
}

type Source struct {
	ID          string `yaml:"id"`
	URL         string `yaml:"url"`
	Fetched     string `yaml:"fetched"`
	Snapshot    string `yaml:"snapshot"`
	ContentHash string `yaml:"content_hash"`
	Reliability string `yaml:"reliability"`
}

type Claim struct {
	ID          string   `yaml:"id"`
	Text        string   `yaml:"text"`
	Sources     []string `yaml:"source_ids"`
	Quote       string   `yaml:"quote"`
	Confidence  string   `yaml:"confidence"`
	Independent int      `yaml:"independent_sources,omitempty"`
}

type Claims struct {
	Claims []Claim `yaml:"claims"`
}

// AddSource fetches a URL, saves a snapshot, and appends a harness-owned ledger entry.
func AddSource(root, rawURL, reliability string) ([]cli.Finding, error) {
	if strings.TrimSpace(rawURL) == "" {
		return []cli.Finding{{File: "ledger.yaml", Problem: "source URL is missing",
			Fix: "run `pok source add <url>`"}}, nil
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch source: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("source fetch returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	hash := "sha256:" + hex.EncodeToString(sum[:])
	id := "src-" + hex.EncodeToString(sum[:8])
	srcDir := filepath.Join(root, "sources")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		return nil, err
	}
	snapshot := filepath.Join(srcDir, id+".txt")
	if err := os.WriteFile(snapshot, body, 0o644); err != nil {
		return nil, err
	}
	ledgerPath := filepath.Join(root, "ledger.yaml")
	var ledger Ledger
	if b, err := os.ReadFile(ledgerPath); err == nil {
		_ = yaml.Unmarshal(b, &ledger)
	}
	for _, s := range ledger.Sources {
		if s.URL == rawURL {
			return []cli.Finding{{File: "ledger.yaml", Problem: "source URL is already recorded",
				Fix: "reuse the existing source id"}}, nil
		}
	}
	ledger.Sources = append(ledger.Sources, Source{ID: id, URL: rawURL,
		Fetched: time.Now().UTC().Format(time.RFC3339), Snapshot: "sources/" + id + ".txt",
		ContentHash: hash, Reliability: strings.TrimSpace(reliability)})
	b, err := yaml.Marshal(&ledger)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(ledgerPath, b, 0o644); err != nil {
		return nil, err
	}
	return nil, nil
}

// Check verifies traceability, snapshots, exact quotes and citations.
func Check(root string) []cli.Finding {
	var out []cli.Finding
	ledgerRaw, err := os.ReadFile(filepath.Join(root, "ledger.yaml"))
	if err != nil {
		return []cli.Finding{{File: "ledger.yaml", Problem: "missing research ledger",
			Fix: "run `pok source add <url>`"}}
	}
	var ledger Ledger
	if err := yaml.Unmarshal(ledgerRaw, &ledger); err != nil {
		return []cli.Finding{{File: "ledger.yaml", Problem: "invalid ledger: " + err.Error(),
			Fix: "let `pok source add` maintain ledger.yaml"}}
	}
	sourceByID := map[string]Source{}
	for _, s := range ledger.Sources {
		sourceByID[s.ID] = s
		if s.Snapshot == "" {
			out = append(out, cli.Finding{File: "ledger.yaml", Problem: "source " + s.ID + " has no snapshot",
				Fix: "run `pok source add " + s.URL + "` again"})
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(s.Snapshot))
		b, err := os.ReadFile(p)
		if err != nil {
			out = append(out, cli.Finding{File: s.Snapshot, Problem: "saved source snapshot is missing",
				Fix: "run `pok source add " + s.URL + "`"})
			continue
		}
		sum := sha256.Sum256(b)
		if s.ContentHash != "sha256:"+hex.EncodeToString(sum[:]) {
			out = append(out, cli.Finding{File: s.Snapshot, Problem: "source snapshot hash changed",
				Fix: "restore the snapshot or fetch the source again"})
		}
	}
	claimsRaw, err := os.ReadFile(filepath.Join(root, "claims.yaml"))
	if err != nil {
		out = append(out, cli.Finding{File: "claims.yaml", Problem: "missing claims ledger",
			Fix: "add claims with source ids, exact quotes and confidence"})
		return out
	}
	var claims Claims
	if err := yaml.Unmarshal(claimsRaw, &claims); err != nil {
		out = append(out, cli.Finding{File: "claims.yaml", Problem: "invalid claims ledger",
			Fix: "follow the claims.yaml format"})
		return out
	}
	reportRaw, _ := os.ReadFile(filepath.Join(root, "report.md"))
	report := string(reportRaw)
	for _, c := range claims.Claims {
		if c.Text == "" || c.Quote == "" || c.Confidence == "" || len(c.Sources) == 0 {
			out = append(out, cli.Finding{File: "claims.yaml", Problem: "claim " + c.ID + " is incomplete",
				Fix: "add text, source ids, exact quote and confidence"})
			continue
		}
		if !strings.Contains(report, c.ID) {
			out = append(out, cli.Finding{File: "report.md", Problem: "claim " + c.ID + " is not cited",
				Fix: "cite claim id " + c.ID + " in report.md"})
		}
		for _, sid := range c.Sources {
			s, ok := sourceByID[sid]
			if !ok {
				out = append(out, cli.Finding{File: "claims.yaml", Problem: "claim " + c.ID + " uses unknown source " + sid,
					Fix: "run `pok source add <url>` or fix the source id"})
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(s.Snapshot)))
			if err == nil && !strings.Contains(string(b), c.Quote) {
				out = append(out, cli.Finding{File: s.Snapshot, Problem: "quote for claim " + c.ID + " is not exact",
					Fix: "copy the exact quote from the saved snapshot"})
			}
		}
		if c.Confidence == "single-source" && len(c.Sources) < 2 {
			// Label is retained; no extra finding.
		} else if len(c.Sources) < 2 {
			out = append(out, cli.Finding{File: "claims.yaml", Problem: "key claim " + c.ID + " needs 2 independent sources",
				Fix: "add a source or set confidence: single-source"})
		}
	}
	if !strings.Contains(report, "Least certain") || !strings.Contains(report, "Counter-evidence and uncertainty") {
		out = append(out, cli.Finding{File: "report.md", Problem: "report lacks required uncertainty sections",
			Fix: "add ## Least certain and ## Counter-evidence and uncertainty"})
	}
	return out
}
