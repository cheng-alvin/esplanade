# Esplanade design system

The visual language for Esplanade's web surfaces, implemented in
[`@esplanade/ui`](./README.md). Esplanade is a local-first device continuity
layer — file and photo transfer, clipboard sync, and device status across the
devices you own. The interface is built to match that product: quiet, flat,
and out of the way.

The language is distilled from an Ollama-style monochrome reference — pure
white, grayscale, pill geometry, zero shadows — applied to Esplanade's own
product with no borrowed branding or imagery.

## 1. Visual theme & atmosphere

Esplanade's web presence is radical restraint: a pure-white canvas where
content sits directly on the page with hairline borders and no decoration.
Nothing floats, nothing glows, nothing bounces. The interface should feel
like a well-made physical object — every element earns its place, and empty
space is treated as a feature, not a gap to be filled.

The entire palette is grayscale. There is exactly one chromatic color in the
system — a blue focus ring — and it exists only for keyboard accessibility,
never as part of the visual design. Even errors are grayscale: severity is
communicated with an icon and text weight, not a red hue. This matters for
Esplanade specifically: transfers, devices, and clipboard content are the
color. The chrome around them stays neutral.

Geometry is binary. Interactive elements are pills (9999px radius);
containers are softly rounded (12px). There is nothing in between — no 4px,
no 8px, no gradient of roundness. An element is either something you act on
(pill) or something that holds content (12px card). Elements that are neither
use square corners.

**Key characteristics:**

- Pure white canvas, strictly grayscale — one chromatic exception (the focus
  ring) reserved for keyboard accessibility
- Binary border-radius system: 9999px for anything interactive, 12px for
  containers, 0 for neither
- Zero shadows anywhere — depth comes from borders and background shifts
- 1px hairline borders as the only containment device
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
| Text (primary) | `#000000` | `--color-text` | Headings, body text, primary links, black-pill button background |
| Text (secondary) | `#262626` | `--color-text-secondary` | Button text on gray fills; primary-button hover state |
| Text (button) | `#404040` | `--color-text-button` | Text on white-surface (outline) buttons |
| Text (muted) | `#737373` | `--color-text-muted` | Secondary copy, hints, captions, blockquotes, list markers |
| Text (subtle) | `#a3a3a3` | `--color-text-subtle` | Placeholders and disabled input text only — fails contrast for real text |
| Border | `#e5e5e5` | `--color-border` | Hairline borders on cards, inputs, code blocks, rules |
| Border (strong) | `#d4d4d4` | `--color-border-strong` | Outline-button borders; input hover border |

### Surfaces & fills

| Role | Hex | Variable | Use |
| --- | --- | --- | --- |
| Surface | `#ffffff` | `--color-surface` | Page background, cards, inputs, code blocks — pure white, never off-white |
| Surface (subtle) | `#fafafa` | `--color-surface-subtle` | Hover fill for ghost and outline buttons; inline-code background |
| Fill | `#e5e5e5` | `--color-fill` | Secondary-button background; `mark` highlight |
| Fill (hover) | `#dcdcdc` | `--color-fill-hover` | Secondary-button hover background |

### The single accent

| Role | Value | Variable | Use |
| --- | --- | --- | --- |
| Focus ring | `rgb(59 130 246 / 50%)` | `--color-focus` | Keyboard focus outline only (`:focus-visible`, via `reset.css`) |

This is the only non-gray color in the entire system. It is never used for
links, buttons, badges, or decoration. If a design needs a second color, the
design is wrong for Esplanade.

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
| Hint / error | 0.8125rem (13px) | — | 400 / 500 | Field helper and error text |
| Caption / code | 0.875rem (14px) | 1.6 | 400 | Prose figures, fenced code |
| Monospace body | 0.9em of context | — | 400 | `Text variant="mono"` |

### Principles

- **Two weights only.** 400 for body, 500 for headings, buttons, labels, and
  `strong`. No 600, no 700, no light weights. Hierarchy comes from size and
  tone, never from heavier strokes.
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
| `primary` | `#000000` | `#000000` | `#ffffff` | Background and border `#262626` |
| `secondary` (default) | `#e5e5e5` | `#e5e5e5` | `#262626` | Background and border `#dcdcdc` |
| `outline` | `#ffffff` | `#d4d4d4` | `#404040` | Background `#fafafa` |
| `ghost` | transparent | transparent | `#000000` | Background `#fafafa` |

- `primary` is the one loud element — black on white, maximum emphasis.
  One per view.
- `secondary` is the default: a quiet gray pill for ordinary actions.
- `outline` pairs with `primary` as the cancel/alternative action.
- `ghost` disappears until hovered; use for tertiary actions.
- A `mono` option renders technical labels (commands, keycaps) in the
  monospace face.
- Disabled buttons render at 50% opacity with a default cursor.

### Cards & containers

- Background `--color-surface`, border `1px solid --color-border`, radius
  `--radius-card` (12px), padding 1.5rem (24px). No shadow.
- Hover on non-interactive containers: none. Cards do not lift.

### Inputs

- White background, `1px solid --color-border` border, pill radius, 10px 20px
  padding, 1rem text.
- Placeholder text `--color-text-subtle`; hover border `--color-border-strong`.
- Invalid state: border darkens to `--color-text` (black) when
  `aria-invalid="true"` — a grayscale signal, not red.
- Disabled text: `--color-text-muted`.

### Field errors

Errors are grayscale by design. The message is a decorative warning-triangle
icon plus 0.8125rem text at weight 500 in `--color-text`, placed under the
control; the control's border darkens to black. Severity is carried by the
icon, position, and text weight — never a chromatic hue. Screen readers get
the message via `aria-describedby` and the control via `aria-invalid`, set
automatically by the `Field` component.

### Focus ring

`reset.css` applies `outline: 2px solid var(--color-focus)` with a 2px offset
on `:focus-visible` only — mouse clicks never show it. This 50%-opacity blue
outline is the single chromatic element in the system and the only place the
word "blue" appears in this document.

### Markdown prose

`prose.css` extends the same language to rendered Markdown: headings on the
scale above, hairline-bordered 12px-radius code blocks and disclosure
containers, pill-shaped inline code and `kbd`, hairline blockquote and rule
borders, muted captions. Tables are intentionally unstyled.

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
- **Standalone code blocks**: outside prose, use the prose recipe — 12px
  radius, `1px solid --color-border`, white background, monospace text.

## 5. Layout principles

- **Base unit: 8px.** Compose spacing in 4px increments from the rem steps
  the kit already uses: 0.25rem, 0.5rem, 0.75rem, 1rem, 1.25rem, 1.5rem,
  2rem. `Stack` gaps (xs–xl) cover the common rhythm.
- **Max container width: ~64rem (1024px), centered.** Reading measures stay
  near 70ch in prose.
- **Low density.** Sections present one idea each. Card padding is 24px;
  section spacing is generous (4–7rem vertical). If a layout feels empty,
  that is the design working.
- **Two columns maximum.** No complex grids; single column on small screens.
- **Hierarchy by position and tone, not decoration.** What matters most is
  blackest and largest; everything else steps down through `--color-text`
  → `--color-text-secondary` → `--color-text-muted`.

## 6. Depth & elevation

| Level | Treatment | Use |
| --- | --- | --- |
| Flat | No shadow, no border | Page background, most content |
| Bordered | `1px solid --color-border` | Cards, inputs, code blocks, disclosures |

**Shadow philosophy: zero.** No element in the system has a box-shadow —
not cards, not dropdowns, not modals. Depth is communicated by background
shifts (`#ffffff` → `#fafafa` → `#e5e5e5`), single-pixel borders, and
typographic hierarchy. Overlays (dialogs, menus, popovers) separate
themselves with a border and a white background, never a shadow. If an
element seems to need a shadow to be readable, it needs a border instead.

## 7. Do's and don'ts

### Do

- Use pure white (`--color-surface`) as the page background — never off-white
- Use token variables for every color; never hard-code hex values
- Use pill radius (9999px) on everything interactive and 12px on containers
- Keep the palette strictly grayscale; let the focus ring be the only blue
- Set weight 500 for headings and 400 for body; never anything heavier
- Separate content with hairline borders and background shifts
- Keep hover states instant — a background shift, nothing animated
- Use monospace for device identifiers, addresses, and commands
- Keep density low; one idea per section

### Don't

- Don't introduce chromatic colors — no brand blue, no semantic red, no
  status greens; the focus ring is the only exception
- Don't use border-radius between 0 and 12px, or between 12px and 9999px —
  the system is binary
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
- **Buttons**: `md` buttons are ~47px tall — comfortably above the 44px
  touch-target minimum. `sm` (≈33px) is for dense desktop contexts only.
- **Code blocks**: keep horizontal scroll (`overflow-x: auto`), never wrap.
- **Cards**: full-width with 1.5rem padding on mobile; padding may grow to
  2rem on desktop.
- No art direction changes or image swapping; content reflows, it doesn't
  transform.

## 9. Accessibility

### Contrast

| Pair | Ratio | Verdict |
| --- | --- | --- |
| `#000000` text on `#ffffff` | 21.0:1 | AAA |
| `#262626` text on `#ffffff` | 15.1:1 | AAA |
| `#404040` text on `#ffffff` | 10.4:1 | AAA |
| `#262626` text on `#e5e5e5` (secondary button) | 12.0:1 | AAA |
| `#737373` text on `#ffffff` | 4.74:1 | AA — fine for secondary text |
| `#737373` text on `#fafafa` | 4.54:1 | AA |
| `#a3a3a3` placeholder on `#ffffff` | 2.52:1 | Fails — placeholders and disabled text only, never real content |

Rules: `--color-text-muted` is the lightest tone allowed on real text;
`--color-text-subtle` never carries information (placeholder text is
duplicated by the label). White-on-black (`primary` button) is 21:1.

### Focus

- 2px outline in `--color-focus` (blue at 50% opacity), 2px offset, shown on
  `:focus-visible` only. Keyboard users always see it; pointer users never do.
- The ring is the only chromatic color — it must stay high-contrast against
  every surface it can appear on, so never place it on a blue background.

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

- Field errors: icon + text + `aria-invalid` + darkened border, not red
- Invalid inputs: black border, not a red one
- Links: persistent underline, not color
- Disabled: opacity + `disabled` attribute, not gray text alone
- Selected/active: fill change (e.g. tab pills), not hue change

Text selection inverts to black-on-white (`::selection` in `tokens.css`),
keeping even the selection monochrome.

## 10. Agent prompt guide

When generating or reviewing Esplanade UI, work from these references.

### Quick color reference

- Primary text: `--color-text` (#000000)
- Page background: `--color-surface` (#ffffff)
- Subtle surface: `--color-surface-subtle` (#fafafa)
- Secondary text: `--color-text-secondary` (#262626)
- Muted text: `--color-text-muted` (#737373)
- Placeholder text: `--color-text-subtle` (#a3a3a3)
- Fills / borders: `--color-fill` / `--color-border` (#e5e5e5)
- Strong borders: `--color-border-strong` (#d4d4d4)
- Focus ring: `--color-focus` (blue at 50%, keyboard only)
- Radius: `--radius-pill` (9999px) interactive, `--radius-card` (12px)
  containers

### Example component prompts

- "Create a transfer card: 12px radius, 1px solid var(--color-border), white
  background, 1.5rem padding. Heading level 3, a muted Text line, and a row
  with a primary black pill button and an outline pill button, gap sm."
- "Design a device row: name in --color-text at 1rem weight 400, status in
  --color-text-muted, device address in --font-mono. Separate rows with 1px
  solid --color-border. No shadows."
- "Build a settings form: Field-wrapped TextInputs with pill radius, 0.5rem
  gaps between label, control, and hint; submit with a primary black pill."
- "Create a hero section on pure white: heading level 1 at 3rem weight 500
  line-height 1, a muted 1rem description, and a single primary pill CTA.
  Nothing else on the page."
- "Render a clipboard entry: monospace text for the copied content inside a
  12px-radius bordered block, with a ghost pill 'Copy' button."

### Iteration guide

1. Focus on one component at a time.
2. Keep every value grayscale — "var(--color-text-muted)", never "a light
   gray".
3. Specify pill (9999px) or container (12px) radius explicitly — nothing in
   between.
4. Shadows are always zero; if depth is needed, add a border.
5. Weight is always 400 or 500 — never bold.
6. If something feels decorated, remove it — less is always more.
7. Build from the eight kit components first; add new primitives only when a
   pattern repeats across surfaces.
