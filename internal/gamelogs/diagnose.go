package gamelogs

import (
	"regexp"
	"sort"
	"strings"
)

// Finding is one likely reason for a crash, in plain words, with what to do about it.
type Finding struct {
	ID     string   `json:"id"`     // stable key, e.g. "missing-dependency"
	Title  string   `json:"title"`  // what happened
	Detail string   `json:"detail"` // why, in plain words
	Fix    string   `json:"fix"`    // what to do
	Mods   []string `json:"mods,omitempty"`
	// Key and Vars let the UI show the text in other languages: the UI looks up
	// crash.<Key>.title/detail/fix and fills {placeholders} from Vars. Key defaults to ID.
	Key  string            `json:"key,omitempty"`
	Vars map[string]string `json:"vars,omitempty"`
}

var (
	reFabricRequires   = regexp.MustCompile(`(?m)- Mod '([^']+)' \(([^)]+)\) [^\n]*? requires [^\n]*?'([^']+)' \(([^)]+)\)[^\n]*?which is missing`)
	reFabricInstall    = regexp.MustCompile(`(?m)- Install ([^,\n]+?), (?:version|any version)`)
	reForgeMissing     = regexp.MustCompile(`(?m)Mod ID: '([^']+)', Requested by: '([^']+)'`)
	reFabricBreaks     = regexp.MustCompile(`(?m)- Mod '([^']+)' \(([^)]+)\) [^\n]*? is incompatible with [^\n]*?'([^']+)'`)
	reForgeVersion     = regexp.MustCompile(`(?m)Mod ID: '([^']+)', Requested by: '([^']+)', Expected range: '([^']*)', Actual version: '([^']+)'`)
	reSuspected        = regexp.MustCompile(`(?ms)Suspected Mods?:\s*\n(.*?)(?:\n\s*\n|Stacktrace:)`)
	reSuspectedLine    = regexp.MustCompile(`(?m)^\s*([^\s(][^(\n]*?)\s*\(([a-z0-9_\-]+)\)`)
	reMixinFrom        = regexp.MustCompile(`(?i)mixin[^\n]*?(?:from mod|in config \[?[^\]\s]*?\]? from mod) ([a-z0-9_\-]+)`)
	reDuplicate        = regexp.MustCompile(`(?i)(?:duplicate mods?|DuplicateModsFoundException|Found duplicate mods|Mod ID '([^']+)' from mod files)`)
	reDuplicateID      = regexp.MustCompile(`(?m)Mod ID '([^']+)' from mod files`)
	reClassVersion     = regexp.MustCompile(`(?i)UnsupportedClassVersionError|Unsupported class file major version|has been compiled by a more recent version of the Java Runtime`)
	reNoSuchMethod     = regexp.MustCompile(`java\.lang\.(NoSuchMethodError|NoSuchFieldError|NoClassDefFoundError|ClassNotFoundException|AbstractMethodError|IncompatibleClassChangeError): ([^\s'"]+)`)
	reWrongLoaderFab   = regexp.MustCompile(`(?i)(?:contains|found) (?:a )?(?:forge|neoforge) mods?|is a (?:Forge|NeoForge) mod`)
	reWrongLoaderForge = regexp.MustCompile(`(?i)fabric\.mod\.json|is a Fabric mod|Fabric mods? (?:found|detected)|requires Fabric`)
	reOpenGL           = regexp.MustCompile(`(?i)Pixel format not accelerated|GLFW error 65542|WGL: The driver does not appear to support OpenGL|Couldn't set pixel format|OpenGL 3\.2 or later|No OpenGL context`)
	reOOM              = regexp.MustCompile(`java\.lang\.OutOfMemoryError|Could not reserve enough space for [^\n]*?object heap|There is insufficient memory for the Java Runtime`)
	reAccessViolation  = regexp.MustCompile(`EXCEPTION_ACCESS_VIOLATION`)
	reModuleClash      = regexp.MustCompile(`Modules (\S+) and (\S+) export package (\S+) to module (\S+)|Package (\S+) in both module (\S+) and module (\S+)`)
	reVersionModule    = regexp.MustCompile(`^_\d+(\._\d+)*$`)
	reKeyLine          = regexp.MustCompile(`(?m)^\s*(?:Exception in thread "[^"]*" |Caused by: )?((?:[a-z][\w$]*\.)+[A-Z][\w$]*(?:Exception|Error)(?::[^\r\n]*)?)\r?$`)
	reModErrorForge    = regexp.MustCompile(`(?m)(?:Caught exception from|Failed to create mod instance\. ModID: |Exception caught during firing event[^\n]*\n[^\n]*?Mod: ?)([A-Za-z0-9 _\-.:]+?)(?:\s*\(([a-z0-9_\-]+)\)|,|\n)`)
)

// Diagnose reads a crash report or console log and lists the likely reasons, most
// specific first. It knows the usual Fabric/Forge/NeoForge/Java problems; it returns
// nothing when it does not recognise the crash.
func Diagnose(text string) []Finding {
	// A crash copy starts with Nexo's own notes: only read the game's output after them.
	if i := strings.Index(text, NotesEnd); i >= 0 {
		text = text[i+len(NotesEnd):]
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var out []Finding
	add := func(f Finding) {
		for i, g := range out {
			if g.ID == f.ID {
				out[i].Mods = merge(g.Mods, f.Mods)
				return
			}
		}
		f.Mods = merge(nil, f.Mods)
		out = append(out, f)
	}

	// Missing or too old/new dependencies.
	var deps []string
	wrongVersion := false
	for _, m := range reFabricRequires.FindAllStringSubmatch(text, -1) {
		deps = append(deps, m[3])
	}
	for _, m := range reFabricInstall.FindAllStringSubmatch(text, -1) {
		deps = append(deps, strings.TrimSpace(m[1]))
	}
	for _, m := range reForgeVersion.FindAllStringSubmatch(text, -1) {
		if m[4] != "[MISSING]" && m[4] != "MISSING" {
			wrongVersion = true
			add(Finding{
				ID:     "wrong-dependency-version",
				Title:  "A mod needs a different version of another mod",
				Detail: "\"" + m[2] + "\" needs \"" + m[1] + "\" in version " + m[3] + ", but this instance has " + m[4] + ".",
				Fix:    "Update or change the version of \"" + m[1] + "\" (Mods tab → update, or install the matching version from Add content).",
				Mods:   []string{m[1]},
				Vars:   map[string]string{"mod": m[2], "needs": m[1], "want": m[3], "have": m[4]},
			})
			continue
		}
		deps = append(deps, m[1])
	}
	if len(deps) == 0 && !wrongVersion {
		for _, m := range reForgeMissing.FindAllStringSubmatch(text, -1) {
			deps = append(deps, m[1])
		}
	}
	if len(deps) > 0 || (!wrongVersion && strings.Contains(text, "Missing or unsupported mandatory dependencies")) {
		add(Finding{
			ID:     "missing-dependency",
			Title:  "A mod is missing something it needs",
			Detail: "Some mods need other mods (libraries) to work, and they are not in this instance.",
			Fix:    "Install the mods listed here from Add content (search them by name), for this same version and loader.",
			Mods:   deps,
		})
	}

	// Two mods that can't be together.
	var clashes []string
	for _, m := range reFabricBreaks.FindAllStringSubmatch(text, -1) {
		clashes = append(clashes, m[1], m[3])
	}
	if len(clashes) > 0 {
		add(Finding{
			ID:     "incompatible-mods",
			Title:  "Two mods don't work together",
			Detail: "One of these mods says it is incompatible with the other.",
			Fix:    "Turn off one of them in the Mods tab, or look for versions that work together.",
			Mods:   clashes,
		})
	}

	// The same mod twice.
	if reDuplicate.MatchString(text) {
		var ids []string
		for _, m := range reDuplicateID.FindAllStringSubmatch(text, -1) {
			ids = append(ids, m[1])
		}
		add(Finding{
			ID:     "duplicate-mods",
			Title:  "The same mod is installed twice",
			Detail: "Two files contain the same mod (often an old and a new version side by side).",
			Fix:    "In the Mods tab, delete the older copy and keep one.",
			Mods:   ids,
		})
	}

	// Mods made for another loader.
	if reWrongLoaderFab.MatchString(text) && strings.Contains(text, "fabric") {
		add(Finding{
			ID:     "wrong-loader",
			Title:  "A mod is made for another loader",
			Key:    "wrong-loader.fabric",
			Detail: "This instance uses Fabric, but there is a Forge/NeoForge mod in it.",
			Fix:    "Delete that mod and install its Fabric version (Add content only shows mods for this instance's loader).",
		})
	} else if reWrongLoaderForge.MatchString(text) && (strings.Contains(text, "forge") || strings.Contains(text, "neoforge")) && strings.Contains(text, "fabric.mod.json") {
		add(Finding{
			ID:     "wrong-loader",
			Title:  "A mod is made for another loader",
			Key:    "wrong-loader.forge",
			Detail: "This instance uses Forge/NeoForge, but there is a Fabric mod in it.",
			Fix:    "Delete that mod and install its Forge/NeoForge version.",
		})
	}

	// Out of memory.
	if reOOM.MatchString(text) {
		f := Finding{
			ID:     "out-of-memory",
			Title:  "The game ran out of memory",
			Detail: "Big modpacks need more RAM than the game was given.",
			Fix:    "Raise the memory in Settings → Memory (6–8 GB is a good start for big modpacks), then play again.",
		}
		if strings.Contains(text, "Could not reserve enough space") || strings.Contains(text, "insufficient memory") {
			f.Title = "Not enough free memory to start the game"
			f.Detail = "The game asked for more RAM than your PC could give it right now."
			f.Fix = "Close other programs, or lower the memory in Settings → Memory, then play again."
		}
		add(f)
	}

	// Wrong Java.
	if reClassVersion.MatchString(text) {
		add(Finding{
			ID:     "wrong-java",
			Title:  "A mod needs a newer Java",
			Detail: "A mod was built for a newer Minecraft/Java than this instance uses, so it probably belongs to another game version.",
			Fix:    "Check that every mod is for this instance's Minecraft version; delete the one that isn't and install the right version.",
		})
	}

	// Graphics drivers.
	if reOpenGL.MatchString(text) {
		add(Finding{
			ID:     "graphics",
			Title:  "The graphics driver couldn't start the game",
			Detail: "Minecraft could not open its window with your graphics card (OpenGL).",
			Fix:    "Update your graphics card driver (NVIDIA, AMD or Intel). On laptops, make sure Java uses the dedicated GPU.",
		})
	}

	// Mixins: a mod changing the game's code in a way that broke.
	var mixinMods []string
	for _, m := range reMixinFrom.FindAllStringSubmatch(text, -1) {
		mixinMods = append(mixinMods, m[1])
	}
	if len(mixinMods) > 0 || strings.Contains(text, "MixinApplyError") || strings.Contains(text, "Mixin apply failed") || strings.Contains(text, "InvalidInjectionException") {
		add(Finding{
			ID:     "mixin",
			Title:  "A mod failed to change the game's code",
			Detail: "This usually means the mod is for another Minecraft version, or it clashes with another mod.",
			Fix:    "Update the mod listed here, or turn it off in the Mods tab to check if the game starts without it.",
			Mods:   mixinMods,
		})
	}

	// Mods named in the crash report.
	var suspected []string
	if m := reSuspected.FindStringSubmatch(text); m != nil && !strings.Contains(m[1], "NONE") {
		for _, s := range reSuspectedLine.FindAllStringSubmatch(m[1], -1) {
			suspected = append(suspected, strings.TrimSpace(s[1]))
		}
	}
	for _, m := range reModErrorForge.FindAllStringSubmatch(text, -1) {
		name := strings.TrimSpace(m[1])
		if m[2] != "" {
			name = m[2]
		}
		if name != "" && !strings.EqualFold(name, "minecraft") && !strings.EqualFold(name, "forge") && !strings.EqualFold(name, "neoforge") {
			suspected = append(suspected, name)
		}
	}
	if len(suspected) > 0 {
		add(Finding{
			ID:     "suspected-mod",
			Title:  "The crash came from a mod",
			Detail: "The crash report points at the mod(s) listed here.",
			Fix:    "Update it, or turn it off in the Mods tab and play again to confirm.",
			Mods:   suspected,
		})
	}

	// Code that doesn't match: a mod for another game version, or a missing library.
	if m := reNoSuchMethod.FindStringSubmatch(text); m != nil && len(out) == 0 {
		add(Finding{
			ID:     "mismatch",
			Title:  "A mod doesn't match this game version",
			Detail: "A mod tried to use something that isn't there (" + short(m[2]) + "). It's usually a mod for another Minecraft version, or a missing library mod.",
			Fix:    "Make sure every mod is for this exact version and loader, and update the mods (Mods tab → Update all).",
			Mods:   modFromClass(m[2]),
			Vars:   map[string]string{"what": short(m[2])},
		})
	}

	if reAccessViolation.MatchString(text) && len(out) == 0 {
		add(Finding{
			ID:     "native-crash",
			Title:  "Java itself crashed",
			Detail: "The crash happened in native code, often in the graphics driver or a performance mod.",
			Fix:    "Update your graphics driver; if it keeps happening, turn off performance mods (like Sodium or Embeddium) to test.",
		})
	}

	// Two files carrying the same Java package (Forge 1.17+ refuses to load them).
	if m := reModuleClash.FindStringSubmatch(text); m != nil {
		a, b := m[1], m[2]
		if a == "" {
			a, b = m[6], m[7]
		}
		if reVersionModule.MatchString(a) || reVersionModule.MatchString(b) {
			add(Finding{
				ID:     "game-jar-twice",
				Title:  "Forge loaded the game twice",
				Detail: "Old Forge versions (1.17 to 1.20) got the Minecraft jar twice from the launcher. This was a bug in older Nexo builds, not in your mods.",
				Fix:    "Update Nexo to the latest version and press Play again.",
			})
		} else {
			var mods []string
			for _, n := range []string{a, b} {
				if n != "minecraft" && n != "forge" && n != "neoforge" {
					mods = append(mods, n)
				}
			}
			add(Finding{
				ID:     "same-code-twice",
				Title:  "Two files contain the same code",
				Detail: "Usually the same mod is installed twice (two versions), or a mod already includes a library that is also installed on its own.",
				Fix:    "In the Mods tab, remove one of the mods listed here (keep the newest) and play again.",
				Mods:   mods,
			})
		}
	}

	// Nothing known: at least point at the main error and give the usual steps.
	if len(out) == 0 {
		if line := KeyError(text); line != "" {
			add(Finding{
				ID:     "unknown",
				Title:  "Nexo couldn't tell the exact cause",
				Detail: "The main error was: " + line,
				Vars:   map[string]string{"error": line},
				Fix:    "Turn off the mods you added last and play again; check that every mod is for this Minecraft version and loader; update the mods (Mods tab → Update all). You can also copy this error and search it online.",
			})
		}
	}
	return out
}

// KeyError returns the error line that best explains a crash: the deepest "Caused by",
// else the first exception. "" when the text has none.
func KeyError(text string) string {
	all := reKeyLine.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return ""
	}
	pick := all[0][1]
	for _, m := range all {
		if strings.Contains(m[0], "Caused by:") {
			pick = m[1]
		}
	}
	pick = strings.TrimSpace(pick)
	if len(pick) > 300 {
		pick = pick[:300] + "…"
	}
	return pick
}

// Marks around the notes Nexo writes at the top of a crash copy.
const (
	NotesStart = "==== Nexo: why the game crashed ===="
	NotesEnd   = "==== End of Nexo's notes. The game's output follows. ===="
)

// FormatNotes writes findings as plain text for the top of a crash log.
func FormatNotes(fs []Finding) string {
	if len(fs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(NotesStart + "\n\n")
	for i, f := range fs {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("* " + f.Title + "\n")
		b.WriteString("  " + f.Detail + "\n")
		if len(f.Mods) > 0 {
			b.WriteString("  Mods: " + strings.Join(f.Mods, ", ") + "\n")
		}
		b.WriteString("  How to fix it: " + f.Fix + "\n")
	}
	b.WriteString("\n" + NotesEnd + "\n\n")
	return b.String()
}

func merge(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, a...), b...) {
		s = strings.TrimSpace(s)
		k := strings.ToLower(s)
		if s == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	sort.Strings(out)
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func short(class string) string {
	class = strings.ReplaceAll(class, "/", ".")
	if len(class) > 80 {
		return "…" + class[len(class)-79:]
	}
	return class
}

// modFromClass guesses a mod name from a class like "dev/architectury/event/..." -> "architectury".
func modFromClass(class string) []string {
	parts := strings.FieldsFunc(strings.ReplaceAll(class, "/", "."), func(r rune) bool { return r == '.' })
	if len(parts) < 2 {
		return nil
	}
	skip := map[string]bool{"com": true, "net": true, "org": true, "dev": true, "io": true, "me": true, "de": true, "fr": true, "uk": true, "co": true, "github": true, "minecraft": true, "java": true, "javax": true}
	for _, p := range parts[:len(parts)-1] {
		if !skip[strings.ToLower(p)] && len(p) > 2 {
			return []string{p}
		}
	}
	return nil
}
