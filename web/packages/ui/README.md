# @esplanade/ui

A focused React UI kit for Esplanade's web surfaces: thirteen components on a
monochrome palette with two functional colors, native elements, hairline
borders or filled surfaces, and a light-only token set. Component styles use
CSS Modules; tokens, the reset, and prose typography are global CSS.

See [DESIGN.md](./DESIGN.md) for the Esplanade design system (visual language,
tokens, and rationale) and [COMPONENTS.md](./COMPONENTS.md) for full component
reference.

## Global styles

Import the styles once per app, before application CSS:

```tsx
import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";
import "@esplanade/ui/prose.css";
```

`tokens.css` provides the monochrome palette: pure white surfaces, near-black
(`#171717`) text, stone/silver secondary text, a grey filled surface for
fields and code, pill, card, and surface radii (squircle corners where the
browser supports them), and the two functional colors — a blue focus ring and
red for form errors. The theme is light-only, with monochrome text selection
and forced-color overrides. `reset.css` supplies the body typography, the
focus ring, heading and bold font weights, and reduced-motion behavior.

There are no packaged fonts or font downloads. `--font-sans` uses this native stack:

```text
-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol"
```

`--font-mono` uses native monospace faces. Weights are 400 (body) and 500 (headings,
strong, buttons); no heavier weights exist in the system. Headings use the sans stack
with a 3rem, 2.25rem, 1.875rem, 1.5rem, 1.125rem, and 1rem scale for levels 1–6.
Body copy is 1rem with 1.5 line-height.

## Components

All components accept their native element attributes and `className` unless noted
otherwise. Import components and their TypeScript prop types from `@esplanade/ui`.

### `Button`

`variant` is `secondary` by default (the gray pill), with `primary` (black pill),
`outline` (white pill), and `ghost` alternatives. `size` is `md` or `sm`, and `mono`
renders technical labels in the monospace face. Buttons default to `type="button"`.

### `Card`

A native `div` with a squircle card radius and 1.5rem padding (2rem from
640px). The default `bordered` variant has a hairline border and white
background; `variant="filled"` is the grey highlight box for summaries and
callouts.

### `CodeBlock`

Preformatted code outside Markdown: a filled surface, squircle radius,
monospace text, horizontal scroll, no copy button.

### `Field`

Requires a `label` and one control element. Optional `hint` and `error` strings are
connected with generated `id`, `htmlFor`, `aria-describedby`, and `aria-invalid`
attributes while preserving a consumer-provided control `id`. The error state is
a red message below the hint and a red outline on the control.

### `IconButton`

An icon-only pill button for single, well-understood actions. Icons come from
[Lucide](https://lucide.dev/icons/) — the only icon set used in Esplanade — passed as the
`icon` prop (e.g. `<IconButton icon={Copy} aria-label="Copy" />`). Same variants as `Button`;
`md` is a 44px touch target, `sm` is 2.25rem. `aria-label` is required because the
icon is decorative.

### `Heading`

`level` (`1`–`6`, default `2`) chooses the semantic heading element. `HeadingLevel` and
`HeadingProps` are exported.

### `Link`

A native anchor that inherits the surrounding text color and uses an offset underline.

### `PasswordInput`

A full-width password field with a Show/Hide toggle button. Like the other
form fields: filled surface, squircle radius, 48px minimum height.

### `Select`

A native `select` with a drawn chevron and an optional `placeholder` disabled
first option. Like the other form fields: filled surface, squircle radius,
48px minimum height.

### `Stack`

A flex container with `direction` (`column` by default, or `row`) and `gap` (`xs`, `sm`,
`md`, `lg`, or `xl`). `StackGap` and `StackProps` are exported.

### `Text`

A paragraph with `default`, `muted`, or `mono` variants. Body copy uses 1rem type and
1.5 line-height; the mono variant retains a slightly smaller technical size.

### `TextArea`

A full-width native `textarea` with vertical resize, `rows` defaulting to 4.
Same filled-surface styling as the other form fields.

### `TextInput`

A full-width native input for text-like types, on a filled surface with a
squircle radius. Placeholder text uses the subtle tone; `aria-invalid="true"`
adds a red outline. Field errors are rendered by `Field`.

## Markdown prose

`@esplanade/ui/prose.css` styles rendered Markdown inside a `.prose` container:

```tsx
<div className="prose">{renderedMarkdown}</div>
```

The stylesheet covers headings, paragraphs, links, inline text markup, nested ordered
and unordered lists, task-list checkboxes, blockquotes, inline and fenced code,
horizontal rules, images and figures, disclosures, keyboard input, and definition
lists. It uses the same tokens and heading scale as the components, with a
1.6 body line-height, squircle code-block and image radii, grey-filled inline code,
pill-shaped `kbd`, and first/last-child margin resets. Tables are intentionally not styled.
