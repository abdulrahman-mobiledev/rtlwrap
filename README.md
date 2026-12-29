# rtlwrap

Correct RTL (Persian, Arabic, Hebrew) text in any terminal application.

No patches. No plugins. No changes to the application or terminal.

Many terminal applications display Persian, Arabic, and Hebrew backwards or with broken letter joining because most terminals do not implement Unicode bidirectional rendering.

rtlwrap fixes this by sitting between the application and your terminal. It works without modifying either one.

[بالعربي](#التسطيب-بالعربي)

![The same Arabic text in Warp without and with rtlwrap](pics/ArabicDemo.png)

The same text in Warp. **Left:** without `rtlwrap`, Arabic letters run backwards
and do not join. **Right:** with it, the text reads correctly, the table keeps
its borders, and numbers and code stay as written. (The picture is from an
earlier version: the columns of an Arabic table now start at the right.)

## Install

On a Mac with [Warp](https://www.warp.dev), paste this into the terminal:

```sh
curl -fsSL https://raw.githubusercontent.com/abdulrahman-mobiledev/rtlwrap/main/install.sh | sh
```

Open a new tab and type `claude` as usual. Arabic now works by default, with no
need to type `rtlwrap`.

The installer:

- puts the program in `~/.local/bin/rtlwrap`;
- installs the **Cairo Code** font and selects it in Warp;
- adds a few lines to your shell file (`~/.zshrc`, or `~/.bash_profile` for bash)
  so that `claude` and `codex` run through `rtlwrap` in Warp. Scripts, pipes and
  other terminals are not affected.

It keeps a copy of each settings file it changes, ending in `.before-rtlwrap`.
It needs macOS 13 or later, and has been tested on Apple silicon only.

**Update:** run the same command again, then restart any open `claude`.

**Uninstall:** this puts your font and shell file back as they were.

```sh
~/.local/bin/rtlwrap --uninstall
```

If the font does not change after installing, quit Warp and open it again. Warp
draws tab titles in its own font and has no setting for it, so Cairo Code appears
everywhere except there.

### Horizontal tabs instead of vertical

To move Warp's tabs from the side back to the top:

1. Open **Settings → Appearance → Tabs**.
2. Turn off **Use vertical tab layout**.

Or let the installer do it:

```sh
curl -fsSL https://raw.githubusercontent.com/abdulrahman-mobiledev/rtlwrap/main/install.sh | sh -s -- --horizontal-tabs
```

### Build from source

For Linux, or to change the code. You need [Go](https://go.dev/dl/), and on macOS
the Xcode command line tools.

```sh
git clone https://github.com/abdulrahman-mobiledev/rtlwrap.git
cd rtlwrap
go build -o rtlwrap ./cmd/rtlwrap
./rtlwrap claude
```

`./rtlwrap --setup` then does what the installer does, using this copy of the
program. `go install` does not work with this fork's address, because the module
keeps its original name.

## التسطيب بالعربي

<div dir="rtl">

البرنامج ده بيخلّي العربي يظهر صح في Claude Code جوه Warp على الماك: الكلام والجداول والأرقام والنسخ.

**التسطيب:** انسخ السطر ده في Warp ودوس Enter:

</div>

```sh
curl -fsSL https://raw.githubusercontent.com/abdulrahman-mobiledev/rtlwrap/main/install.sh | sh
```

<div dir="rtl">

بعدها افتح تاب جديد واكتب `claude` زي ما انت متعود. الخط والإعدادات بيتظبطوا لوحدهم.

- **التحديث:** شغّل نفس السطر تاني، واقفل `claude` وافتحه.
- **الإزالة:** شغّل `~/.local/bin/rtlwrap --uninstall` وكل حاجة ترجع زي ما كانت.
- **الخط ما اتغيرش؟** اقفل Warp وافتحه تاني.
- **التابات فوق بدل الجنب:** من Settings ← Appearance ← Tabs، اقفل **Use vertical tab layout**.
- **النسخ:** استنى نص ثانية بين النسخ واللصق.

</div>

## About this fork

Based on [ofirmgr/rtlwrap](https://github.com/ofirmgr/rtlwrap), itself a fork of
[Har2yQn78/rtlwrap](https://github.com/Har2yQn78/rtlwrap). It concentrates on
Arabic in Claude Code on Warp for macOS, which is where it has been tested:

- **Tables** with Arabic headers run from right to left, first column at the right;
  tables with English headers stay as they are. Each cell is laid out on its own,
  and lam-alef (لا), emoji and diacritics no longer shift the row.
- **Copying** gives back the original text for lines containing لا, for part of a
  line, and for several lines at once.
- **Numbers and code** stay in one piece inside Arabic: `20-30`, `2026-12-24`,
  `100%`, `+20`, `foo()`, `/usr/bin`, `--flag`.
- **Brackets** are no longer reversed in current Warp releases.
- **Arrows** such as `→` point the way the Arabic text reads, and the steps of a
  path such as `Settings ← General ← About` in an Arabic sentence follow each other
  from right to left. English lines, code and copied text are not touched.
- **Left and Right keys** cross لا and emoji as one character.

- **Sentences that open in English**, such as `CBOR parser مكتوب بالإيد`, read
  right to left, and every row of a wrapped sentence stays on the same side.

Two defaults differ from ofirmgr's version: direction follows the language of the
sentence (`--rtl` forces RTL), and the keyboard-language label is off.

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

## Font

`rtlwrap` puts the letters in the right order; the font draws them. The installer
includes **Cairo Code**, made for this project: the Arabic of
[Cairo](https://fonts.google.com/specimen/Cairo) fitted to a terminal's fixed
letter width, with the Latin letters of Hack. Cairo itself is not fixed-width, so
its letters would overlap or leave gaps in a terminal.

To use it elsewhere, open [`fonts/Cairo-Code.ttf`](fonts/Cairo-Code.ttf) to install
it and choose `Cairo Code` in your terminal's settings. [`fonts/build.py`](fonts/build.py)
shows how it is made.

It builds on [Vazir Code Hack](https://github.com/rastikerdar/vazir-code-font) by
Saber Rastikerdar. See the licenses of [Cairo](fonts/LICENSE-Cairo.txt),
[Hack](fonts/LICENSE-Hack.md) and [Vazir Code](fonts/LICENSE-Vazir-Code.txt).

## Usage

After installing, `claude` and `codex` need nothing more. For any other command,
put `rtlwrap` in front of it:

```sh
rtlwrap <program> [args...]
```

Examples:

```sh
rtlwrap git log
rtlwrap antigravity
```

Everything the program prints is reshaped. What you type is sent through
untouched, except the arrow keys [described below](#arrow-key-navigation).

A running program keeps the version it started with: restart it after updating.

### Text direction

Direction follows the sentence, not only its first word. An Arabic sentence is
right-aligned even when it opens with an English name, and a sentence wrapped
over several rows keeps one direction. English sentences quoting an Arabic word,
code, diffs and file listings stay on the left. So does a line you are typing, if
it starts in English: it turns around once sent, not under the caret.

Two options change this:

```sh
rtlwrap --rtl claude             # every sentence containing Arabic or Hebrew
rtlwrap --auto-direction claude  # each row by its first word, as before
```

`--rtl` also turns around code and UI rows that merely contain an Arabic word. See
[rendering limits](docs/limitations.md#redraw-heavy--interactive-apps).

### Copy original text on macOS

Terminal selection normally copies rtlwrap's visual character order, which
appears reversed when pasted into an application with native RTL support.
On macOS, rtlwrap restores the original text automatically.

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
Building without cgo leaves this feature out.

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

The font in `fonts/` is not covered by it and has [its own licenses](#font).
