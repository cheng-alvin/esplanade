# Esplanade design system

The visual language for Esplanade's web surfaces, implemented in
[`@esplanade/ui`](./README.md). Esplanade is a local-first device continuity
layer — file and photo transfer, clipboard sync, and device status across the
devices you own. The interface is built to match that product: quiet, flat,
and out of the way.

The language is distilled from an Ollama-style monochrome reference — pure
white, grayscale, pill geometry, zero shadows — applied to Esplanade's own
product with no borrowed branding or imagery. A small set of functional colors
(a blue focus ring and red for form errors) extends that base without adding
decoration.

## 1. Visual theme & atmosphere

Esplanade's web presence is radical restraint: a pure-white canvas where
content sits directly on the page with hairline borders and no decoration.
Nothing floats, nothing glows, nothing bounces. The interface should feel
like a well-made physical object — every element earns its place, and empty
space is treated as a feature, not a gap to be filled.

The palette is monochrome plus two functional colors: a blue focus ring and
red for form errors. Nothing else is chromatic — there is no brand color, no
status green, no decoration. This matters for Esplanade specifically:
transfers, devices, and clipboard content are the color. The chrome around
them stays neutral.

Geometry comes in three shapes. Interactive elements are pills (9999px
radius). Cards are squircles (28px radius, 52px where squircles render).
Filled surfaces — fields, code blocks, highlight boxes — are squircles
(12px radius, 22px where squircles render). Every rounded corner that isn't
a pill is a squircle. Elements that are neither pill, card, nor filled
surface use square corners.

**Key characteristics:**

- Pure white canvas, monochrome plus two functional colors — a blue focus
  ring and red form errors, nothing else
- Three shapes: pills (9999px) for controls, squircle cards (28px / 52px)
  for containers, squircle surfaces (12px / 22px) for fields and code
- Zero shadows anywhere — depth comes from borders, background shifts, and
  filled surfaces
- 1px hairline borders or a grey filled surface as containment; filled
  surfaces carry a transparent 1px border so forced-colors mode can draw one
- Instant interactions — no transitions, no hover animations
- Weight restraint: 400 for body, 500 for emphasis; nothing heavier
- Low content density with generous, deliberate whitespace

## 2. Color palette & roles

Every color is a CSS custom property defined in
[`tokens.css`](./src/styles/tokens.css). Never hard-code hex values in
application CSS — always reference the variable, so forced-colors and future
theme changes keep working.

### Core neutrals

| Role | Hex | Variable | Use |
| --- | --- | --- | --- |
| Text (primary) | `#171717` | `--color-text` | Headings, body text, primary links, black-pill button background |
| Text (secondary) | `#262626` | `--color-text-secondary` | Button text on gray fills; primary-button hover state |
| Text (button) | `#404040` | `--color-text-button` | Text on white-surface (outline) buttons |
| Text (muted) | `#737373` | `--color-text-muted` | Secondary copy, hints, captions, blockquotes, list markers |
| Text (subtle) | `#a3a3a3` | `--color-text-subtle` | Placeholders and disabled input text only — fails contrast for real text |
| Border | `#e5e5e5` | `--color-border` | Hairline borders on cards and disclosures, blockquotes, rules |
| Border (strong) | `#d4d4d4` | `--color-border-strong` | Outline-button borders |

### Surfaces & fills

| Role | Hex | Variable | Use |
| --- | --- | --- | --- |
| Surface | `#ffffff` | `--color-surface` | Page background, cards — pure white, never off-white |
| Surface (subtle) | `#fafafa` | `--color-surface-subtle` | Hover fill for ghost and outline buttons |
| Surface (filled) | `#f5f5f5` | `--color-surface-filled` | Form fields, code blocks, highlight boxes — grey, no visible border |
| Fill | `#e5e5e5` | `--color-fill` | Secondary-button background; `mark` highlight |
| Fill (hover) | `#dcdcdc` | `--color-fill-hover` | Secondary-button hover background |

### Functional colors

| Role | Value | Variable | Use |
| --- | --- | --- | --- |
| Focus ring | `rgb(59 130 246)` | `--color-focus` | Focus outline (`:focus-visible`, via `reset.css`) |
| Error text | `#d42422` | `--color-error` | Form error messages only |
| Error border | `#ee7b7a` | `--color-error-border` | Outline on an invalid field |

The focus ring and the form-error colors are the only non-gray colors in the
system. Neither is used for links, buttons, badges, or decoration, and red is
reserved for form errors — never for anything else. If a design needs a
third color, the design is wrong for Esplanade.

### Gradients

**None.** Separation comes from flat color blocks and single-pixel borders.
This is a deliberate, philosophical choice, not an omission.

## 3. Typography

### Font families

Esplanade deliberately keeps native system font stacks — there are no
packaged fonts, no downloads, and no rounded display face. The Ollama-style
reference uses a rounded system font for headlines; Esplanade does not adopt
that. Fonts were already settled for this project, and native stacks keep the
kit local-first in spirit as well as function: zero network requests, zero
licensing, and text that renders like the platform it runs on. The rounded
letterforms of the reference are explicitly **not** part of the borrowed
language — the geometry (pills, hairlines, flatness) is.

```text
--font-sans: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica,
  Arial, sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol"
--font-mono: ui-monospace, "SF Mono", "Cascadia Mono", Menlo, Consolas, monospace
```

The monospace face is for technical content — device identifiers, addresses,
commands, keyboard shortcuts — not for personality.

### Scale

| Role | Size | Line height | Weight | Notes |
| --- | --- | --- | --- | --- |
| Heading 1 | 3rem (48px) | 1 | 500 | Page titles, hero headlines |
| Heading 2 | 2.25rem (36px) | 1.11 | 500 | Section headings |
| Heading 3 | 1.875rem (30px) | 1.2 | 500 | Card and sub-section titles |
| Heading 4 | 1.5rem (24px) | 1.33 | 500 | Minor headings |
| Heading 5 | 1.125rem (18px) | 1.5 | 500 | Small headings |
| Heading 6 | 1rem (16px) | 1.5 | 500 | Smallest heading |
| Body | 1rem (16px) | 1.5 | 400 | Default text; `1.6` inside prose |
| Button (md) | 1.125rem (18px) | 1.5 | 500 | Slightly larger than body, medium weight |
| Button (sm) | 0.875rem (14px) | 1.5 | 500 | Compact contexts |
| Label | 0.875rem (14px) | — | 500 | Form labels |
| Hint | 0.8125rem (13px) | — | 400 | Field helper text |
| Error | 0.875rem (14px) | — | 400 | Field error message |
| Caption / code | 0.875rem (14px) | 1.6 | 400 | Prose figures, fenced code |
| Monospace body | 0.9em of context | — | 400 | `Text variant="mono"` |

### Principles

- **Two weights only.** 400 for body, 500 for headings, buttons, labels, and
  `strong`. No 600, no 700, no light weights. Hierarchy comes from size and
  tone, never from heavier strokes. `reset.css` sets weight 500 on
  `h1`–`h6`, `strong`, `b` and `th` so raw markup matches the kit components.
- **No letter-spacing adjustments.** Whatever the platform renders is what
  ships.
- **Tight display, comfortable body.** Headings compress toward 1.0–1.2 line
  height; body text relaxes at 1.5 (1.6 in prose). The contrast creates
  hierarchy without weight contrast.
- **Monospace is content, not decoration.** Device names, IPs, and commands
  appear in `--font-mono`; never use it for stylistic flavor.

## 4. Component stylings

The components below are implemented in `@esplanade/ui`; exact specs match
the stylesheets. See [COMPONENTS.md](./COMPONENTS.md) for props and usage.

### Buttons

All buttons are pills (`--radius-pill`) with weight-500 labels and instant
(inherit-free) hover states. Padding is 10px 24px at `md`, 6px 14px at `sm`.

| Variant | Background | Border | Text | Hover |
| --- | --- | --- | --- | --- |
| `primary` | `#171717` | `#171717` | `#ffffff` | Background and border `#262626` |
| `secondary` (default) | `#e5e5e5` | `#e5e5e5` | `#262626` | Background and border `#dcdcdc` |
| `outline` | `#ffffff` | `#d4d4d4` | `#404040` | Background `#fafafa` |
| `ghost` | transparent | transparent | `#171717` | Background `#fafafa` |

- `primary` is the one loud element — black on white, maximum emphasis.
  One per view.
- `secondary` is the default: a quiet gray pill for ordinary actions.
- `outline` pairs with `primary` as the cancel/alternative action.
- `ghost` disappears until hovered; use for tertiary actions.
- A `mono` option renders technical labels (commands, keycaps) in the
  monospace face.
- Disabled buttons render at 50% opacity with a default cursor.

### Icon buttons

Icon-only actions use `IconButton` with icons from
[Lucide](https://lucide.dev/icons/) — the only icon set used in Esplanade
surfaces. Lucide icons are 24px grid, stroke-based, `stroke-width: 2`; render
them at 20px (`md`) or 16px (`sm`) and never restyle the stroke. `IconButton`
is a pill like `Button` with the same four variants and instant hover states;
`md` is 2.75rem square (44px, the touch-target minimum) and `sm` is 2.25rem.
Every icon button requires an `aria-label` — the icon is decorative
(`aria-hidden`) and the label is the accessible name. Icon buttons are for
single, well-understood actions (close, copy, reveal, delete); anything that
needs a word uses `Button` instead.

### Cards & containers

- Bordered variant (default): background `--color-surface`, border
  `1px solid --color-border`, radius `--radius-card` (28px, 52px as a
  squircle), padding 1.5rem (24px), 2rem (32px) from 640px wide. No shadow.
- Filled variant: `--color-surface-filled`, `--radius-surface`, 1.5rem
  padding, no visible border. Use it for highlight boxes such as summaries
  and callouts. Filled surfaces are not nested and hold no fields.
- Hover on non-interactive containers: none. Cards do not lift.

### Form fields

`TextInput`, `Select`, `TextArea`, and `PasswordInput` share one filled-
surface style. `TextInput` is for text-like input types only.

- Filled `--color-surface-filled` background, no visible border (a transparent
  1px border lets forced-colors mode draw one), `--radius-surface`,
  squircle corners.
- 48px minimum height, 11px by 15px padding, 1rem text.
- `Select` is a native `<select>` with a drawn chevron, not a custom listbox.
- Placeholder text `--color-text-subtle`; no hover style.
- Invalid state: `aria-invalid="true"` adds an `--color-error-border` outline.
- Disabled text: `--color-text-muted`.
- The browser's autofill tint is covered with an inset shadow matching the
  filled surface.

### Field errors

The message sits below the control (after any hint) in 0.875rem
`--color-error` text with no icon. The control gets the
`--color-error-border` outline — the red outline and message together carry
the error; red is never decorative. Screen readers get the message via
`aria-describedby` and the control via `aria-invalid`, set automatically by
the `Field` component.

### Focus ring

`reset.css` applies `outline: 2px solid var(--color-focus)` with a 2px offset
(0 on fields) on `:focus-visible`. Buttons and links show it for keyboard
focus only, but browsers also show it on a clicked text field or dropdown.
The outline is full-opacity blue.

### Code blocks

`CodeBlock` renders a filled surface: 16px by 20px padding, 0.875rem
(14px) monospace text, 1.6 line height, horizontal scroll — the same surface
as inline code, fenced code in prose, and fields. It has no copy button.

### Markdown prose

`prose.css` extends the same language to rendered Markdown: headings on the
scale above, filled-surface code blocks and inline code, disclosures with a
hairline border, squircle code, disclosure and image corners, pill-shaped
`kbd` and `mark`, hairline blockquote and rule borders, muted captions.
Tables are intentionally unstyled.

### Application-level patterns (guidance, not kit components)

These patterns recur in Esplanade surfaces but are **not** components in the
kit — compose them from the primitives above:

- **Navigation**: transparent on white, no border; text links at 1rem weight
  400; a `primary` black pill for the single most important action.
- **Tags / pills**: `secondary`-style chips — `--color-fill` background,
  `--color-text-secondary` text, pill radius — suitable for device types or
  sync status.
- **Tab pills**: active tab `--color-fill` background, inactive transparent;
  both pill-shaped.

## 5. Layout principles

- **Base unit: 8px.** Compose spacing in 4px increments from the rem steps
  the kit already uses: 0.25rem, 0.5rem, 0.75rem, 1rem, 1.25rem, 1.5rem,
  2rem. `Stack` gaps (xs–xl) cover the common rhythm.
- **Max container width: ~64rem (1024px), centered.** Reading measures stay
  near 70ch in prose.
- **Low density.** Sections present one idea each. Card padding is 24px,
  32px from 640px; section spacing is generous (4–7rem vertical). If a layout
  feels empty, that is the design working.
- **Two columns maximum.** No complex grids; single column on small screens.
- **Hierarchy by position and tone, not decoration.** What matters most is
  blackest and largest; everything else steps down through `--color-text`
  → `--color-text-secondary` → `--color-text-muted`.

## 6. Depth & elevation

| Level | Treatment | Use |
| --- | --- | --- |
| Flat | No shadow, no border | Page background, most content |
| Filled | `--color-surface-filled`, no visible border | Fields, code blocks, highlight boxes |
| Bordered | `1px solid --color-border` | Cards, disclosures |

**Shadow philosophy: zero.** No element in the system has a box-shadow —
not cards, not dropdowns, not modals. The one exception is an inset
`box-shadow` on focused fields that covers the browser's autofill tint; it is
a fill, not elevation. Depth is communicated by background shifts
(`#ffffff` → `#fafafa` → `#f5f5f5` → `#e5e5e5`), single-pixel borders, and
typographic hierarchy. Overlays (dialogs, menus, popovers) separate
themselves with a border and a white background, never a shadow. If an
element seems to need a shadow to be readable, it needs a border instead.

## 7. Do's and don'ts

### Do

- Use pure white (`--color-surface`) as the page background — never off-white
- Use token variables for every color; never hard-code hex values
- Use the three shapes: pill radius (9999px) for interactive controls,
  squircle `--radius-card` (28px, 52px) for cards, squircle `--radius-surface`
  (12px, 22px) for fields, code, and highlight boxes — pair every non-pill
  radius with `corner-shape: squircle`
- Keep the palette monochrome plus two functional colors: the blue focus ring
  and red form errors
- Set weight 500 for headings and 400 for body; never anything heavier
- Separate content with hairline borders and background shifts
- Keep hover states instant — a background shift, nothing animated
- Use monospace for device identifiers, addresses, and commands
- Use Lucide icons (https://lucide.dev/icons/) for icon buttons — no other
  icon sets, no emoji as icons
- Keep density low; one idea per section

### Don't

- Don't introduce chromatic colors — no brand blue, no status greens; red is
  for form errors only, and the focus ring is the only blue
- Don't use border-radius values outside the three shapes — pill, card
  (28px / 52px), surface (12px / 22px) — and pair every non-pill radius with
  `corner-shape: squircle`
- Don't put readable muted text (`--color-text-muted`) on a filled surface —
  4.35:1, below WCAG AA
- Don't nest filled surfaces inside each other
- Don't put form fields inside a filled `Card`
- Don't add box-shadows, gradients, or glass effects
- Don't use font weights above 500 or adjusted letter-spacing
- Don't animate hover or add transitions — interactions are instant
- Don't signal state with color alone (see Accessibility)
- Don't use borders heavier than 1px
- Don't fill empty space with decorative panels, stats rows, or tips banners

## 8. Responsive behavior

The kit ships no breakpoints; application layouts own them. Guidance:

| Width | Behavior |
| --- | --- |
| < 640px | Single column, stacked layouts, full-width inputs and cards |
| 640–1024px | Introduce two-column layouts where content allows |
| ≥ 1024px | Centered ~64rem container; standard layout |

- **Heading scale**: step hero text down through the scale (3rem → 2.25rem →
  1.875rem) rather than inventing intermediate sizes; the levels map to
  viewport tiers.
- **Buttons**: `md` buttons are ~49px tall — comfortably above the 44px
  touch-target minimum. `sm` (≈35px) is for dense desktop contexts only.
- **Fields**: 48px tall on every viewport; `TextArea` grows with its rows.
- **Code blocks**: keep horizontal scroll (`overflow-x: auto`), never wrap.
- **Cards**: padding 1.5rem below 640px, 2rem from 640px — the `Card`
  component changes its own padding at that breakpoint.
- No art direction changes or image swapping; content reflows, it doesn't
  transform.

## 9. Accessibility

### Contrast

| Pair | Ratio | Verdict |
| --- | --- | --- |
| `#171717` text on `#ffffff` | 17.9:1 | AAA |
| `#171717` text on `#f5f5f5` (filled surface) | 16.4:1 | AAA |
| `#262626` text on `#ffffff` | 15.1:1 | AAA |
| `#404040` text on `#ffffff` | 10.4:1 | AAA |
| `#262626` text on `#e5e5e5` (secondary button) | 12.0:1 | AAA |
| `#737373` text on `#ffffff` | 4.74:1 | AA — fine for secondary text |
| `#737373` text on `#fafafa` | 4.54:1 | AA |
| `#737373` text on `#f5f5f5` (filled surface) | 4.35:1 | Fails AA — never put readable muted text on a filled surface |
| `#a3a3a3` placeholder on `#f5f5f5` | 2.31:1 | Fails — placeholders and disabled text only, never real content |
| `#d42422` text on `#ffffff` | 5.15:1 | AA |
| `#ee7b7a` border on `#ffffff` | 2.71:1 | Under 3:1 — never carries an error alone |
| Focus ring on `#ffffff` | 3.7:1 | Meets the 3:1 non-text contrast guideline |

Rules: `--color-text-muted` is the lightest tone allowed on real text, and
only on white or near-white surfaces — never on filled surfaces.
`--color-text-subtle` never carries information (placeholder text is
duplicated by the label). White-on-`#171717` (`primary` button) is 17.9:1.

### Focus

- 2px outline in `--color-focus` (full-opacity blue), 2px offset (0 on
  fields), shown on `:focus-visible`. Keyboard users always see it; browsers
  also show it on a clicked text field or dropdown.
- The ring must stay high-contrast against every surface it can appear on, so
  never place it on a blue background.

### Forced colors

`tokens.css` remaps the entire palette to system colors under
`forced-colors: active` (`Canvas`, `CanvasText`, `ButtonFace`, `Highlight`),
so Windows High Contrast Mode renders the kit with OS-approved pairs instead
of the grayscale values.

### Reduced motion

`reset.css` disables transitions under `prefers-reduced-motion: reduce`. In
practice there is little to disable — the system avoids transitions by
default — but any application-level animation must respect the same query.

### Never color-only

State must survive grayscale rendering and color-blindness:

- Field errors: message text + `aria-invalid` + an outline; red reinforces,
  never carries the error alone
- Invalid inputs: a red outline plus the message — not color alone
- Links: persistent underline, not color
- Disabled: opacity + `disabled` attribute, not gray text alone
- Selected/active: fill change (e.g. tab pills), not hue change

Text selection uses `#171717` on white (`::selection` in `tokens.css`),
keeping even the selection monochrome.

## 10. Agent prompt guide

When generating or reviewing Esplanade UI, work from these references.

### Quick color reference

- Primary text: `--color-text` (#171717)
- Page background: `--color-surface` (#ffffff)
- Subtle surface: `--color-surface-subtle` (#fafafa)
- Filled surface: `--color-surface-filled` (#f5f5f5) — fields, code, highlight boxes
- Secondary text: `--color-text-secondary` (#262626)
- Muted text: `--color-text-muted` (#737373)
- Placeholder text: `--color-text-subtle` (#a3a3a3)
- Fills / borders: `--color-fill` / `--color-border` (#e5e5e5)
- Strong borders: `--color-border-strong` (#d4d4d4)
- Error text / border: `--color-error` (#d42422) / `--color-error-border` (#ee7b7a) — form errors only
- Focus ring: `--color-focus` (full-opacity blue, keyboard focus)
- Radius: `--radius-pill` (9999px) interactive, `--radius-card` (28px / 52px
  squircle) cards, `--radius-surface` (12px / 22px squircle) fields and code

### Example component prompts

- "Create a transfer card: squircle `--radius-card`, 1px solid
  var(--color-border), white background, 1.5rem padding (2rem from 640px).
  Heading level 3, a muted Text line, and a row with a primary pill button
  and an outline pill button, gap sm."
- "Design a device row: name in --color-text at 1rem weight 400, status in
  --color-text-muted, device address in --font-mono. Separate rows with 1px
  solid --color-border. No shadows."
- "Build a settings form: Field-wrapped filled-surface TextInputs, 0.5rem
  gaps between label, control, and hint; submit with a primary pill."
- "Create a hero section on pure white: heading level 1 at 3rem weight 500
  line-height 1, a muted 1rem description, and a single primary pill CTA.
  Nothing else on the page."
- "Render a clipboard entry: monospace text for the copied content inside a
  squircle --radius-surface filled block, with a ghost `IconButton` (Lucide
  `Copy` icon, `aria-label=\"Copy to clipboard\"`)."

### Iteration guide

1. Focus on one component at a time.
2. Keep every color monochrome plus the functional colors —
   "var(--color-text-muted)", never "a light gray"; red only for form
   errors.
3. Specify pill (9999px), card (28px / 52px), or surface (12px / 22px)
   radius explicitly — nothing in between, and `corner-shape: squircle` on
   every non-pill radius.
4. Shadows are always zero; if depth is needed, add a border or a filled
   surface.
5. Weight is always 400 or 500 — never bold.
6. If something feels decorated, remove it — less is always more.
7. Build from the thirteen kit components first; add new primitives only when a
   pattern repeats across surfaces.
