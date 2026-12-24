"""Fit a proportional Arabic font to a terminal's fixed cell.

The Latin letters, digits and box drawing come from the template font, and the
Arabic from the source font: each contextual form is scaled into one cell, and
its joining strokes are extended to the cell's edges.

    pip install fonttools uharfbuzz
    python build.py Cairo.ttf Vazir-Code-Hack.ttf "Cairo Code" Cairo-Code.ttf 500

Cairo:            https://github.com/google/fonts/tree/main/ofl/cairo
Vazir Code Hack:  https://github.com/rastikerdar/vazir-code-font/releases/tag/v1.1.2
"""
import sys, unicodedata
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.cu2quPen import Cu2QuPen
import uharfbuzz as hb
src, template, name, out = sys.argv[1:5]
wght = float(sys.argv[5]) if len(sys.argv) > 5 else 400
f = TTFont(src)
if 'fvar' in f:
    loc = {a.axisTag: min(max(wght, a.minValue), a.maxValue) if a.axisTag == 'wght' else a.defaultValue for a in f['fvar'].axes}
    f = instancer.instantiateVariableFont(f, loc)
tmp = out + '.tmp'; f.save(tmp)
face = hb.Face(hb.Blob.from_file_path(tmp)); hf = hb.Font(face)
gs = f.getGlyphSet(); order = f.getGlyphOrder(); upem = f['head'].unitsPerEm
T = TTFont(template); tc = T.getBestCmap(); CELL = T['hmtx'][tc[ord('m')]][0]; U = T['head'].unitsPerEm
def shape(text):
    b = hb.Buffer(); b.add_str(text); b.direction = 'rtl'; b.script = 'Arab'; b.language = 'ar'
    hb.shape(hf, b, {'liga': False, 'dlig': False, 'calt': False, 'kern': False})
    x = 0; res = []
    for i, p in zip(b.glyph_infos, b.glyph_positions):
        res.append((order[i.codepoint], x + p.x_offset, p.y_offset)); x += p.x_advance
    return res, x
def draw(parts, pen, s=1, sx=1, dx=0):
    for g, x, y in parts:
        r = DecomposingRecordingPen(gs); gs[g].draw(r)
        r.replay(TransformPen(pen, (s*sx, 0, 0, s, (x*s)*sx+dx, y*s)))
def bounds(parts):
    b = BoundsPen(None); draw(parts, b); return b.bounds
# The template has no lam-alef ligatures; terminals then borrow another font's.
for cp in range(0xFEF5, 0xFEFD):
    if cp not in tc:
        n = f'uni{cp:04X}'; T.setGlyphOrder(T.getGlyphOrder() + [n]); T['glyf'][n] = TTGlyphPen(None).glyph(); T['hmtx'][n] = (CELL, 0)
        for t in T['cmap'].tables:
            if t.isUnicode() and t.format in (4, 12): t.cmap[cp] = n
tc = T.getBestCmap()
ZWJ = '\u200d'; forms = {}
for cp in list(range(0xFB50, 0xFC00)) + list(range(0xFE80, 0xFEFD)):
    if cp not in tc: continue
    d = unicodedata.decomposition(chr(cp)).split()
    if len(d) < 2: continue
    base = ''.join(chr(int(h, 16)) for h in d[1:]); k = d[0]
    if any(ord(c) not in f.getBestCmap() for c in base): continue
    forms[cp] = ((ZWJ if k in ('<final>', '<medial>') else '') + base + (ZWJ if k in ('<initial>', '<medial>') else ''), k)
for cp in list(range(0x621, 0x63B)) + list(range(0x641, 0x64B)) + [0x67E, 0x686, 0x698, 0x6A9, 0x6AF, 0x6CC]:
    if cp in tc and cp in f.getBestCmap(): forms[cp] = (chr(cp), '<isolated>')
for cp in list(range(0x660, 0x66B)) + [0x60C, 0x61B, 0x61F]:
    if cp in tc and cp in f.getBestCmap(): forms[cp] = (chr(cp), '<isolated>')
data = {cp: (*shape(t), k) for cp, (t, k) in forms.items()}
k0 = U / upem
core = [(bounds(p), a) for cp, (p, a, k) in data.items() if (0xFE80 <= cp <= 0xFEFC or 0x621 <= cp <= 0x64A) and bounds(p)]
low = min(b[1] for b, a in core) * k0; high = max(b[3] for b, a in core) * k0
adv = sorted(a * k0 for b, a in core); mid = adv[len(adv) // 2]
s = min(1.2, CELL * 1.42 / mid, .40 * U / -low, 1.02 * U / high) * k0
tat = bounds(shape('\u0640')[0]); jy0, jy1 = tat[1] * s, tat[3] * s
done = set()
for cp, (parts, advance, kind) in data.items():
    b = bounds(parts)
    if not b: continue
    gname = tc[cp]
    if gname in done:  # shared by another code point with the same shape
        continue
    left = kind in ('<initial>', '<medial>'); right = kind in ('<final>', '<medial>')
    x0, x1 = b[0] * s, b[2] * s; ink = x1 - x0
    # A joined side ends at the advance edge, a free side at its outline.
    lo = 0 if left else x0; hi = advance * s if right else x1; w = hi - lo
    room = CELL - (0 if left else 70) - (0 if right else 70)
    sx = min(1, room / w) if w > 0 else 1
    if left and right: off = (CELL - w * sx) / 2
    elif left: off = max(0, (CELL - w * sx) * .45)
    elif right: off = min(CELL - w * sx, (CELL - w * sx) * .55)
    else: off = (CELL - w * sx) / 2
    pen = TTGlyphPen(None); q = Cu2QuPen(pen, 1.0, reverse_direction=not ('glyf' in f))
    draw(parts, q, s, sx, off - lo * sx)
    def bar(a, z):
        if z - a > 4:
            for i, pt in enumerate([(a, jy0), (a, jy1), (z, jy1), (z, jy0)]): (pen.moveTo if i == 0 else pen.lineTo)((round(pt[0]), round(pt[1])))
            pen.closePath()
    ov = 24
    if left: bar(-12, off + ov)
    if right: bar(off + w * sx - ov, CELL + 12)
    g = pen.glyph(); T['glyf'][gname] = g; g.recalcBounds(T['glyf']); T['hmtx'][gname] = (CELL, getattr(g, 'xMin', 0) or 0); done.add(gname)
if 0x640 in tc:
    pen = TTGlyphPen(None)
    for i, pt in enumerate([(-12, jy0), (-12, jy1), (CELL + 12, jy1), (CELL + 12, jy0)]): (pen.moveTo if i == 0 else pen.lineTo)((round(pt[0]), round(pt[1])))
    pen.closePath(); T['glyf'][tc[0x640]] = pen.glyph(); T['hmtx'][tc[0x640]] = (CELL, -12)
for t in ('GSUB', 'GPOS', 'GDEF', 'FFTM', 'fpgm', 'prep', 'cvt ', 'gasp', 'kern'):
    if t in T: del T[t]
for g in T['glyf'].glyphs.values():
    if hasattr(g, 'program'): g.removeHinting()
for r in list(T['name'].names):
    if r.nameID in (1, 4, 16): T['name'].setName(name, r.nameID, r.platformID, r.platEncID, r.langID)
    elif r.nameID == 6: T['name'].setName(name.replace(' ', ''), 6, r.platformID, r.platEncID, r.langID)
    elif r.nameID == 3: T['name'].setName(name + ' preview', 3, r.platformID, r.platEncID, r.langID)
for r in list(T['name'].names):
    text = {0: 'Arabic: Copyright 2009 The Cairo Project Authors (https://github.com/Gue3bara/Cairo). '
               'Latin: Copyright 2018 Source Foundry Authors (Hack); Copyright 2003 Bitstream, Inc. '
               'Assembled on Vazir Code Hack by Saber Rastikerdar.',
            5: 'Version 1.0', 13: 'See LICENSE-Cairo.txt, LICENSE-Hack.md and LICENSE-Vazir-Code.txt beside this font.'}.get(r.nameID)
    if text and 'Cairo' in name: T['name'].setName(text, r.nameID, r.platformID, r.platEncID, r.langID)
for r in T['name'].names:
    if r.nameID in (2, 17): T['name'].setName('Regular', r.nameID, r.platformID, r.platEncID, r.langID)
T['post'].isFixedPitch = 1; T['OS/2'].panose.bProportion = 9; T['OS/2'].xAvgCharWidth = CELL
T.save(out); print(f'{name:28} glyphs {len(done)} scale {s/k0:.2f} join {jy0:.0f}..{jy1:.0f}')
