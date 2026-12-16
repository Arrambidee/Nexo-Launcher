package launch

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

const modern = `{
 "id": "fabric-loader-0.15.0-1.20.1", "mainClass": "net.fabricmc.loader.impl.launch.knot.KnotClient", "jar": "1.20.1",
 "assetIndex": {"id": "5"}, "type": "release",
 "arguments": {
  "game": ["--username", "${auth_player_name}", "--version", "${version_name}", "--gameDir", "${game_directory}",
           "--assetsDir", "${assets_root}", "--assetIndex", "${assets_index_name}", "--uuid", "${auth_uuid}",
           "--accessToken", "${auth_access_token}", "--userType", "${user_type}", "--xuid", "${auth_xuid}",
           {"rules": [{"action": "allow", "features": {"is_demo_user": true}}], "value": "--demo"},
           {"rules": [{"action": "allow", "features": {"has_custom_resolution": true}}], "value": ["--width", "${resolution_width}"]}],
  "jvm": [{"rules": [{"action": "allow", "os": {"name": "windows"}}], "value": "-XX:HeapDumpPath=MojangTricksIntelDriversForPerformance_javaw.exe_minecraft.exe.heapdump"},
          {"rules": [{"action": "allow", "os": {"name": "osx"}}], "value": ["-XstartOnFirstThread"]},
          "-Djava.library.path=${natives_directory}", "-Dminecraft.launcher.brand=${launcher_name}", "-cp", "${classpath}"]
 },
 "libraries": [
  {"name": "org.ow2.asm:asm:9.6", "url": "https://maven.fabricmc.net/"},
  {"name": "com.mojang:brigadier:1.1.8", "downloads": {"artifact": {"path": "com/mojang/brigadier/1.1.8/brigadier-1.1.8.jar", "url": "u"}}},
  {"name": "org.lwjgl:lwjgl:3.2.2", "downloads": {"artifact": {"path": "org/lwjgl/lwjgl/3.2.2/lwjgl-3.2.2.jar", "url": "u"},
     "classifiers": {"natives-windows": {"path": "org/lwjgl/lwjgl/3.2.2/lwjgl-3.2.2-natives-windows.jar", "url": "u"}}},
   "natives": {"windows": "natives-windows"}},
  {"name": "ca.weblite:java-objc-bridge:1.0.0", "downloads": {"artifact": {"path": "ca/objc.jar", "url": "u"}}, "rules": [{"action": "allow", "os": {"name": "osx"}}]}
 ]}`

func opts(t *testing.T, raw string) Options {
	var v minecraft.Version
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	return Options{
		Cache: minecraft.GameDir{Root: `C:\cache`}, Version: &v, GameDir: `C:\inst\minecraft`, NativesDir: `C:\inst\natives`,
		Java: "javaw.exe", MemoryMB: 3072, Env: minecraft.Env{OS: "windows", Arch: "x86_64"},
		Player: Player{Name: "Steve", UUID: "abc", AccessToken: "TOKEN", XUID: "42", UserType: "msa"},
	}
}

func after(args []string, flag string) string {
	i := slices.Index(args, flag)
	if i < 0 || i+1 >= len(args) {
		return ""
	}
	return args[i+1]
}

func TestModernCommand(t *testing.T) {
	o := opts(t, modern)
	args, err := Command(o)
	if err != nil {
		t.Fatal(err)
	}
	if args[0] != "-Xmx3072M" {
		t.Errorf("memory %s", args[0])
	}
	if slices.Contains(args, "--demo") || slices.Contains(args, "--width") || slices.Contains(args, "-XstartOnFirstThread") {
		t.Errorf("feature/os rules ignored: %v", args)
	}
	if !slices.Contains(args, "-XX:HeapDumpPath=MojangTricksIntelDriversForPerformance_javaw.exe_minecraft.exe.heapdump") {
		t.Error("windows jvm arg missing")
	}
	if after(args, "--username") != "Steve" || after(args, "--accessToken") != "TOKEN" || after(args, "--userType") != "msa" ||
		after(args, "--assetIndex") != "5" || after(args, "--gameDir") != `C:\inst\minecraft` || after(args, "--xuid") != "42" {
		t.Errorf("game args %v", args)
	}
	cp := after(args, "-cp")
	parts := strings.Split(cp, ";")
	if len(parts) != 4 {
		t.Fatalf("classpath %v", parts)
	}
	if !strings.HasSuffix(parts[0], filepath.FromSlash("org/ow2/asm/asm/9.6/asm-9.6.jar")) {
		t.Errorf("maven lib %s", parts[0])
	}
	if !strings.HasSuffix(parts[3], filepath.Join("versions", "1.20.1", "1.20.1.jar")) {
		t.Errorf("client jar %s", parts[3])
	}
	if strings.Contains(cp, "natives-windows") || strings.Contains(cp, "objc") {
		t.Errorf("natives/osx lib on classpath: %s", cp)
	}
	main := slices.Index(args, "net.fabricmc.loader.impl.launch.knot.KnotClient")
	if main < 0 || main > slices.Index(args, "--username") {
		t.Error("main class position")
	}
	for _, a := range args {
		if strings.Contains(a, "${") {
			t.Errorf("unreplaced placeholder %q", a)
		}
	}
}

func TestLegacyCommand(t *testing.T) {
	o := opts(t, `{"id":"1.8.9","mainClass":"net.minecraft.client.main.Main","assets":"1.8",
	  "minecraftArguments":"--username ${auth_player_name} --session ${auth_session} --assetsDir ${assets_root} --userProperties ${user_properties} --userType ${user_type}"}`)
	args, err := Command(o)
	if err != nil {
		t.Fatal(err)
	}
	if after(args, "--session") != "TOKEN" || after(args, "--userProperties") != "{}" || after(args, "-cp") == "" {
		t.Errorf("legacy args %v", args)
	}
	if !slices.Contains(args, `-Djava.library.path=C:\inst\natives`) {
		t.Error("library path")
	}
}

func TestOfflinePlayerUUID(t *testing.T) {
	// Same algorithm as Java's UUID.nameUUIDFromBytes("OfflinePlayer:Notch").
	if p := OfflinePlayer("Notch"); p.UUID != "b50ad385829d3141a2167e7d7539ba7f" || p.UserType != "legacy" {
		t.Errorf("offline uuid %s", p.UUID)
	}
}

func TestForgeIgnoreListGetsClientJar(t *testing.T) {
	o := opts(t, `{"id":"1.19.3-forge-44.1.0","mainClass":"cpw.mods.bootstraplauncher.BootstrapLauncher","jar":"1.19.3",
	  "arguments":{"game":["--version","${version_name}"],
	    "jvm":["-DignoreList=bootstraplauncher,securejarhandler,asm-commons,client-extra,fmlcore,${version_name}.jar","-cp","${classpath}"]}}`)
	args, err := Command(o)
	if err != nil {
		t.Fatal(err)
	}
	var list string
	for _, a := range args {
		if strings.HasPrefix(a, "-DignoreList=") {
			list = a
		}
	}
	if !strings.HasSuffix(list, ",1.19.3-forge-44.1.0.jar,1.19.3.jar") {
		t.Fatalf("ignoreList = %q", list)
	}
	// Already listed: left alone.
	same := fixIgnoreList([]string{"-DignoreList=a,1.19.3.jar"}, `C:\cache\versions\1.19.3\1.19.3.jar`)
	if same[0] != "-DignoreList=a,1.19.3.jar" {
		t.Fatalf("duplicate added: %v", same)
	}
}
