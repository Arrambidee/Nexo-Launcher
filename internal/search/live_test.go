package search

import (
	"os"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
)

// Live tests hit the real APIs. Run with: NEXO_LIVE=1 go test ./internal/search -run Live -v
// Set NEXO_CF_KEY to include CurseForge (never commit a key).
func TestLiveSearch(t *testing.T) {
	if os.Getenv("NEXO_LIVE") == "" {
		t.Skip("set NEXO_LIVE=1 to run")
	}
	resp := Run(t.Context(), Query{Text: "sodium", ProjectType: "mod", GameVersion: "1.20.1", Loader: "fabric"},
		curseforge.New(os.Getenv("NEXO_CF_KEY")))
	if resp.ModrinthError != "" {
		t.Fatal(resp.ModrinthError)
	}
	if resp.CurseForgeError != "" {
		t.Fatal(resp.CurseForgeError)
	}
	if len(resp.Results) == 0 {
		t.Fatal("no results")
	}
	for _, r := range resp.Results[:min(5, len(resp.Results))] {
		t.Logf("%-10s %-30s %s (%d)", r.Source, r.Title, r.Author, r.Downloads)
	}
}
