# permission-gate header icon — license-driven deviation

Upstream's demo passes `Icon name="figma"` at its default 14px size
(`components/permission-gate.html:319`, `icons.tsx:91,131`). MIT covers
the source code, not the trademark, so the native header uses a neutral
14px frame glyph in the same 32px tile; its 0.8px stroke was chosen to
match the filled mark's ~70px ink inside a 16px box, not to copy its
shape. Ink is counted inside that box around each glyph centre; the
Figma word in the title/subtitle is unchanged.

| Style / mode | Upstream | Native | Upstream ink | Native ink |
| --- | --- | --- | --- | --- |
| soft / light | 14px filled brand mark | 14px neutral frame | 70 px | 64 px |
| soft / dark | 14px filled brand mark | 14px neutral frame | 70 px | 64 px |
| blueprint / light | 14px filled brand mark | 14px neutral frame | 70 px | 72 px |
| blueprint / dark | 14px filled brand mark | 14px neutral frame | 70 px | 64 px |
| studio / light | 14px filled brand mark | 14px neutral frame | 70 px | 64 px |
| studio / dark | 14px filled brand mark | 14px neutral frame | 66 px | 72 px |

Crops are paired upstream/native from the frozen reference and native
shots; see `header-icon-evidence.png`.
