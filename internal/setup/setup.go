// Package setup makes rtlwrap the default for a user's terminal: it installs the
// font, selects it in Warp, and has the shell start chosen programs through
// rtlwrap. Remove undoes all of it.
package setup

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/Har2yQn78/rtlwrap/fonts"
)

// Programs are started through rtlwrap when typed in Warp.
var Programs = []string{"claude", "codex"}

const (
	blockStart = "# >>> rtlwrap >>>"
	blockEnd   = "# <<< rtlwrap <<<"
	backupExt  = ".before-rtlwrap"

	textSection = "appearance.text"
	tabsSection = "appearance.vertical_tabs"
)

var fontKeys = []string{"font_name", "ai_font_name"}

// Env is where setup works; tests point it at a temporary directory.
type Env struct {
	Home  string
	Shell string // path of the login shell
	OS    string
	Exe   string // the rtlwrap binary the shell should run
	Out   io.Writer
	// FontDelay is how long the system needs to notice a new font file.
	FontDelay time.Duration
}

// Current returns the real environment.
func Current() (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	exe, err := os.Executable()
	if err != nil {
		return Env{}, err
	}
	return Env{Home: home, Shell: os.Getenv("SHELL"), OS: runtime.GOOS, Exe: exe, Out: os.Stdout, FontDelay: 3 * time.Second}, nil
}

func (e Env) say(format string, args ...any) { fmt.Fprintf(e.Out, format+"\n", args...) }

func (e Env) fontPath() string {
	if e.OS == "darwin" {
		return filepath.Join(e.Home, "Library", "Fonts", fonts.File)
	}
	return filepath.Join(e.Home, ".local", "share", "fonts", fonts.File)
}

func (e Env) warpSettings() string { return filepath.Join(e.Home, ".warp", "settings.toml") }

func (e Env) shellFile() string {
	switch filepath.Base(e.Shell) {
	case "zsh":
		return filepath.Join(e.Home, ".zshrc")
	case "bash":
		if e.OS == "darwin" { // Terminals on macOS start login shells.
			return filepath.Join(e.Home, ".bash_profile")
		}
		return filepath.Join(e.Home, ".bashrc")
	}
	return ""
}

// Install applies the setup. Running it again updates it.
func Install(e Env, horizontalTabs bool) error {
	have, _ := os.ReadFile(e.fontPath())
	if !bytes.Equal(have, fonts.Data) {
		if err := write(e.fontPath(), fonts.Data); err != nil {
			return fmt.Errorf("installing the font: %w", err)
		}
		// Warp looks the font up once, as soon as its settings change, and
		// macOS takes a moment to register a new file.
		time.Sleep(e.FontDelay)
	}
	e.say("✓ Font installed: %s", fonts.Name)

	if _, err := os.Stat(filepath.Dir(e.warpSettings())); err == nil {
		err := edit(e.warpSettings(), true, func(s string) string {
			for _, key := range fontKeys {
				s = setKey(s, textSection, key, `"`+fonts.Name+`"`)
			}
			if horizontalTabs {
				s = setKey(s, tabsSection, "enabled", "false")
			}
			return s
		})
		if err != nil {
			return fmt.Errorf("changing Warp's settings: %w", err)
		}
		e.say("✓ Font selected in Warp")
		if horizontalTabs {
			e.say("✓ Warp tabs set to horizontal")
		}
	} else {
		e.say("- Warp settings not found: choose the font %q in your terminal's settings", fonts.Name)
	}

	file := e.shellFile()
	if file == "" {
		e.say("- Shell %q is not supported: start programs with rtlwrap yourself, e.g. rtlwrap claude", filepath.Base(e.Shell))
		return nil
	}
	if err := edit(file, true, func(s string) string { return addBlock(s, shellBlock(e.Exe)) }); err != nil {
		return fmt.Errorf("changing %s: %w", file, err)
	}
	e.say("✓ In Warp, these now run through rtlwrap: %s", strings.Join(Programs, ", "))
	e.say("\nOpen a new Warp tab and type claude as usual.")
	e.say("If the Arabic font did not change, quit Warp and open it again.")
	return nil
}

// Remove undoes Install, leaving later changes by the user alone.
func Remove(e Env) error {
	var errs []error
	if file := e.shellFile(); file != "" {
		errs = append(errs, edit(file, false, func(s string) string { return removeBlock(s) }))
	}
	path := e.warpSettings()
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	before, err := os.ReadFile(path + backupExt)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		errs = append(errs, err)
	}
	errs = append(errs, edit(path, false, func(s string) string {
		for _, key := range fontKeys {
			if getKey(s, textSection, key) != `"`+fonts.Name+`"` {
				continue // the user has chosen another font since
			}
			if old := getKey(string(before), textSection, key); old != "" && old != `"`+fonts.Name+`"` {
				s = setKey(s, textSection, key, old)
			} else {
				s = deleteKey(s, textSection, key)
			}
		}
		return s
	}))
	if err := os.Remove(e.fontPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	// Everything is back, and an old copy would mislead a later removal.
	for _, f := range []string{path, e.shellFile()} {
		if real, err := filepath.EvalSymlinks(f); err == nil {
			_ = os.Remove(real + backupExt)
		}
	}
	e.say("✓ Shell, Warp font setting and font file restored. Open a new tab to finish.")
	e.say("  To delete the program too: rm %s", quote(e.Exe))
	return nil
}

// shellBlock defines one function per program. The function keyword avoids zsh
// expanding a user's alias of the same name. Pipes and scripts get the program's
// own output: only an interactive terminal needs reshaping.
func shellBlock(exe string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n# Added by rtlwrap --setup; rtlwrap --uninstall removes it.\n", blockStart)
	dir := quote(filepath.Dir(exe))
	fmt.Fprintf(&b, "case \":$PATH:\" in *:%s:*) ;; *) export PATH=\"$PATH\":%s ;; esac\n", dir, dir)
	fmt.Fprintf(&b, "if [ \"$TERM_PROGRAM\" = WarpTerminal ] && [ -z \"$RTLWRAP_ACTIVE\" ] && [ -x %s ]; then\n", quote(exe))
	for _, p := range Programs {
		fmt.Fprintf(&b, "  function %s { if [ -t 0 ] && [ -t 1 ]; then %s %s \"$@\"; else command %s \"$@\"; fi; }\n", p, quote(exe), p, p)
	}
	fmt.Fprintf(&b, "fi\n%s\n", blockEnd)
	return b.String()
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func addBlock(s, block string) string {
	s = removeBlock(s)
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	if s != "" {
		s += "\n"
	}
	return s + block
}

func removeBlock(s string) string {
	i := strings.Index(s, blockStart)
	if i < 0 {
		return s
	}
	n := strings.Index(s[i:], blockEnd)
	if n < 0 {
		return s // damaged by hand: do not guess where it ends
	}
	rest := strings.TrimPrefix(s[i+n+len(blockEnd):], "\n")
	head := s[:i]
	if strings.HasSuffix(head, "\n\n") {
		head = head[:len(head)-1]
	}
	return head + rest
}

// The settings file is edited by line so that comments and layout survive.

var header = regexp.MustCompile(`^\s*\[([^\[\]]+)\]\s*(?:#.*)?$`)

// find returns the line of key in section, and the line after the section's
// header; either is -1 when absent.
func find(lines []string, section, key string) (at, start int) {
	at, start = -1, -1
	in := false
	for i, l := range lines {
		if m := header.FindStringSubmatch(l); m != nil {
			in = strings.TrimSpace(m[1]) == section
			if in && start < 0 {
				start = i + 1
			}
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(l), "[") && !strings.Contains(l, "=") {
			in = false
		}
		if k, _, ok := strings.Cut(l, "="); in && ok && strings.TrimSpace(k) == key {
			return i, start
		}
	}
	return -1, start
}

func getKey(s, section, key string) string {
	lines := strings.Split(s, "\n")
	at, _ := find(lines, section, key)
	if at < 0 {
		return ""
	}
	_, v, _ := strings.Cut(lines[at], "=")
	return strings.TrimSpace(v)
}

func setKey(s, section, key, value string) string {
	lines := strings.Split(s, "\n")
	line := key + " = " + value
	at, start := find(lines, section, key)
	switch {
	case at >= 0:
		lines[at] = line
	case start >= 0:
		lines = append(lines[:start], append([]string{line}, lines[start:]...)...)
	default:
		s = strings.TrimRight(s, "\n")
		if s != "" {
			s += "\n\n"
		}
		return s + "[" + section + "]\n" + line + "\n"
	}
	return strings.Join(lines, "\n")
}

func deleteKey(s, section, key string) string {
	lines := strings.Split(s, "\n")
	at, _ := find(lines, section, key)
	if at < 0 {
		return s
	}
	return strings.Join(append(lines[:at], lines[at+1:]...), "\n")
}

// edit rewrites a file through change, keeping the first original beside it. A
// missing file is created only if create is set.
func edit(path string, create bool, change func(string) string) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real // dotfiles are often links into a repository
	}
	old, err := os.ReadFile(path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return err
	}
	if missing && !create {
		return nil
	}
	changed := []byte(change(string(old)))
	if bytes.Equal(changed, old) {
		return nil
	}
	if !missing && create {
		if _, err := os.Stat(path + backupExt); errors.Is(err, fs.ErrNotExist) {
			if err := write(path+backupExt, old); err != nil {
				return err
			}
		}
	}
	return write(path, changed)
}

// write replaces path in one step, keeping its permissions.
func write(path string, data []byte) error {
	mode := fs.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".rtlwrap-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Chmod(mode), tmp.Close())
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
