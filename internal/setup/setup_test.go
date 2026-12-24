package setup

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const warp = "[appearance]\n\n[appearance.text]\nfont_size = 13.0\nai_font_name = \"Hack\"\nfont_name = \"Menlo\" \n\n[general]\nfont_name = \"other\"\n"

func newEnv(t *testing.T, settings, rc string) Env {
	t.Helper()
	e := Env{Home: t.TempDir(), Shell: "/bin/zsh", OS: "darwin", Out: io.Discard}
	e.Exe = filepath.Join(e.Home, "my bin", "rtlwrap")
	put(t, e.Exe, "#!/bin/sh\necho \"wrapped $X $*\"\n", 0o755)
	if settings != "" {
		put(t, e.warpSettings(), settings, 0o600)
	}
	if rc != "" {
		put(t, e.shellFile(), rc, 0o644)
	}
	return e
}

func put(t *testing.T, path, s string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), mode); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInstallTwiceThenRemoveRestoresEverything(t *testing.T) {
	for _, rc := range []string{"export A=1\n", "export A=1", "# x\n\n"} {
		e := newEnv(t, warp, rc)
		for i := 0; i < 2; i++ {
			if err := Install(e, true); err != nil {
				t.Fatal(err)
			}
		}
		s := get(t, e.warpSettings())
		if getKey(s, textSection, "font_name") != `"Cairo Code"` || getKey(s, "general", "font_name") != `"other"` ||
			getKey(s, tabsSection, "enabled") != "false" || strings.Count(s, "Cairo Code") != 2 {
			t.Fatalf("settings:\n%s", s)
		}
		if strings.Count(get(t, e.shellFile()), blockStart) != 1 {
			t.Fatalf("shell file:\n%s", get(t, e.shellFile()))
		}
		if st, _ := os.Stat(e.warpSettings()); st.Mode().Perm() != 0o600 {
			t.Errorf("settings mode %v", st.Mode())
		}
		if err := Remove(e); err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(get(t, e.shellFile())); got != strings.TrimSpace(rc) {
			t.Errorf("shell file left as %q, was %q", got, rc)
		}
		s = get(t, e.warpSettings())
		if getKey(s, textSection, "font_name") != `"Menlo"` || getKey(s, textSection, "ai_font_name") != `"Hack"` {
			t.Errorf("fonts not restored:\n%s", s)
		}
		if _, err := os.Stat(e.fontPath()); err == nil {
			t.Error("font file left behind")
		}
	}
}

func TestRemoveKeepsALaterChoiceOfFont(t *testing.T) {
	e := newEnv(t, warp, "")
	if err := Install(e, false); err != nil {
		t.Fatal(err)
	}
	put(t, e.warpSettings(), setKey(get(t, e.warpSettings()), textSection, "font_name", `"Monaco"`), 0o600)
	if err := Remove(e); err != nil {
		t.Fatal(err)
	}
	if got := getKey(get(t, e.warpSettings()), textSection, "font_name"); got != `"Monaco"` {
		t.Errorf("font_name = %s", got)
	}
}

func TestInstallWithoutWarpOrSettings(t *testing.T) {
	e := newEnv(t, "", "")
	if err := Install(e, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.warpSettings()); err == nil {
		t.Error("created settings for a Warp that is not there")
	}
	if err := os.Mkdir(filepath.Join(e.Home, ".warp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Install(e, false); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e.warpSettings()); got != "[appearance.text]\nfont_name = \"Cairo Code\"\nai_font_name = \"Cairo Code\"\n" && !strings.HasPrefix(got, "[appearance.text]\n") {
		t.Errorf("new settings %q", got)
	}
}

func TestInstallFollowsALinkedShellFile(t *testing.T) {
	e := newEnv(t, warp, "")
	real := filepath.Join(e.Home, "dotfiles", "zshrc")
	put(t, real, "export A=1\n", 0o644)
	if err := os.Symlink(real, e.shellFile()); err != nil {
		t.Fatal(err)
	}
	if err := Install(e, false); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Lstat(e.shellFile()); st.Mode()&os.ModeSymlink == 0 || !strings.Contains(get(t, real), blockStart) {
		t.Error("link replaced instead of followed")
	}
}

// Run the block in the real shells: wrapped on a terminal, plain in a pipe, in
// another terminal, or when already inside rtlwrap.
func TestShellBlock(t *testing.T) {
	for _, shell := range []string{"zsh", "bash"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		e := newEnv(t, "", "")
		put(t, filepath.Join(e.Home, "bin", "claude"), "#!/bin/sh\necho \"plain $X $*\"\n", 0o755)
		script := "alias claude='claude --flag'\n" + shellBlock(e.Exe) + "\nX=1 claude \"a b\"\n"
		run := func(tty bool, env ...string) string {
			name, args := path, []string{"-c", "eval \"$S\""}
			if tty {
				name, args = "/usr/bin/script", append([]string{"-q", "/dev/null", path}, args...)
			}
			c := exec.Command(name, args...)
			c.Env = append([]string{"S=" + script, "HOME=" + e.Home, "PATH=" + filepath.Join(e.Home, "bin") + ":/usr/bin:/bin"}, env...)
			out, _ := c.CombinedOutput()
			return strings.TrimSpace(strings.ReplaceAll(string(out), "\r", ""))
		}
		if got := run(false, "TERM_PROGRAM=WarpTerminal"); !strings.HasPrefix(got, "plain 1") {
			t.Errorf("%s in a pipe: %q", shell, got)
		}
		if _, err := os.Stat("/System/Library"); err != nil {
			continue // script(1) takes other arguments elsewhere
		}
		if got := run(true, "TERM_PROGRAM=WarpTerminal"); !strings.Contains(got, "wrapped 1 claude") || !strings.Contains(got, "a b") {
			t.Errorf("%s in Warp: %q", shell, got)
		}
		c := exec.Command(path, "-c", shellBlock(e.Exe)+shellBlock(e.Exe)+"command -v rtlwrap; echo $PATH")
		c.Env = []string{"PATH=/usr/bin:/bin"}
		if out, _ := c.Output(); !strings.HasPrefix(string(out), e.Exe) || strings.Count(string(out), "my bin") != 2 {
			t.Errorf("%s PATH: %q", shell, out)
		}
		if got := run(true, "TERM_PROGRAM=iTerm.app"); !strings.Contains(got, "plain 1") {
			t.Errorf("%s in another terminal: %q", shell, got)
		}
		if got := run(true, "TERM_PROGRAM=WarpTerminal", "RTLWRAP_ACTIVE=1"); !strings.Contains(got, "plain 1") {
			t.Errorf("%s inside rtlwrap: %q", shell, got)
		}
	}
}
