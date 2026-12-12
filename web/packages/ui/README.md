# @esplanade/ui

A focused React UI kit for Esplanade landing pages: a compact monochrome component set,
native elements, softly filled controls, and a light-only token set. Component styles use
CSS Modules; tokens, the reset, and prose typography are global CSS.

## Global styles

Import the styles once per app, before application CSS:

```tsx
import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";
import "@esplanade/ui/prose.css";
```

`tokens.css` provides white surfaces, near-black and muted gray text, light borders,
gray control and hover fills, control and card radii, and a danger color reserved for
`Field` errors. The theme is light-only, with monochrome text selection and
forced-color overrides. `reset.css` supplies the body typography, text-color focus
outlines, and reduced-motion behavior.

There are no packaged fonts or font downloads. `--font-sans` uses this native stack:

```text
-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol"
```

`--font-mono` uses native monospace faces. Headings use the sans stack at weight 600,
with a 2.5rem, 1.75rem, 1.375rem, 1.125rem, 1rem, and 0.875rem scale for levels 1–6.
Body copy is 1rem with 1.5 line-height.

## Components

All components accept their native element attributes and `className` unless noted
otherwise. Import components and their TypeScript prop types from `@esplanade/ui`.

`TextInput`, `TextArea`, `Select`, and `PasswordInput` share a `#F4F4F4` fill, no resting
border or outline, and 12px squircle corners. Entered values are dark, while placeholders
and the default select text are muted. `Select` adds a subtle right-aligned chevron.
Keyboard `:focus-visible` retains a visible text-color outline, and forced-colors mode
restores a system-color border.

`corner-shape: squircle` is progressive: Chromium renders a true squircle, while Safari
and Firefox fall back to the rounded corners supplied by `border-radius`.

### `Button`

`variant` is `secondary` by default, with `primary` and `ghost` alternatives. `size` is
`md` or `sm`, and `mono` renders technical labels in the monospace face. Buttons default
to `type="button"`. All variants are borderless with squircle corners. Primary actions
use a solid text-color fill, secondary actions use the gray control surface, and ghost
actions are transparent at rest with a gray hover fill.

### `Card`

A native `div` with a hairline border, 12px radius, and 1.5rem padding.

### `Field`

Requires a `label` and one control element. Optional `hint` and `error` strings are
connected with generated `id`, `htmlFor`, `aria-describedby`, and `aria-invalid`
attributes while preserving a consumer-provided control `id`.

### `Heading`

`level` (`1`–`6`, default `2`) chooses the semantic heading element. `HeadingLevel` and
`HeadingProps` are exported.

### `Link`

A native anchor that inherits the surrounding text color and uses an offset underline.

### `PasswordInput`

A native password input with the shared control surface and a right-aligned Show/Hide
toggle. The toggle switches between `password` and `text` input types and exposes its
state with `aria-pressed`. Other native input attributes and `ref` are forwarded to the
input; `type` is intentionally omitted from the props.

### `Select`

A native select with the shared control surface and a subtle right-aligned chevron. The
optional `placeholder` renders a hidden, disabled empty option and selects it by default
for uncontrolled usage without a `defaultValue`. Its text is muted while selected.
Controlled `value`, `defaultValue`, native options, and `ref` remain supported.

### `Stack`

A flex container with `direction` (`column` by default, or `row`) and `gap` (`xs`, `sm`,
`md`, `lg`, or `xl`). `StackGap` and `StackProps` are exported.

### `Text`

A paragraph with `default`, `muted`, or `mono` variants. Body copy uses 1rem type and
1.5 line-height; the mono variant retains a slightly smaller technical size.

### `TextArea`

A full-width native textarea with the shared control surface. It defaults to `rows={4}`,
allows the native `rows` value to be overridden, and supports vertical resizing with a
minimum height.

### `TextInput`

A full-width native input supporting every native `type`, with the shared control
surface. Placeholder and disabled text are muted, entered values are dark, and WebKit
autofill retains the gray fill and dark text.

## Markdown prose

`@esplanade/ui/prose.css` styles rendered Markdown inside a `.prose` container:

```tsx
<div className="prose">{renderedMarkdown}</div>
```

The stylesheet covers headings, paragraphs, links, inline text markup, nested ordered
and unordered lists, task-list checkboxes, blockquotes, inline and fenced code,
horizontal rules, images and figures, disclosures, keyboard input, and definition
lists. It uses the same tokens and heading scale as the components, with a
1.6 body line-height, 8px code-block and image radii, and first/last-child margin
resets. Tables are intentionally not styled.
