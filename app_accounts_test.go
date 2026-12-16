package main

import (
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

func TestValidUUID(t *testing.T) {
	for _, ok := range []string{"d257b3f8aa0f4e1c9b2d7ddc0a1b2c3d", "d257b3f8-aa0f-4e1c-9b2d-7ddc0a1b2c3d"} {
		if !validUUID(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "../account", `..\x`, "abc/def", "zzzz"} {
		if validUUID(bad) {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestIsEssential(t *testing.T) {
	cases := []struct {
		c    instance.Content
		want bool
	}{
		{instance.Content{Type: "mod", Source: instance.SourceModrinth, ProjectID: EssentialProjectID, FileName: "x.jar"}, true},
		{instance.Content{Type: "mod", Source: instance.SourceManual, FileName: "Essential-fabric_1-21-1.jar"}, true},
		{instance.Content{Type: "mod", Source: instance.SourceModrinth, ProjectID: "AANobbMI", FileName: "sodium.jar"}, false},
		{instance.Content{Type: "resourcepack", FileName: "essential-pack.zip"}, false},
	}
	for _, c := range cases {
		if got := isEssential(c.c); got != c.want {
			t.Errorf("isEssential(%s) = %v", c.c.FileName, got)
		}
	}
}

func TestBuiltInIDsFallback(t *testing.T) {
	old := builtInAzureClientID
	defer func() { builtInAzureClientID = old }()
	builtInAzureClientID = "built-in"
	if got := azureClientID(config.Config{}); got != "built-in" {
		t.Errorf("empty settings should use the build's ID, got %q", got)
	}
	if got := azureClientID(config.Config{AzureClientID: " mine "}); got != "mine" {
		t.Errorf("the user's own ID wins, got %q", got)
	}
}
