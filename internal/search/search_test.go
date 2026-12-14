package search

import (
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

func boolPtr(b bool) *bool { return &b }

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Sodium":            "sodium",
		"Just Enough Items": "justenoughitems",
		"just-enough-items": "justenoughitems",
		"(JEI) 1.20!":       "jei120",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMergeTagsAndOrder(t *testing.T) {
	mr := []modrinth.Hit{
		{ProjectID: "AANobbMI", Slug: "sodium", Title: "Sodium", Author: "jellysquid3", Downloads: 100, ProjectType: "mod"},
		{ProjectID: "P7dR8mSH", Slug: "fabric-api", Title: "Fabric API", Author: "modmuss50", Downloads: 90, ProjectType: "mod"},
		{ProjectID: "only", Slug: "only-modrinth", Title: "Only Modrinth", Downloads: 5, ProjectType: "mod"},
	}
	cf := []curseforge.Mod{
		{ID: 238222, Slug: "jei", Name: "Just Enough Items (JEI)", DownloadCount: 500, ClassID: 6},
		{ID: 306612, Slug: "fabric-api", Name: "Fabric API", DownloadCount: 50, ClassID: 6,
			Authors: []curseforge.Author{{Name: "modmuss50"}}},
		{ID: 1, Slug: "sodium-cf", Name: "Sodium", DownloadCount: 10, ClassID: 6, AllowModDistribution: boolPtr(false)},
	}
	got := Merge(mr, cf, "mod")
	if len(got) != 4 {
		t.Fatalf("want 4 results, got %d: %+v", len(got), got)
	}

	byKey := map[string]Result{}
	for _, r := range got {
		byKey[r.Key] = r
	}
	sodium := byKey["mr:AANobbMI"]
	if sodium.Source != SourceBoth || sodium.CurseForge == nil || sodium.CurseForge.ID != "1" {
		t.Errorf("sodium should be matched by title: %+v", sodium)
	}
	if sodium.CurseForge.DistributionAllowed {
		t.Errorf("distribution flag lost")
	}
	if sodium.Downloads != 110 {
		t.Errorf("downloads not summed: %d", sodium.Downloads)
	}
	fapi := byKey["mr:P7dR8mSH"]
	if fapi.Source != SourceBoth || fapi.CurseForge.URL == "" {
		t.Errorf("fabric api should be matched by slug: %+v", fapi)
	}
	jei := byKey["cf:238222"]
	if jei.Source != SourceCurseForge || jei.Modrinth != nil {
		t.Errorf("jei should be CurseForge only: %+v", jei)
	}
	if byKey["mr:only"].Source != SourceModrinth {
		t.Errorf("only-modrinth tag wrong")
	}

	// Rank 0 has sodium (both) and jei; "both" wins the tie.
	if got[0].Key != "mr:AANobbMI" || got[1].Key != "cf:238222" {
		t.Errorf("unexpected order: %s, %s", got[0].Key, got[1].Key)
	}
}

func TestMergeEmpty(t *testing.T) {
	if got := Merge(nil, nil, "mod"); len(got) != 0 {
		t.Errorf("want empty, got %v", got)
	}
}
