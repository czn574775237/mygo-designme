# tooltip parity

Upstream/Solid 2 template:
`web/src/components/tooltip/{Tooltip.tsx,tooltip.css,Demo.tsx}` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- Bar: `Surface`, 40px high, 5px padding, 2px gaps, `RadiusPill`; Blueprint
  square with a hairline shadow; Studio's `0 0 0 1px Hair + contact shadow`
  (`tooltip.css`).
- Dividers: 1px `Line`, 18px high, `Space1` side margins; Studio at 50%.
- 30px tools with a 14px line icon and the quiet `Row` hover; 30px avatars
  with a 28px round initials badge.
- Avatar fills and inks: `--dm-av-l` `#834ff5`/white and `--dm-av-b`
  `#126fe6`/white, plus the other six upstream avatar keys.
- Tips: 12px text, 6/9 padding, `RadiusSm`, shortcut chip at 14% of the tip
  ink. Light Soft/Blueprint tips are white with the upstream hairline and
  6/16 shadow (upstream's light `--dm-tip-bg` is white); dark tips are
  `#3d3d3b`; Studio uses its white/`#1f1f1f` variants.
- Person card: 230px (Studio 246px), `Space3` padding (Studio 16px), 34px
  initials badge, 13px name, 12px muted role, 12px `FG2` status. Studio's foot
  strip is `#fafafa`/`#181818` under a hairline.
- Demo copy: Undo `⌘Z`, Comment `C`, Ask agent "Ask the agent" `⌘J`, Share
  "Share with your team"; Maya Kim / Design lead / "Editing Pricing, frame 2";
  Design agent / Working for Maya / "Auditing contrast, 2 of 6 checks". The
  settled demo opens the Ask tip (`OpenTip: "ask"`), matching the Solid demo.

## Honest gaps

- The upstream demo's first avatar is a portrait photograph (`MK-g03`). The
  native port draws the initials `MK` on the avatar's upstream violet fill
  instead; DesignMe photographs are not copied.
- The first tip and the person card appear at once on hover. Upstream waits a
  moment for the first tip and `cardDelay` (300ms) for the card, then follows
  the pointer instantly between buttons.
- Tips are anchored under their own button, not to the pointer, and the card
  is centred under its avatar. Upstream floats the tip at the pointer, places
  the card under or over the avatar to stay in the window, and follows the
  avatar while it shows.
- Studio's gliding hover highlight (`useHoverGlide`) is not reproduced; tip
  and card use the shared reveal transition.
- The working agent's four dots are static; upstream animates the Think dots
  and shimmers the status line.
- Upstream's card can be right-aligned at the window edge; the native card
  uses a fixed centring offset and assumes room underneath.

## Icons

`undo`, `edit`, `spark` and `users` are package-local line paths. No upstream
artwork is copied.
