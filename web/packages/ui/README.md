# @esplanade/ui

A focused React UI kit for Esplanade's web surfaces: eight monochrome components,
native elements, hairline borders, and a light-only token set. Component styles use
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

`tokens.css` provides the monochrome palette: pure white surfaces, black text,
stone/silver secondary text, light borders and fills, pill and card radii, and the
single chromatic color — a blue focus ring used only for keyboard accessibility.
The theme is light-only, with monochrome text selection and forced-color overrides.
`reset.css` supplies the body typography, the focus ring, and reduced-motion behavior.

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

A native `div` with a hairline border, 12px radius, and 1.5rem padding.

### `Field`

Requires a `label` and one control element. Optional `hint` and `error` strings are
connected with generated `id`, `htmlFor`, `aria-describedby`, and `aria-invalid`
attributes while preserving a consumer-provided control `id`. The error state is
grayscale: an icon and medium-weight text, never a red hue.

### `Heading`

`level` (`1`–`6`, default `2`) chooses the semantic heading element. `HeadingLevel` and
`HeadingProps` are exported.

### `Link`

A native anchor that inherits the surrounding text color and uses an offset underline.

### `Stack`

A flex container with `direction` (`column` by default, or `row`) and `gap` (`xs`, `sm`,
`md`, `lg`, or `xl`). `StackGap` and `StackProps` are exported.

### `Text`

A paragraph with `default`, `muted`, or `mono` variants. Body copy uses 1rem type and
1.5 line-height; the mono variant retains a slightly smaller technical size.

### `TextInput`

A full-width native input with a pill radius, hairline border, and white background.
Placeholder text uses the silver tone; `aria-invalid="true"` darkens the border.

## Markdown prose

`@esplanade/ui/prose.css` styles rendered Markdown inside a `.prose` container:

```tsx
<div className="prose">{renderedMarkdown}</div>
```

The stylesheet covers headings, paragraphs, links, inline text markup, nested ordered
and unordered lists, task-list checkboxes, blockquotes, inline and fenced code,
horizontal rules, images and figures, disclosures, keyboard input, and definition
lists. It uses the same tokens and heading scale as the components, with a
1.6 body line-height, 12px code-block and image radii, pill-shaped inline code and
`kbd`, and first/last-child margin resets. Tables are intentionally not styled.
