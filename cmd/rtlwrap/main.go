package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/Har2yQn78/rtlwrap/internal/setup"
	"github.com/Har2yQn78/rtlwrap/internal/shape"
	"github.com/Har2yQn78/rtlwrap/internal/wrap"
)

// version is set at build time via -ldflags "-X main.version=..." (GoReleaser).
var version = "dev"

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "--setup" || args[0] == "--uninstall") {
		if err := runSetup(args); err != nil {
			fmt.Fprintln(os.Stderr, "rtlwrap:", err)
			os.Exit(1)
		}
		return
	}
	// Forcing RTL would turn around English and code lines that merely contain an
	// Arabic word, and going by the first word scrambles Arabic sentences that
	// open with an English one.
	options := wrap.Options{Direction: shape.Sentence}
	for len(args) > 0 {
		consumed := true
		switch args[0] {
		case "--rtl":
			options.Direction = shape.AllRTL
		case "--auto-direction":
			options.Direction = shape.FirstWord
		case "--restore-copy":
			options.RestoreCopy = true
		case "--no-restore-copy":
			options.DisableCopy = true
		case "--swap-arrows", "--swap-hebrew-arrows":
			options.SwapArrows = true
		case "--no-swap-arrows", "--no-swap-hebrew-arrows":
			options.DisableSwapArrows = true
		default:
			consumed = false
		}
		if !consumed {
			break
		}
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: rtlwrap [--rtl | --auto-direction] [--no-restore-copy] [--no-swap-arrows] [--swap-arrows] [--] <command> [args...]\n       rtlwrap --setup [--horizontal-tabs] | --uninstall | --version")
		os.Exit(2)
	}
	if args[0] == "--version" || args[0] == "-v" {
		fmt.Println("rtlwrap", version)
		return
	}
	err := runWithInputEvents(func() error { return wrap.RunWithOptions(args, options) })
	if err == nil {
		return
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode()) // propagate the child's exit code
	}
	fmt.Fprintln(os.Stderr, "rtlwrap:", err)
	os.Exit(1)
}

func runSetup(args []string) error {
	env, err := setup.Current()
	if err != nil {
		return err
	}
	if args[0] == "--uninstall" && len(args) == 1 {
		return setup.Remove(env)
	}
	horizontal := len(args) == 2 && args[1] == "--horizontal-tabs"
	if args[0] != "--setup" || len(args) > 1 && !horizontal {
		return fmt.Errorf("unknown option %q", args[len(args)-1])
	}
	return setup.Install(env, horizontal)
}
