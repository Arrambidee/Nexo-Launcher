package minecraft

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
)

// Artifact is a downloadable file described in a version JSON.
type Artifact struct {
	Path string `json:"path,omitempty"`
	SHA1 string `json:"sha1,omitempty"`
	Size int64  `json:"size,omitempty"`
	URL  string `json:"url"`
}

// OSRule matches an operating system.
type OSRule struct {
	Name    string `json:"name,omitempty"`
	Arch    string `json:"arch,omitempty"`
	Version string `json:"version,omitempty"`
}

// Rule allows or disallows something by OS or launcher feature.
type Rule struct {
	Action   string          `json:"action"`
	OS       *OSRule         `json:"os,omitempty"`
	Features map[string]bool `json:"features,omitempty"`
}

// Env is what rules are checked against.
type Env struct {
	OS       string // windows, osx, linux
	Arch     string // x86, x86_64, arm64
	Features map[string]bool
}

// CurrentEnv is this machine.
func CurrentEnv() Env {
	os := runtime.GOOS
	if os == "darwin" {
		os = "osx"
	}
	arch := "x86_64"
	switch runtime.GOARCH {
	case "386":
		arch = "x86"
	case "arm64":
		arch = "arm64"
	}
	return Env{OS: os, Arch: arch}
}

// Allowed evaluates rules: with no rules everything is allowed; otherwise the
// last matching rule decides, starting from "disallow".
func Allowed(rules []Rule, env Env) bool {
	if len(rules) == 0 {
		return true
	}
	ok := false
	for _, r := range rules {
		if ruleMatches(r, env) {
			ok = r.Action == "allow"
		}
	}
	return ok
}

func ruleMatches(r Rule, env Env) bool {
	if r.OS != nil {
		if r.OS.Name != "" && r.OS.Name != env.OS {
			return false
		}
		if r.OS.Arch != "" && r.OS.Arch != env.Arch && !(r.OS.Arch == "x86" && env.Arch == "x86") {
			return false
		}
	}
	for f, want := range r.Features {
		if env.Features[f] != want {
			return false
		}
	}
	return true
}

// Library is a Java library the game needs.
type Library struct {
	Name      string `json:"name"`
	Downloads *struct {
		Artifact    *Artifact           `json:"artifact,omitempty"`
		Classifiers map[string]Artifact `json:"classifiers,omitempty"`
	} `json:"downloads,omitempty"`
	URL     string            `json:"url,omitempty"` // maven repository base (Fabric, Quilt, old Forge)
	SHA1    string            `json:"sha1,omitempty"`
	Size    int64             `json:"size,omitempty"`
	Rules   []Rule            `json:"rules,omitempty"`
	Natives map[string]string `json:"natives,omitempty"`
	Extract json.RawMessage   `json:"extract,omitempty"`
}

// Arg is one argument: either a plain string or a conditional value.
type Arg struct {
	Rules  []Rule
	Values []string
}

// UnmarshalJSON accepts "str" or {"rules": [...], "value": "str" | ["a","b"]}.
func (a *Arg) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		a.Values = []string{s}
		return nil
	}
	var obj struct {
		Rules []Rule          `json:"rules"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return err
	}
	a.Rules = obj.Rules
	if err := json.Unmarshal(obj.Value, &s); err == nil {
		a.Values = []string{s}
		return nil
	}
	return json.Unmarshal(obj.Value, &a.Values)
}

// MarshalJSON writes the argument back in Mojang's format.
func (a Arg) MarshalJSON() ([]byte, error) {
	if len(a.Rules) == 0 && len(a.Values) == 1 {
		return json.Marshal(a.Values[0])
	}
	return json.Marshal(map[string]any{"rules": a.Rules, "value": a.Values})
}

// Arguments of modern versions (1.13+).
type Arguments struct {
	Game []Arg `json:"game,omitempty"`
	JVM  []Arg `json:"jvm,omitempty"`
}

// AssetIndexRef points to the asset index.
type AssetIndexRef struct {
	ID        string `json:"id"`
	SHA1      string `json:"sha1"`
	Size      int64  `json:"size"`
	TotalSize int64  `json:"totalSize"`
	URL       string `json:"url"`
}

// JavaVersion says which Java runtime a version needs.
type JavaVersion struct {
	Component    string `json:"component"`
	MajorVersion int    `json:"majorVersion"`
}

// Version is a version JSON (vanilla or loader profile).
type Version struct {
	ID                 string              `json:"id"`
	InheritsFrom       string              `json:"inheritsFrom,omitempty"`
	Type               string              `json:"type,omitempty"`
	MainClass          string              `json:"mainClass,omitempty"`
	MinecraftArguments string              `json:"minecraftArguments,omitempty"`
	Arguments          *Arguments          `json:"arguments,omitempty"`
	AssetIndex         *AssetIndexRef      `json:"assetIndex,omitempty"`
	Assets             string              `json:"assets,omitempty"`
	Downloads          map[string]Artifact `json:"downloads,omitempty"`
	Libraries          []Library           `json:"libraries,omitempty"`
	JavaVersion        *JavaVersion        `json:"javaVersion,omitempty"`
	Jar                string              `json:"jar,omitempty"`
}

// JavaComponent returns the Mojang runtime component, defaulting to Java 8.
func (v *Version) JavaComponent() string {
	if v.JavaVersion != nil && v.JavaVersion.Component != "" {
		return v.JavaVersion.Component
	}
	return "jre-legacy"
}

// MavenPath turns "group:artifact:version[:classifier][@ext]" into a repository path.
func MavenPath(name string) (string, error) {
	ext := "jar"
	if i := strings.LastIndex(name, "@"); i >= 0 {
		ext = name[i+1:]
		name = name[:i]
	}
	parts := strings.Split(name, ":")
	if len(parts) < 3 {
		return "", fmt.Errorf("bad maven name %q", name)
	}
	group, artifact, version := parts[0], parts[1], parts[2]
	file := artifact + "-" + version
	if len(parts) > 3 && parts[3] != "" {
		file += "-" + parts[3]
	}
	return strings.ReplaceAll(group, ".", "/") + "/" + artifact + "/" + version + "/" + file + "." + ext, nil
}

// libKey identifies a library regardless of version (group:artifact[:classifier]).
func libKey(name string) string {
	name = strings.SplitN(name, "@", 2)[0]
	p := strings.Split(name, ":")
	if len(p) < 3 {
		return name
	}
	k := p[0] + ":" + p[1]
	if len(p) > 3 {
		k += ":" + p[3]
	}
	return k
}

// Merge applies a child profile (e.g. Fabric) on top of its parent (vanilla).
// Child libraries win over parent libraries with the same group:artifact.
func Merge(child, parent *Version) *Version {
	out := *parent
	out.ID = child.ID
	out.InheritsFrom = ""
	if child.Type != "" {
		out.Type = child.Type
	}
	if child.MainClass != "" {
		out.MainClass = child.MainClass
	}
	if child.MinecraftArguments != "" {
		out.MinecraftArguments = child.MinecraftArguments
	}
	if child.AssetIndex != nil {
		out.AssetIndex = child.AssetIndex
		out.Assets = child.Assets
	}
	if child.JavaVersion != nil {
		out.JavaVersion = child.JavaVersion
	}
	if len(child.Downloads) > 0 {
		out.Downloads = child.Downloads
	}
	if out.Jar == "" {
		out.Jar = parent.ID
	}
	if child.Jar != "" {
		out.Jar = child.Jar
	}
	if child.Arguments != nil {
		args := Arguments{}
		if parent.Arguments != nil {
			args = *parent.Arguments
		}
		args.Game = append(append([]Arg{}, args.Game...), child.Arguments.Game...)
		args.JVM = append(append([]Arg{}, args.JVM...), child.Arguments.JVM...)
		out.Arguments = &args
	}
	seen := map[string]bool{}
	libs := make([]Library, 0, len(child.Libraries)+len(parent.Libraries))
	for _, l := range child.Libraries {
		seen[libKey(l.Name)] = true
		libs = append(libs, l)
	}
	for _, l := range parent.Libraries {
		if seen[libKey(l.Name)] && l.Natives == nil {
			continue
		}
		libs = append(libs, l)
	}
	out.Libraries = libs
	return &out
}

// LibFile is a resolved library file on disk.
type LibFile struct {
	Path   string // relative to the libraries folder, with forward slashes
	URL    string
	SHA1   string
	Size   int64
	Native bool // a natives jar that must be extracted (pre-1.19 style)
}

// LibraryFiles resolves which library files apply to env.
func LibraryFiles(libs []Library, env Env) []LibFile {
	var out []LibFile
	for _, l := range libs {
		if !Allowed(l.Rules, env) {
			continue
		}
		if l.Downloads != nil && l.Downloads.Artifact != nil {
			a := l.Downloads.Artifact
			p := a.Path
			if p == "" {
				p, _ = MavenPath(l.Name)
			}
			out = append(out, LibFile{Path: p, URL: a.URL, SHA1: a.SHA1, Size: a.Size})
		} else if l.Downloads == nil || l.Natives == nil {
			// Maven-style library (Fabric, Quilt, old Forge).
			p, err := MavenPath(l.Name)
			if err == nil {
				base := l.URL
				if base == "" {
					base = "https://libraries.minecraft.net/"
				}
				if !strings.HasSuffix(base, "/") {
					base += "/"
				}
				out = append(out, LibFile{Path: p, URL: base + p, SHA1: l.SHA1, Size: l.Size})
			}
		}
		if l.Natives != nil {
			cls, ok := l.Natives[env.OS]
			if !ok {
				continue
			}
			bits := "64"
			if env.Arch == "x86" {
				bits = "32"
			}
			cls = strings.ReplaceAll(cls, "${arch}", bits)
			if l.Downloads != nil {
				if a, ok := l.Downloads.Classifiers[cls]; ok {
					out = append(out, LibFile{Path: a.Path, URL: a.URL, SHA1: a.SHA1, Size: a.Size, Native: true})
				}
			}
		}
	}
	return out
}
