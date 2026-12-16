package gamelogs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ids(fs []Finding) string {
	var s []string
	for _, f := range fs {
		s = append(s, f.ID+"["+strings.Join(f.Mods, ",")+"]")
	}
	return strings.Join(s, " ")
}

func TestDiagnose(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"empty", "", ""},
		{"normal log", "[Render thread/INFO]: Loaded 7 recipes\n", ""},
		{"fabric missing", `net.fabricmc.loader.impl.FormattedException: Mod resolution encountered an incompatible mod set!
A potential solution has been determined:
	 - Install fabric-api, any version.
Unmet dependency listing:
	 - Mod 'Sodium Extra' (sodium-extra) 0.5.4 requires any version of 'Fabric API' (fabric-api), which is missing!`,
			"missing-dependency[Fabric API,fabric-api]"},
		{"forge missing", `Missing or unsupported mandatory dependencies:
	Mod ID: 'architectury', Requested by: 'rei', Expected range: '[13.0.6,)', Actual version: '[MISSING]'`,
			"missing-dependency[architectury]"},
		{"forge wrong version", `Missing or unsupported mandatory dependencies:
	Mod ID: 'cloth_config', Requested by: 'appleskin', Expected range: '[15,)', Actual version: '11.1.0'`,
			"wrong-dependency-version[cloth_config]"},
		{"oom", "Exception in thread \"Render thread\" java.lang.OutOfMemoryError: Java heap space", "out-of-memory[]"},
		{"heap", "Error occurred during initialization of VM\nCould not reserve enough space for 8388608KB object heap", "out-of-memory[]"},
		{"java", "java.lang.UnsupportedClassVersionError: foo has been compiled by a more recent version of the Java Runtime (class file version 65.0)", "wrong-java[]"},
		{"opengl", "GLFW error 65542: WGL: The driver does not appear to support OpenGL", "graphics[]"},
		{"mixin", "org.spongepowered.asm.mixin.transformer.throwables.MixinTransformerError: Mixin [create.mixins.json:SomeMixin] from mod create failed injection check", "mixin[create]"},
		{"suspected", "Description: Ticking entity\n\nSuspected Mods: \n\tWaystones (waystones)\n\t\tIssue tracker URL: x\nStacktrace:\n", "suspected-mod[Waystones]"},
		{"nosuchmethod", "java.lang.NoSuchMethodError: 'void dev.architectury.event.Event.register(java.lang.Object)'", "unknown[]"},
		{"nosuchmethod2", "Caused by: java.lang.NoClassDefFoundError: dev/architectury/event/Event", "mismatch[architectury]"},
		{"duplicate", "net.minecraftforge.fml.ModLoadingException: Found duplicate mods:\n\tMod ID 'jei' from mod files: jei-1.jar, jei-2.jar", "duplicate-mods[jei]"},
	}
	for _, c := range cases {
		if got := ids(Diagnose(c.text)); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
	for _, f := range Diagnose(cases[2].text) {
		if f.Title == "" || f.Detail == "" || f.Fix == "" {
			t.Errorf("finding %s has empty text", f.ID)
		}
	}
}

func TestConsoleSince(t *testing.T) {
	dir := t.TempDir()
	c, err := ConsoleSince(dir, 0)
	if err != nil || c.Text != "" || c.Offset != 0 {
		t.Fatalf("no file: %+v %v", c, err)
	}
	p := filepath.Join(dir, "logs", "nexo-launch.log")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("one\ntwo\n"), 0o644)
	c, _ = ConsoleSince(dir, 0)
	if c.Text != "one\ntwo\n" || c.Offset != 8 || c.Reset {
		t.Fatalf("first read: %+v", c)
	}
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o644)
	f.WriteString("three\n")
	f.Close()
	c, _ = ConsoleSince(dir, 8)
	if c.Text != "three\n" || c.Offset != 14 {
		t.Fatalf("append: %+v", c)
	}
	os.WriteFile(p, []byte("new\n"), 0o644) // a new start rewrites the file
	c, _ = ConsoleSince(dir, 14)
	if !c.Reset || c.Text != "new\n" || c.Offset != 4 {
		t.Fatalf("reset: %+v", c)
	}
}

// The real crash from old Forge loading the game jar twice (before the ignoreList fix).
const forgeTwice = "[18:38:50] [main/INFO] [ne.mi.fm.lo.mo.JarInJarDependencyLocator/]: No dependencies to load found. Skipping!\r\n" +
	"Exception in thread \"main\" java.lang.module.ResolutionException: Modules _1._19._3 and minecraft export package net.minecraft.client.main to module collective\r\n" +
	"\tat java.base/java.lang.module.Resolver.resolveFail(Resolver.java:901)\r\n"

func TestDiagnoseModules(t *testing.T) {
	if got := ids(Diagnose(forgeTwice)); got != "game-jar-twice[]" {
		t.Errorf("forge twice: %q", got)
	}
	clash := "java.lang.module.ResolutionException: Modules jei and justenoughitems export package mezz.jei.api to module waystones"
	if got := ids(Diagnose(clash)); got != "same-code-twice[jei,justenoughitems]" {
		t.Errorf("clash: %q", got)
	}
}

func TestDiagnoseUnknownAndNotes(t *testing.T) {
	text := "[main/INFO]: hi\r\njava.lang.IllegalStateException: Something odd happened in a mod\r\n\tat a.b.C.d(C.java:1)\r\n" +
		"Caused by: java.lang.RuntimeException: the real cause\r\n"
	fs := Diagnose(text)
	if ids(fs) != "unknown[]" || !strings.HasSuffix(fs[0].Detail, "java.lang.RuntimeException: the real cause") {
		t.Fatalf("unknown: %+v", fs)
	}
	if Diagnose("[main/INFO]: all good\n") != nil {
		t.Error("a log without errors should give nothing")
	}

	notes := FormatNotes(Diagnose(forgeTwice))
	if !strings.HasPrefix(notes, NotesStart) || !strings.Contains(notes, "How to fix it: Update Nexo") || !strings.Contains(notes, NotesEnd) {
		t.Fatalf("notes = %q", notes)
	}
	// Diagnosing the crash copy (notes + output) gives the same answer, not one about the notes.
	if got := ids(Diagnose(notes + forgeTwice)); got != "game-jar-twice[]" {
		t.Errorf("with notes: %q", got)
	}
	if FormatNotes(nil) != "" {
		t.Error("no findings, no notes")
	}
}
