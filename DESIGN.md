# Scribe design

The landing page (`app/site/`) and anything new on the web follow this. The session-keys demo (`app/web-demo/`) keeps its own warm "tavern" look on purpose: it plays the part of a third-party dApp.

## Direction

Dark, quiet, technical. Near-black ground, one mint accent, large clean type, and the terminal as the hero object. The decoration is a halftone dot field drawn on a canvas (a "printed" texture that fits a tool called Scribe) and dot-matrix glyphs on the feature cards. Everything shown is real output; the design never fakes data.

Reference for mood only (no brand, copy or assets taken): dark AI-product sites with a mint accent, halftone hero art and numbered pillar cards.

## Color (one theme: dark)

| Token | Value | Role |
|---|---|---|
| `--bg` | `#0b0d0c` | page ground |
| `--panel` | `#111413` | cards, terminal body |
| `--panel-2` | `#161a18` | terminal title bar, hover |
| `--line` | `#232927` | borders, dividers |
| `--ink` | `#eef3ef` | headings, primary text |
| `--muted` | `#9aa59f` | body text, captions (contrast 7.4:1 on `--bg`) |
| `--dim` | `#66706b` | labels, prompts (contrast 3.9:1; large or non-essential text only) |
| `--mint` | `#5fe3b1` | accent: primary button, links, `$` prompt, "OK" |
| `--mint-ink` | `#04140d` | text on mint |
| `--warn` | `#f2c14e` | `[!]` warnings in terminal output |
| `--bad` | `#ff7a6b` | `[!!]` warnings, refusals, non-zero exits |
| `--info` | `#7fb8ff` | `[i]` notes, gas numbers |

The page has no light theme; `color-scheme: dark` is set so form controls and scrollbars match.

## Type

- Sans: `"Inter", system-ui, -apple-system, "Segoe UI", sans-serif` (system font; nothing is downloaded).
- Mono: `ui-monospace, "SF Mono", "JetBrains Mono", Menlo, Consolas, monospace`.
- Scale: hero `clamp(2.6rem, 7vw, 5.6rem)` / 0.98, weight 600, tracking −0.035em, upper case; h2 `clamp(1.8rem, 3.6vw, 2.8rem)` / 1.1; h3 1.25rem; body 1rem / 1.6; small 0.875rem; eyebrow 0.78rem upper case, tracking 0.08em, mint.
- Terminal text 13.5px / 1.6 (12px under 600px wide).

## Space, radius, depth

- Spacing steps: 4, 8, 12, 16, 24, 32, 48, 72, 112 px. Sections are 112 px apart on desktop, 72 px on phones.
- Content width 1200 px with 24 px side padding.
- Radius: 6 px buttons and chips, 14 px cards and the terminal, 999 px pills.
- No drop shadows; depth comes from borders and a 1-step lighter panel.

## Components

- **Buttons:** primary = mint fill, `--mint-ink` text, upper case 0.85rem, ↗ arrow; secondary = 1 px `--line` border, ink text. Focus: 2 px mint outline, 3 px offset.
- **Install chip:** mono command in a bordered pill with a Copy button that says "Copied" for 1.5 s.
- **Stat:** big number (clamp 3–5.5rem, weight 500) and a caption with a mint dot.
- **Feature card:** `[01]` index, a dot-matrix glyph (CSS grid of dots), title, one line, "See it run →" link.
- **Terminal:** a window with three dots and a title, tab buttons (`role="tab"`), a body that types commands at 28 ms per character and prints output line by line, a footer with Replay and Pause. With reduced motion, the full transcript shows at once.
- **Table:** gas table with mono numbers aligned right and a headroom bar.
- **Status row:** a ✓ (mint) or ◌ (warn) mark, what it is, and the evidence link.

## Motion

- Terminal typing and line reveal; halftone dots drift slowly (under 0.2 px per frame).
- Sections fade up 12 px once when scrolled into view.
- All of it is off under `prefers-reduced-motion: reduce`.
