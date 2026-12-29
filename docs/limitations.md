# Limitations & honest scope

rtlwrap is a PTY wrapper that **enables correct RTL shaping and bidirectional
rendering for terminal applications that don't support it.** It is not a claim
that RTL renders perfectly everywhere. This document lists what it does not do,
so the project's promises stay defensible.

## Rendering — not fixable by rtlwrap

- **Letters have a small gap between them (not seamlessly cursive).**
  Arabic/Persian is a cursive, *proportional* script; a terminal is a
  *fixed-cell monospace grid*. rtlwrap emits the correct joined presentation
  forms (initial/medial/final/isolated), but each glyph still gets a whole
  cell of advance, so joined letters sit adjacent rather than flowing into one
  another. This is a font + terminal rendering limit, not something a
  byte-stream transformer can close. The grid renderer does **not** fix it
  either — it's a different layer.
  - *Improves with:* a terminal with good Arabic cell handling (Kitty, foot)
    and a font designed for it (Vazirmatn, Noto Naskh Arabic).
- **Some breaks between letters are correct.** ا د ذ ر ز و and friends never
  join to their left. A gap after them is proper Persian, not a bug.

## Redraw-heavy / interactive apps

rtlwrap feeds the child's output into a virtual terminal and re-emits each row
with its RTL runs reshaped and colors remapped onto the reordered cells. That
grid renderer drives both screens:

- **The normal screen** (`rtlwrap cat file.he`, `rtlwrap git log`, program logs,
  and interactive apps that repaint in place — Claude Code, Codex CLI, spinners,
  status lines). Rows that scroll off the top are pushed through the terminal's
  top row as they leave, so they land in the real scrollback already shaped.
- **The alternate screen** (vim, less, full-screen TUIs), reshaped against the
  live grid the same way.

The scrolling line-by-line renderer is now only the fallback for a non-TTY
stdout (`rtlwrap cmd | tee log`), where there is no grid to repaint.

On the grid renderer a row whose resolved paragraph direction is RTL is
right-aligned (printed flush to the right edge), matching where a bidi-aware
renderer puts an RTL paragraph. A row that already reaches the right edge — a
full-width TUI box, for instance — has no room to shift and stays put, so text
inside such a box is still left-aligned within it. The non-TTY fallback does
not align at all.

By default the direction follows the sentence. Text starting with an RTL word is
RTL. Text starting with a Latin one is RTL too when its remaining words show an
RTL sentence, leaving out quotations, call arguments, comments, diffs and
listings (`internal/shape/direction.go`). This is a guess from the words: an
unquoted Arabic argument, as in `echo مرحبا بك`, looks like a sentence. `--rtl`
makes all text containing RTL characters RTL, code and UI rows included, and
`--auto-direction` goes by the first strong character of each row.

Except with `--auto-direction`, rows wrapped from one paragraph share a direction,
English-only ones included. The grid does not record wrapping, so a row counts as
a continuation when it is not a list item, is indented at least as far as the
paragraph, and its first word would not have fitted on the row above. A program
that wraps well short of the terminal's width is therefore still resolved row by
row. Rows already in the scrollback are not repainted, so a paragraph whose first
rows scrolled away before any RTL text arrived keeps those on the left.

The row being edited goes by its first word, so that the caret does not cross the
screen while typing. In the non-TTY
fallback, `--rtl` buffers plain text until a control/ANSI boundary or EOF;
ANSI boundaries still split shaping, so colored mixed-language sentences may
require terminal output for correct ordering.

Caret columns represent insertion boundaries, with affinity to the preceding
logical character: the cursor sits on the cell where the next character is drawn,
left of a preceding RTL character and right of a preceding LTR one. Hebrew typing
therefore advances one empty cell left of the RTL run, including typed spaces,
and a block cursor never covers the letter just typed. With a bar (I-beam)
cursor this leaves a one-cell gap left of the last Hebrew letter; the host
terminal's cursor shape is not detected. At mixed-direction boundaries, movement
follows the preceding character's resolved bidi direction. Regression coverage includes
per-keystroke Hebrew input, idle repaints, cursor movement, LTR prompts, and digits
in `internal/termstate/engine_test.go`.

Because terminal line editors (such as GNU Readline, Zsh ZLE, or CLI prompts) process
arrow keys logically rather than visually, Left Arrow (`\x1b[D`) triggers `backward-char`
(decrementing the buffer index toward 0) and Right Arrow (`\x1b[C`) triggers `forward-char`
(incrementing the buffer index). In an RTL run, index 0 is on the right and index N is
on the left, so untransformed logical backward moves the visual cursor right and logical
forward moves the visual cursor left.

While the caret is visible, rtlwrap translates each plain Left/Right Arrow into
the number of logical moves that reaches the visually nearest caret position in
that direction on the last rendered frame. This assumes the child moves one
character per logical arrow (no soft-wrapped input) and that the
caret it shows is the insertion point. Keys repeated before the child's response renders continue from the predicted position.
Run boundaries map directly to their glyph's visual column. At visual edges, outward
arrows are suppressed so child line editors do not jump to disjoint buffer positions,
except at the start or end of the text, where they pass through to leave the row.
Modified arrows and Option/Alt word jumps are only swapped while the caret sits
in RTL text; rtlwrap cannot infer application-specific word boundaries. When the
caret is unknown (hidden cursor as in TUIs drawing their own caret, blank row,
non-TTY output), local macOS builds with cgo fall back to the keyboard language:
swap while it is Hebrew. rtlwrap cannot distinguish text editing from other
arrow-controlled TUI actions. Use `--no-swap-arrows` (or
`RTLWRAP_NO_SWAP_ARROWS=1`) to leave arrows unchanged, or `--swap-arrows` (or
`RTLWRAP_SWAP_ARROWS=1`) to swap unconditionally on any build.

Braille patterns (U+2800–U+28FF) are resolved as neutral graphics when choosing
row direction and bidi runs, and are then emitted unchanged. Terminal programs
use them for spinners, charts, and animations; Codex animates dots in blank
cells, including the cell between its `›` prompt and typed text. As strong LTR
characters, those dots flipped the row direction between animation frames and
moved the caret from one side of the screen to the other. Actual Braille text is
therefore laid out like punctuation rather than as an LTR run. Rebuild and
restart the wrapper before
checking a renderer change in Warp; existing processes keep their old code.

During grid updates, cursor hiding, painting, final positioning, and restoration
are emitted in the same write. There is no quiet-period timer: continuous status
updates must not keep the cursor hidden between repaints. Application-requested
cursor hiding is preserved; shutdown restores the cursor immediately.

Synchronized-output markers (`CSI ?2026 h/l`) defer grid painting inside rtlwrap
until the end marker, then render the completed grid and final cursor position.
Markers are also forwarded to the host terminal. This prevents separate PTY
reads within a Codex redraw from producing intermediate RTL layouts even when
the host does not honor synchronized output. A missing end marker releases the
pending frame after one second or at EOF; application-requested cursor hiding
is preserved until shutdown. Programs without these markers continue rendering
on each write. Regression coverage is in `internal/wrap/dispatch_test.go`.

A table drawn with box lines runs from right to left when its header is Arabic
(when it mixes languages, the other cells decide); quoted labels do not count. Its
position on the screen does not change. Tables with merged cells, ASCII `|` tables
and everything under `--auto-direction` keep the program's column order. A table
copied after its rows have left the store, or from another session, comes back
with its columns in the order shown.

A row framed by table lines keeps its borders; each cell is
shaped, and right-aligned when it is RTL, on its own.

Numbers with their signs, ranges, dates and arithmetic, and code tokens such as
`foo()` or `/usr/bin`, are ordered as single units, which departs from the
Unicode algorithm on purpose. In right-to-left text a forward arrow (`→`) is
drawn as `←` unless the row shows other arrows; copying restores the original
when the row is still in the store. A left arrow (`←`) between spaces separates
the steps of a path in an Arabic row, so `Settings ← General` reads from right to
left; the algorithm would keep it left to right, with the arrow pointing back at
the previous step. Rows outside an Arabic paragraph, rows that also show another
arrow, and mostly English sentences are left alone. An assignment such as `x ← 5`
inside an Arabic sentence cannot be told from a path and is ordered like one.

**Remaining gaps:**

- **Anchoring to the current line** relies on a cursor-position report
  (`ESC [ 6 n`) at startup. A terminal that does not answer within 250 ms leaves
  rtlwrap anchored at the top row, and output can then paint over lines the
  shell had already printed.
- **On resize**, rtlwrap takes the reflowed grid as already on screen instead of
  repainting it. Apps repaint themselves on SIGWINCH; one that does not can be
  left showing stale rows until its next redraw.
- **Escape sequences the grid cannot reproduce** (window title, OSC 52
  clipboard, hyperlinks, mouse reporting, focus reporting, bracketed paste,
  cursor shape, synchronized output) are forwarded to the terminal verbatim. Anything outside that
  list that a real terminal would act on — and rtlwrap's virtual terminal does
  not implement — is still dropped.
- **Symptom in the non-TTY fallback:** a partial RTL line with no trailing
  newline is held until the next read or EOF (so a word split across two PTY
  reads still joins as one line).

## Mid-line color inside an RTL run

- A color change **inside** a single Persian word splits shaping at the escape
  sequence, so that word may shape per-segment in the non-TTY fallback. On the
  grid renderer the row is reshaped from cells, so mid-word color is fine.

## Copy and paste

Ordinary terminal selection copies the visual character order emitted by
rtlwrap, not the original text. Pasting that into an RTL-aware application can
therefore display Hebrew backwards. Input pasted into rtlwrap is unchanged.

On macOS, clipboard restoration is enabled by default and restores matching selections
using original rendered-row text and its visual-to-logical mapping. It requires
a local cgo-enabled build and terminal stdin/stdout. It does not receive the
terminal's selection or Copy event: it polls clipboard changes while the
hosting terminal application is in the foreground.

The terminal must be identifiable in rtlwrap's process ancestry. Supported host
identifiers cover Terminal.app, iTerm2, Warp, Ghostty, Kitty, and Alacritty.
Detached multiplexers and other embedded terminals may not retain a supported
ancestor; in that case rtlwrap reports that restoration is unavailable and
still starts the child. `--no-restore-copy` disables the watcher. The explicit
`--restore-copy` flag remains available when restoration must be required;
that flag fails before starting the child if restoration cannot start.

- Only recently retained rows can be restored, including rows that entered
  scrollback. The cache holds at most 512 unique rows; older output expires.
- Partial selections must map to a contiguous original character range. Unknown
  text, conflicting matches, and selections that could already be original text
  are left unchanged. Multiline selections are matched row by row; they do not
  reconstruct logical paragraphs across terminal wrapping or rectangular
  selections.
- A line holding Arabic presentation forms that no retained row matches is
  recomputed instead: exact for plain Arabic, a best guess for a line mixing
  directions. Its table cells may differ from the source in padding.
- Foreground application checks do not identify the terminal tab or the source
  of a clipboard write. Identical text copied in another tab can match cached
  output. Run only one restoration-enabled wrapper per terminal application to
  avoid competing clipboard watchers.
- Polling and replacement are asynchronous. An immediate paste can beat
  restoration. Copying after the wrapped program exits is not corrected.
- Only a single item containing plain-text representations is eligible.
  Rich text, images, file lists, and other clipboard types are skipped.
  Clipboard access denied by macOS prevents restoration.

## Unicode edge cases

- **Emoji, ZWJ sequences, combining marks** are preserved (not dropped or
  reordered into the RTL run), but exhaustive correctness across every emoji
  ZWJ family and combining-mark stack is not guaranteed. Covered by tests for
  the common cases only.

## Terminals that do their own bidi — do NOT wrap them

rtlwrap emits text **already reordered** to visual order with joined
presentation forms. That is correct for a terminal that prints cells
left-to-right as-is. A terminal that runs its **own** Unicode bidi + Arabic
shaping will reorder rtlwrap's already-visual output a **second** time, and the
two reorderings scramble the result (letters and words out of order, joins
broken).

- **Known bidi-aware: Zed's embedded terminal** (it reuses the code editor's
  RTL-aware text pipeline). Some iTerm2 / Kitty configurations also attempt it.
  In these, run the program **directly** (e.g. plain `claude`) — the terminal
  already shapes RTL, so rtlwrap is not needed and actively hurts.
- **Known dumb (use rtlwrap here): Ghostty, Warp, foot, xterm, GNOME Terminal,
  Konsole, VS Code's terminal.** These do no bidi, so rtlwrap's visual output
  renders correctly.
- **Warp punctuation:** releases up to autumn 2026 mirrored paired punctuation
  themselves. Current ones do not; set `RTLWRAP_PREMIRROR=1` for an old one.
- There is **no reliable auto-detection** of a terminal's bidi support, so
  rtlwrap cannot disable itself. Pick the wrapper based on the terminal.
