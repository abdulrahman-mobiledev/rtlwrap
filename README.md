# rtlwrap

Correct RTL (Persian, Arabic, Hebrew) text in any terminal application.

No patches. No plugins. No changes to the application or terminal.

Many terminal applications display Persian, Arabic, and Hebrew backwards or with broken letter joining because most terminals do not implement Unicode bidirectional rendering.

rtlwrap fixes this by sitting between the application and your terminal. It works without modifying either one.

Just run:

rtlwrap <command>

and the output is rendered correctly.

## About this fork

Based on [ofirmgr/rtlwrap](https://github.com/ofirmgr/rtlwrap), itself a fork of
[Har2yQn78/rtlwrap](https://github.com/Har2yQn78/rtlwrap). It concentrates on
Arabic in Claude Code on Warp for macOS, which is where it has been tested:

- **Tables** keep their columns and borders. Each cell is laid out on its own,
  and lam-alef (لا), emoji and diacritics no longer shift the row.
- **Copying** gives back the original text for lines containing لا, for part of a
  line, and for several lines at once.
- **Numbers and code** stay in one piece inside Arabic: `20-30`, `2026-12-24`,
  `100%`, `+20`, `foo()`, `/usr/bin`, `--flag`.
- **Brackets** are no longer reversed in current Warp releases.
- **Arrows** such as `→` point the way the Arabic text reads.
- **Left and Right keys** cross لا and emoji as one character.

Two defaults differ from ofirmgr's version: a row takes its direction from its
first word (`--rtl` forces RTL), and the keyboard-language label is off.

## Demo

![The same Arabic text in Warp without and with rtlwrap](pics/ArabicDemo.png)

The same file printed in Warp. **Left:** without `rtlwrap`, Arabic letters run
backwards and do not join. **Right:** with `rtlwrap`, the text reads correctly,
the table keeps its columns, and numbers and code stay as written.

## Why

Many terminal programs emit RTL text in logical order and assume the terminal
will reorder it. Terminals that do no bidi processing then display it backwards
and unjoined. rtlwrap does that reordering and shaping in transit, so those
programs read correctly in a plain terminal.

## Platform support

- Linux: supported.
- macOS: supported.
- Windows: not tested yet. It relies on a Unix PTY, so it is unlikely to work
  as-is on Windows.

## Install

Build this fork from source. You need [Go](https://go.dev/dl/), and on macOS the
Xcode command line tools for the copy feature.

```sh
git clone --branch arabic-tables-copy https://github.com/abdulrahman-mobiledev/rtlwrap.git
cd rtlwrap
go build -o rtlwrap ./cmd/rtlwrap
```

Then move the `rtlwrap` binary somewhere on your `PATH`.

`go install` does not work with this fork's address, because the module keeps
its original name. The packages on the original project's
[Releases](https://github.com/Har2yQn78/rtlwrap/releases) page do not include
the changes above.

## Required font

Use **Vazir Code Hack** in your terminal. `rtlwrap` puts the letters in the right
order; the font draws them. The picture above uses this font, and others may show
gaps between letters or uneven columns.

1. Download [`fonts/Vazir-Code-Hack.ttf`](fonts/Vazir-Code-Hack.ttf) and open it to
   install it. If you cloned this repository, on macOS you can run:

   ```sh
   cp fonts/Vazir-Code-Hack.ttf ~/Library/Fonts/
   ```

2. Select it in your terminal. In Warp: **Settings → Appearance → Text**, then
   choose `Vazir Code Hack` as the terminal font.

The font is by Saber Rastikerdar and
[is no longer developed](https://github.com/rastikerdar/vazir-code-font), so a
copy of its last release (v1.1.2) is kept here, unmodified, with its
[license](fonts/LICENSE-Vazir-Code.txt) and that of the
[Hack font](fonts/LICENSE-Hack.md) it includes.

## Usage

Put `rtlwrap` in front of any command you want RTL-corrected:

```sh
rtlwrap <program> [args...]
```

Examples:

```sh
rtlwrap claude
rtlwrap codex
rtlwrap antigravity
```

Or, if you built the binary locally and did not put it on your `PATH`:

```sh
./rtlwrap claude
./rtlwrap codex
./rtlwrap antigravity
```

Everything the program prints is reshaped. What you type is sent through
untouched, except the arrow keys [described below](#arrow-key-navigation).

A running program keeps the version it started with: restart it after updating.

### Text direction

Each row takes its direction from its first word: a row starting in Arabic or
Hebrew is right-aligned, and one starting in English or code stays on the left.

To make every row that contains Arabic or Hebrew right-to-left, including ones
that start with an English prefix such as `Option A:`, use:

```sh
rtlwrap --rtl claude
```

This also turns around code and UI rows that merely contain an Arabic word.
English-only rows are never affected. See
[rendering limits](docs/limitations.md#redraw-heavy--interactive-apps).

### Copy original text on macOS

Terminal selection normally copies rtlwrap's visual character order, which
appears reversed when pasted into an application with native RTL support.
Local macOS builds with cgo enabled restore original text automatically:

```sh
CGO_ENABLED=1 go build -o rtlwrap ./cmd/rtlwrap
./rtlwrap <program> [args...]
```

Select and copy normally. While the hosting terminal is in the foreground,
rtlwrap watches for new plain-text clipboard contents and matches selections
against its recent rendered rows. It restores the corresponding original
character order, preserving English and numbers instead of reversing them.
The existing clipboard is ignored at startup. Arabic that is no longer in that
history is recomputed, which can misplace words in a line mixing Arabic and
English; other unknown or ambiguous selections are left unchanged. Watching stops when the wrapped program exits.

This feature reads and replaces matching system clipboard text. Its history is
bounded and kept only in memory. It requires macOS clipboard access; use
`--no-restore-copy` to disable it. If restoration cannot start, rtlwrap reports
the reason and still runs the program. Detection is asynchronous, so wait about half a second before
pasting. See [copy limitations](docs/limitations.md#copy-and-paste).
The current release configuration disables cgo, so those prebuilt binaries do
not include this feature.

### Arrow-key navigation

When typing Arabic or Hebrew into terminal applications (such as Claude Code, Codex CLI,
Antigravity, or Cline), physical Left Arrow and Right Arrow keys can behave
inverted because terminal line editors navigate logical buffer indices rather than
visual screen columns.

While the terminal caret is visible, rtlwrap turns each plain Left or Right
Arrow into the logical moves that reach the visually adjacent caret position on
the rendered row, so arrows move visually in Arabic, Hebrew, English, and mixed
sentences whatever the keyboard layout. Modified arrows and Option/Alt word
navigation are swapped while the caret sits in RTL text. When the caret is
unknown (hidden cursor, blank row, non-TTY output), local macOS builds with cgo
fall back to swapping while the keyboard language is Hebrew (`he`).
Use `--swap-arrows` (or `RTLWRAP_SWAP_ARROWS=1`) to swap unconditionally instead.
Use `--no-swap-arrows` (or `RTLWRAP_NO_SWAP_ARROWS=1`) to leave arrows unchanged.
Non-text TUI controls may react unexpectedly to synthesized arrow counts.
Restart the wrapped program after rebuilding.

## How it works

rtlwrap runs the program on a pseudo-terminal and feeds its output into a
virtual terminal, then re-emits each screen row with its RTL runs reshaped and
colors carried onto the reordered cells. Because the reshaping works from the
screen as it actually stands, it covers both:

- Scrolling / static output (for example `rtlwrap cat file.fa`,
  `rtlwrap git log`). Rows that scroll off the top go into your terminal's real
  scrollback, already shaped.
- Programs that repaint in place — a prompt being typed into, a status line, a
  spinner, and full-screen programs on the alternate screen. Text is reshaped
  per row, so RTL you type appears in the right order as you type it, not only
  after the program redraws the whole line.

Piping the output somewhere that is not a terminal (`rtlwrap cmd | tee log`)
falls back to shaping line by line as it streams.

Escape sequences are handled, not guessed at: those that move the cursor or
paint cells drive the virtual screen, and the ones a virtual screen cannot
reproduce — window title, clipboard, hyperlinks, mouse reporting, bracketed
paste, cursor shape — are passed to your terminal verbatim.

## Terminal compatibility

rtlwrap is for terminals that do no bidi of their own. Use it with terminals
like Ghostty, Warp, Kitty, foot, xterm, GNOME Terminal, Konsole, or VS Code's
terminal.

Do not use it with a terminal that already does its own bidi and Arabic shaping
(for example Zed's embedded terminal). There, run the program directly, without
rtlwrap. Wrapping a bidi-aware terminal reorders the text twice and scrambles
it. See [docs/limitations.md](docs/limitations.md) for the full list of known
limitations, including the monospace cell gap between joined letters.

## Limitations

rtlwrap has real, documented limits: the monospace cell gap between joined
letters, terminals that do their own bidi (do not wrap those), redraw behavior
in some programs, and Unicode edge cases. Please read
[docs/limitations.md](docs/limitations.md) before filing an issue, so you know
what is a bug and what is a known boundary.

## Contributing

If rtlwrap helped you, please leave a star. It is the simplest way to show the
project is useful and worth maintaining.

Contributions are very welcome. Bug reports, terminal compatibility notes,
better shaping coverage, and Windows support are all wanted. Open an issue to
discuss a change, or send a pull request. Please run `go vet ./...` and
`go test ./...` before submitting.

## License

MIT. See [LICENSE](LICENSE).

The font in `fonts/` is not covered by it and has [its own licenses](#required-font).
