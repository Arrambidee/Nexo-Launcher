// Package launch builds the Java command line for a resolved version and starts the game.
package launch

import (
	"archive/zip"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// Player is who the game runs as.
type Player struct {
	Name        string
	UUID        string // without dashes
	AccessToken string
	XUID        string
	UserType    string // msa (or "legacy" for the hidden dev offline mode)
}

// OfflinePlayer is the hidden developer/test player (never shown in the UI).
func OfflinePlayer(name string) Player {
	sum := md5.Sum([]byte("OfflinePlayer:" + name))
	sum[6] = sum[6]&0x0f | 0x30
	sum[8] = sum[8]&0x3f | 0x80
	return Player{Name: name, UUID: hex.EncodeToString(sum[:]), AccessToken: "0", UserType: "legacy"}
}

// Options for one launch.
type Options struct {
	Cache       minecraft.GameDir // shared versions/libraries/assets
	Version     *minecraft.Version
	GameDir     string // the instance's .minecraft
	NativesDir  string
	Java        string // javaw.exe
	MemoryMB    int
	Player      Player
	Env         minecraft.Env
	AssetsIndex *minecraft.AssetIndex // for legacy virtual assets (may be nil)
	QuickPlay   QuickPlay             // optional: go straight into a world or server
}

var placeholder = regexp.MustCompile(`\$\{([a-zA-Z0-9_]+)\}`)

func substitute(s string, vars map[string]string) string {
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		key := m[2 : len(m)-1]
		if v, ok := vars[key]; ok {
			return v
		}
		return m
	})
}

func expand(args []minecraft.Arg, env minecraft.Env, vars map[string]string) []string {
	var out []string
	for _, a := range args {
		if !minecraft.Allowed(a.Rules, env) {
			continue
		}
		for _, v := range a.Values {
			out = append(out, substitute(v, vars))
		}
	}
	return out
}

// Classpath lists the library jars (no natives) and the client jar, without duplicates.
func Classpath(o Options) []string {
	seen := map[string]bool{}
	var cp []string
	for _, f := range minecraft.LibraryFiles(o.Version.Libraries, o.Env) {
		if f.Native {
			continue
		}
		p := o.Cache.LibraryPath(f.Path)
		if !seen[p] {
			seen[p] = true
			cp = append(cp, p)
		}
	}
	jar := o.Version.Jar
	if jar == "" {
		jar = o.Version.ID
	}
	cp = append(cp, o.Cache.VersionJar(jar))
	return cp
}

// Command returns the java arguments (everything after the java executable).
func Command(o Options) ([]string, error) {
	v := o.Version
	if v.MainClass == "" {
		return nil, errors.New("version has no main class")
	}
	if o.Env.Features == nil {
		o.Env.Features = map[string]bool{} // no demo, no custom resolution
	}
	extra, err := quickPlay(o)
	if err != nil {
		return nil, err
	}
	assetsRoot := o.Cache.Assets()
	assetsID := v.Assets
	if v.AssetIndex != nil {
		assetsID = v.AssetIndex.ID
	}
	gameAssets := assetsRoot
	if o.AssetsIndex != nil && o.AssetsIndex.MapToResources {
		gameAssets = filepath.Join(o.GameDir, "resources")
	} else if o.AssetsIndex != nil && o.AssetsIndex.Virtual {
		gameAssets = filepath.Join(assetsRoot, "virtual", assetsID)
	}
	cp := Classpath(o)
	vars := map[string]string{
		"quickPlaySingleplayer": o.QuickPlay.World,
		"quickPlayMultiplayer":  o.QuickPlay.Server,
		"auth_player_name":      o.Player.Name,
		"auth_uuid":             o.Player.UUID,
		"auth_access_token":     o.Player.AccessToken,
		"auth_session":          o.Player.AccessToken,
		"auth_xuid":             o.Player.XUID,
		"clientid":              "",
		"user_type":             o.Player.UserType,
		"user_properties":       "{}",
		"version_name":          v.ID,
		"version_type":          nonEmpty(v.Type, "release"),
		"game_directory":        o.GameDir,
		"assets_root":           assetsRoot,
		"game_assets":           gameAssets,
		"assets_index_name":     assetsID,
		"natives_directory":     o.NativesDir,
		"library_directory":     o.Cache.Libraries(),
		"classpath_separator":   string(os.PathListSeparator),
		"classpath":             strings.Join(cp, string(os.PathListSeparator)),
		"launcher_name":         "Nexo",
		"launcher_version":      config.AppVersion,
	}
	mem := o.MemoryMB
	if mem <= 0 {
		mem = 4096
	}
	args := []string{
		"-Xmx" + strconv.Itoa(mem) + "M",
		"-XX:+UnlockExperimentalVMOptions", "-XX:+UseG1GC", "-XX:G1NewSizePercent=20",
		"-XX:G1ReservePercent=20", "-XX:MaxGCPauseMillis=50", "-XX:G1HeapRegionSize=32M",
	}
	if v.Arguments != nil && len(v.Arguments.JVM) > 0 {
		args = append(args, fixIgnoreList(expand(v.Arguments.JVM, o.Env, vars), cp[len(cp)-1])...)
	} else {
		args = append(args,
			"-XX:HeapDumpPath=MojangTricksIntelDriversForPerformance_javaw.exe_minecraft.exe.heapdump",
			"-Djava.library.path="+o.NativesDir, "-cp", vars["classpath"])
	}
	args = append(args, v.MainClass)
	if v.Arguments != nil && len(v.Arguments.Game) > 0 {
		args = append(args, expand(v.Arguments.Game, o.Env, vars)...)
	} else {
		for _, a := range strings.Fields(v.MinecraftArguments) {
			args = append(args, substitute(a, vars))
		}
	}
	args = append(args, extra...)
	return args, nil
}

func nonEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// ExtractNatives unpacks old-style natives jars (pre-1.19) into dir.
func ExtractNatives(o Options) error {
	if err := os.MkdirAll(o.NativesDir, 0o755); err != nil {
		return err
	}
	for _, f := range minecraft.LibraryFiles(o.Version.Libraries, o.Env) {
		if !f.Native {
			continue
		}
		if err := unzipNatives(o.Cache.LibraryPath(f.Path), o.NativesDir); err != nil {
			return fmt.Errorf("natives %s: %w", filepath.Base(f.Path), err)
		}
	}
	return nil
}

func unzipNatives(jar, dir string) error {
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if strings.HasPrefix(name, "META-INF/") || strings.HasSuffix(name, "/") || strings.Contains(name, "..") {
			continue
		}
		dest := filepath.Join(dir, filepath.FromSlash(name))
		if st, err := os.Stat(dest); err == nil && st.Size() == int64(f.UncompressedSize64) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// PrepareLegacyAssets copies objects to the virtual/resources layout very old versions need.
func PrepareLegacyAssets(o Options) error {
	idx := o.AssetsIndex
	if idx == nil || (!idx.Virtual && !idx.MapToResources) {
		return nil
	}
	assetsID := o.Version.Assets
	if o.Version.AssetIndex != nil {
		assetsID = o.Version.AssetIndex.ID
	}
	target := filepath.Join(o.Cache.Assets(), "virtual", assetsID)
	if idx.MapToResources {
		target = filepath.Join(o.GameDir, "resources")
	}
	for name, obj := range idx.Objects {
		if strings.Contains(name, "..") || len(obj.Hash) < 2 {
			continue
		}
		dest := filepath.Join(target, filepath.FromSlash(name))
		if st, err := os.Stat(dest); err == nil && st.Size() == obj.Size {
			continue
		}
		src := filepath.Join(o.Cache.Assets(), "objects", obj.Hash[:2], obj.Hash)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := copyFile(src, dest); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Start runs the game. Output goes to <gameDir>/logs/nexo-launch.log; the token is
// never written there by Nexo. onExit is called when the game closes.
func Start(o Options, args []string, onExit func(error)) (*exec.Cmd, error) {
	logDir := filepath.Join(o.GameDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, err
	}
	logf, err := os.Create(filepath.Join(logDir, "nexo-launch.log"))
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(o.Java, args...)
	cmd.Dir = o.GameDir
	cmd.Stdout, cmd.Stderr = logf, logf
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		logf.Close()
		return nil, err
	}
	go func() {
		err := cmd.Wait()
		logf.Close()
		if onExit != nil {
			onExit(err)
		}
	}()
	return cmd, nil
}

// fixIgnoreList adds the client jar's file name to Forge's -DignoreList. Forge 1.17+ lists
// "${version_name}.jar" there, expecting the official launcher's copy of the game jar named
// after the Forge version (e.g. 1.19.3-forge-44.1.0.jar). Nexo uses the shared vanilla jar
// (1.19.3.jar), which Forge would otherwise load a second time as a module and crash with
// "Modules _1._19._3 and minecraft export package ...".
func fixIgnoreList(args []string, clientJar string) []string {
	name := filepath.Base(clientJar)
	for i, a := range args {
		if strings.HasPrefix(a, "-DignoreList=") {
			for _, item := range strings.Split(strings.TrimPrefix(a, "-DignoreList="), ",") {
				if item == name {
					return args
				}
			}
			args[i] = a + "," + name
		}
	}
	return args
}
