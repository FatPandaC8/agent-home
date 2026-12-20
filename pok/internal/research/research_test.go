package research

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddSourceAndCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Exact quoted evidence."))
	}))
	defer server.Close()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ledger.yaml"), []byte("sources: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := AddSource(root, server.URL, "primary source")
	if err != nil || len(findings) != 0 {
		t.Fatalf("add source: %v %v", findings, err)
	}
	ledger, _ := os.ReadFile(filepath.Join(root, "ledger.yaml"))
	id := "src-"
	start := strings.Index(string(ledger), id)
	if start < 0 {
		t.Fatal("ledger has no source id")
	}
	end := strings.IndexAny(string(ledger)[start:], "\"\n")
	if end < 0 {
		end = len(string(ledger)[start:])
	}
	sourceID := strings.Trim(string(ledger)[start:start+end], "\"")
	claims := "claims:\n  - id: claim-one\n    text: The result is exact.\n    source_ids: [" + sourceID + "]\n    quote: Exact quoted evidence.\n    confidence: single-source\n"
	if err := os.WriteFile(filepath.Join(root, "claims.yaml"), []byte(claims), 0o644); err != nil {
		t.Fatal(err)
	}
	report := "# Report\nThis report presents findings.\n\n## Least certain\nReview claim-one.\n\n## Counter-evidence and uncertainty\nNo contradictory evidence was found.\n\nclaim-one\n"
	if err := os.WriteFile(filepath.Join(root, "report.md"), []byte(report), 0o644); err != nil {
		t.Fatal(err)
	}
	if findings := Check(root); len(findings) != 0 {
		t.Fatalf("research check: %v", findings)
	}
}
