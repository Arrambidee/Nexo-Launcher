package minecraft

import (
	"encoding/json"
	"testing"
)

func TestMavenPath(t *testing.T) {
	cases := map[string]string{
		"net.fabricmc:fabric-loader:0.15.11":            "net/fabricmc/fabric-loader/0.15.11/fabric-loader-0.15.11.jar",
		"org.lwjgl:lwjgl:3.3.1:natives-windows":         "org/lwjgl/lwjgl/3.3.1/lwjgl-3.3.1-natives-windows.jar",
		"de.oceanlabs.mcp:mcp_config:1.20.1@zip":         "de/oceanlabs/mcp/mcp_config/1.20.1/mcp_config-1.20.1.zip",
		"net.minecraftforge:forge:1.20.1-47.2.0:client": "net/minecraftforge/forge/1.20.1-47.2.0/forge-1.20.1-47.2.0-client.jar",
	}
	for in, want := range cases {
		got, err := MavenPath(in)
		if err != nil || got != want {
			t.Errorf("MavenPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := MavenPath("bad"); err == nil {
		t.Error("expected error")
	}
}

func TestRules(t *testing.T) {
	win := Env{OS: "windows", Arch: "x86_64"}
	mac := Env{OS: "osx", Arch: "arm64"}
	onlyMac := []Rule{{Action: "allow", OS: &OSRule{Name: "osx"}}}
	notMac := []Rule{{Action: "allow"}, {Action: "disallow", OS: &OSRule{Name: "osx"}}}
	if Allowed(onlyMac, win) || !Allowed(onlyMac, mac) {
		t.Error("onlyMac")
	}
	if !Allowed(notMac, win) || Allowed(notMac, mac) {
		t.Error("notMac")
	}
	if !Allowed(nil, win) {
		t.Error("no rules = allowed")
	}
	demo := []Rule{{Action: "allow", Features: map[string]bool{"is_demo_user": true}}}
	if Allowed(demo, win) {
		t.Error("feature rule should not match without the feature")
	}
}

const vanillaJSON = `{
 "id":"1.20.1","type":"release","mainClass":"net.minecraft.client.main.Main",
 "arguments":{"game":["--username","${auth_player_name}",{"rules":[{"action":"allow","features":{"is_demo_user":true}}],"value":"--demo"}],
              "jvm":[{"rules":[{"action":"allow","os":{"name":"windows"}}],"value":["-XX:HeapDumpPath=x"]},"-cp","${classpath}"]},
 "assetIndex":{"id":"5","sha1":"a","size":1,"totalSize":2,"url":"u"},"assets":"5",
 "downloads":{"client":{"sha1":"c","size":3,"url":"client.jar"}},
 "javaVersion":{"component":"java-runtime-gamma","majorVersion":17},
 "libraries":[
  {"name":"org.ow2.asm:asm:9.3","downloads":{"artifact":{"path":"org/ow2/asm/asm/9.3/asm-9.3.jar","sha1":"x","size":1,"url":"https://libraries.minecraft.net/org/ow2/asm/asm/9.3/asm-9.3.jar"}}},
  {"name":"org.lwjgl:lwjgl:3.3.1:natives-macos","downloads":{"artifact":{"path":"m.jar","url":"m"}},"rules":[{"action":"allow","os":{"name":"osx"}}]},
  {"name":"org.lwjgl.lwjgl:lwjgl-platform:2.9.4","natives":{"windows":"natives-windows-${arch}"},
   "downloads":{"classifiers":{"natives-windows-64":{"path":"n64.jar","url":"n64"}}}}
 ]}`

const fabricJSON = `{
 "id":"fabric-loader-0.15.11-1.20.1","inheritsFrom":"1.20.1","mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient",
 "arguments":{"game":[],"jvm":["-DFabricMcEmu= net.minecraft.client.main.Main "]},
 "libraries":[
  {"name":"org.ow2.asm:asm:9.6","url":"https://maven.fabricmc.net/","sha1":"y"},
  {"name":"net.fabricmc:fabric-loader:0.15.11","url":"https://maven.fabricmc.net"}
 ]}`

func TestParseMergeAndLibraries(t *testing.T) {
	var van, fab Version
	if err := json.Unmarshal([]byte(vanillaJSON), &van); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(fabricJSON), &fab); err != nil {
		t.Fatal(err)
	}
	if len(van.Arguments.Game) != 3 || van.Arguments.Game[2].Values[0] != "--demo" || len(van.Arguments.Game[2].Rules) != 1 {
		t.Errorf("args parse: %+v", van.Arguments.Game)
	}
	if van.JavaComponent() != "java-runtime-gamma" || fab.JavaComponent() != "jre-legacy" {
		t.Error("java component")
	}

	m := Merge(&fab, &van)
	if m.ID != fab.ID || m.MainClass != fab.MainClass || m.JavaComponent() != "java-runtime-gamma" || m.Jar != "1.20.1" {
		t.Errorf("merge basics: %+v", m)
	}
	if len(m.Arguments.JVM) != 4 {
		t.Errorf("jvm args should be concatenated: %d", len(m.Arguments.JVM))
	}

	files := LibraryFiles(m.Libraries, Env{OS: "windows", Arch: "x86_64"})
	paths := map[string]LibFile{}
	for _, f := range files {
		paths[f.Path] = f
	}
	if _, ok := paths["org/ow2/asm/asm/9.3/asm-9.3.jar"]; ok {
		t.Error("vanilla asm should be replaced by fabric's")
	}
	if f, ok := paths["org/ow2/asm/asm/9.6/asm-9.6.jar"]; !ok || f.URL != "https://maven.fabricmc.net/org/ow2/asm/asm/9.6/asm-9.6.jar" {
		t.Errorf("fabric asm: %+v", f)
	}
	if _, ok := paths["net/fabricmc/fabric-loader/0.15.11/fabric-loader-0.15.11.jar"]; !ok {
		t.Error("loader missing")
	}
	if _, ok := paths["m.jar"]; ok {
		t.Error("mac-only lib included on windows")
	}
	if f, ok := paths["n64.jar"]; !ok || !f.Native {
		t.Error("windows natives missing")
	}

	// Round trip the args.
	b, err := json.Marshal(van.Arguments)
	if err != nil {
		t.Fatal(err)
	}
	var back Arguments
	if err := json.Unmarshal(b, &back); err != nil || len(back.JVM) != 3 {
		t.Errorf("round trip: %v %+v", err, back)
	}
}
