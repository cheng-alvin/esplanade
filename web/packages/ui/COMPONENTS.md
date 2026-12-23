# Component reference

Complete reference for the thirteen components in `@esplanade/ui`. All components
accept their native element attributes and `className` unless noted otherwise.
Icon-only buttons use `IconButton` with icons from
[Lucide](https://lucide.dev/icons/), the only icon set used in Esplanade
surfaces. For the visual language behind these components, see
[DESIGN.md](./DESIGN.md).

## Global styles

Import once per app, in this order, before application CSS:

```tsx
import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";
import "@esplanade/ui/prose.css";
```

- `tokens.css` defines the palette, radii, and font stacks as CSS custom
  properties, plus monochrome text selection, forced-colors overrides, and
  the squircle radius override under `@supports (corner-shape: squircle)`.
- `reset.css` applies box-sizing and margin resets, body typography, the
  `:focus-visible` focus ring, weight 500 on `h1`–`h6`, `strong`, `b`, and
  `th`, and the reduced-motion media query.
- `prose.css` styles rendered Markdown inside a `.prose` container. Optional —
  import it only where Markdown is rendered.

Component styles are CSS Modules imported by the components themselves; there
is nothing to import per component.

## Button

Native `button` rendered as a pill. Four monochrome variants; hover states are
instant (no transition).

```tsx
<Button variant="primary">Send files</Button>
<Button>Choose destination</Button>
<Button variant="outline">Cancel</Button>
<Button variant="ghost">Learn more</Button>
<Button size="sm" mono>⌘K</Button>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `variant` | `"primary" \| "secondary" \| "outline" \| "ghost"` | `"secondary"` | Visual style (see table below). |
| `size` | `"sm" \| "md"` | `"md"` | `md` is 10px 24px padding at 1.125rem; `sm` is 6px 14px at 0.875rem. |
| `mono` | `boolean` | `false` | Renders the label in the monospace face at 0.875em, for technical labels. |
| `type` | `"button" \| "submit" \| "reset"` | `"button"` | Defaults away from the browser's `submit` so buttons are safe inside forms. |
| `ref` | `Ref<HTMLButtonElement>` | — | Passed to the `button` element (React 19 ref-as-prop). |

Variant specifications:

| Variant | Background | Border | Text | Hover |
| --- | --- | --- | --- | --- |
| `primary` | `--color-text` | `--color-text` | `--color-surface` | Background and border `--color-text-secondary` |
| `secondary` | `--color-fill` | `--color-fill` | `--color-text-secondary` | Background and border `--color-fill-hover` |
| `outline` | `--color-surface` | `--color-border-strong` | `--color-text-button` | Background `--color-surface-subtle` |
| `ghost` | transparent | transparent | `--color-text` | Background `--color-surface-subtle` |

Disabled buttons render at 50% opacity with a default cursor. `ButtonProps` is
exported.

Accessibility: native `button` element, so keyboard activation and form
submission behave natively. The focus ring comes from `reset.css`
(`:focus-visible`, 2px outline at full opacity, offset 2px).

## Card

Native `div` container with two variants. The default `bordered` variant has
a white background, 1px `--color-border` border, squircle `--radius-card`
(28px, 52px where squircles render), and 1.5rem padding that grows to 2rem
from 640px wide. The `filled` variant is the grey highlight box for summaries
and callouts: `--color-surface-filled`, `--radius-surface`, 1.5rem padding,
no visible border. Don't put form fields inside a filled card.

```tsx
<Card>
  <Heading level={3}>Recent transfers</Heading>
  <Text variant="muted">Nothing yet.</Text>
</Card>

<Card variant="filled">
  <Text>Your files move directly between your own devices.</Text>
</Card>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `variant` | `"bordered" \| "filled"` | `"bordered"` | `filled` is the grey highlight box. |
| — | `ComponentProps<"div">` | — | All native `div` attributes, plus `ref`. |

`CardProps` is exported.

Accessibility: a generic container with no semantics of its own. Give cards a
heading (e.g. `Heading level={3}`) so their purpose is clear to screen-reader
users navigating by regions or headings.

## CodeBlock

Native `pre` for code outside Markdown — filled surface, no copy button.

```tsx
<CodeBlock>yarn install</CodeBlock>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `ComponentProps<"pre">` | — | All native `pre` attributes, plus `ref`. |

Styling: filled surface, squircle `--radius-surface`, 1rem 1.25rem padding,
0.875rem monospace text, 1.6 line height, horizontal scroll. Wraps a single
`code` element. `CodeBlockProps` is exported.

Accessibility: the content is plain text in a `pre`; no interactive
descendants, so keyboard users reach it like any block. Keep the code itself
free of secrets.

## Field

Wraps one form control with a label and optional hint and error text, and
wires the accessibility attributes automatically.

```tsx
<Field label="Device name" hint="Shown to your other devices">
  <TextInput defaultValue="MacBook Pro" />
</Field>

<Field label="Device name" error="Enter a name">
  <TextInput defaultValue="" />
</Field>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `label` | `string` | — (required) | Label text rendered above the control. |
| `hint` | `string` | — | Muted helper text below the control. |
| `error` | `string` | — | Error message below the hint; sets `aria-invalid` on the control. |
| `children` | `ReactElement` | — (required) | The single control element to wire up. |
| — | `ComponentProps<"div">` | — | All native `div` attributes on the wrapper, plus `className`. |

Wiring behavior:

- Generates an id with `useId` and derives `${id}-hint` / `${id}-error` for
  the message elements.
- Applies the generated `id` to the control, and `htmlFor` on the label —
  unless the consumer already set `id` on the control, which is preserved.
- Sets `aria-describedby` on the control to its own `aria-describedby`
  (if any) followed by the hint and error ids that exist.
- Sets `aria-invalid="true"` on the control when `error` is provided. When
  `error` is cleared, the control keeps only its own `aria-invalid`.

The error message is 0.875rem `--color-error` text with no icon, placed
below the control (after any hint), and the control gets a
`--color-error-border` outline. `FieldProps` is exported.

Accessibility notes: pass exactly one control as `children` — `Field` clones
it to inject the attributes and does not handle multiple children. The hint
and error are programmatically associated, so screen readers announce them
with the control.

## Heading

Semantic heading element chosen by `level`; the size follows the level.

```tsx
<Heading level={1}>Esplanade</Heading>
<Heading level={2}>Devices</Heading>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `level` | `1 \| 2 \| 3 \| 4 \| 5 \| 6` | `2` | Renders `h1`–`h6` with the matching scale step. |
| — | `ComponentProps<"h1">` | — | All native heading attributes. |

Scale (weight 500, `--color-text`):

| Level | Size | Line height |
| --- | --- | --- |
| 1 | 3rem | 1 |
| 2 | 2.25rem | 1.11 |
| 3 | 1.875rem | 1.2 |
| 4 | 1.5rem | 1.33 |
| 5 | 1.125rem | 1.5 |
| 6 | 1rem | 1.5 |

`HeadingLevel` and `HeadingProps` are exported. Accessibility: pick `level`
for document outline, not visual size — there is no separate size prop, so
semantics and styling cannot drift apart. Keep levels in order without skips.

## IconButton

Icon-only pill button for single, well-understood actions. Icons come from
[Lucide](https://lucide.dev/icons/) — the only icon set used in Esplanade
surfaces — passed as the `icon` prop.

```tsx
import { Copy, Trash2 } from "lucide-react";

<IconButton icon={Copy} aria-label="Copy to clipboard" variant="ghost" />
<IconButton icon={Trash2} aria-label="Delete device" variant="outline" />
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `icon` | `LucideIcon` | — (required) | Lucide icon to render at 16px (`sm`) or 20px (`md`), `stroke-width: 2`. |
| `variant` | `"primary" \| "secondary" \| "outline" \| "ghost"` | `"secondary"` | Same variants and colors as `Button`. |
| `size` | `"sm" \| "md"` | `"md"` | Square pill; `md` is 2.75rem (44px touch target), `sm` is 2.25rem. |
| `aria-label` | `string` | — (required) | Accessible name; the icon itself is `aria-hidden`. |
| `type` | `"button" \| "submit" \| "reset"` | `"button"` | Defaults away from the browser's `submit`. |
| `ref` | `Ref<HTMLButtonElement>` | — | Passed to the `button` element. |

Hover states are instant (no transition). Disabled icon buttons render at 50%
opacity with a default cursor. `IconButtonProps` is exported.

Accessibility: the icon is decorative; the required `aria-label` is the
accessible name, so it must describe the action ("Delete device", not
"Trash"). Native `button` element, so keyboard activation behaves natively and
the focus ring comes from `reset.css`.

## Link

Native anchor that inherits the surrounding text color.

```tsx
<Link href="/docs">Documentation</Link>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `ComponentProps<"a">` | — | All native anchor attributes, plus `ref`. |

Underline with a 0.2em offset; no hover color change. Accessibility: the
persistent underline (not color alone) identifies links. Provide a `href` so
the link is focusable and a discernible text label.

## PasswordInput

Full-width password input with a Show/Hide toggle.

```tsx
<PasswordInput name="password" autoComplete="new-password" />
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `Omit<ComponentProps<"input">, "type">` | — | All native `input` attributes except `type`, plus `ref`. |

Styling matches the other form fields (filled surface, squircle
`--radius-surface`, 48px minimum height) with room for the toggle at the end.
The toggle is a `type="button"` button with an `aria-label` that changes
with the state (`Show password` / `Hide password`) and a visible Show/Hide
label. `autoCapitalize`, `autoCorrect`, and `spellCheck` default off. The
`disabled` prop disables both the input and the toggle. `PasswordInputProps`
is exported.

Accessibility: the toggle is a real button, keyboard reachable, and carries
no `aria-pressed` because its accessible name already reflects the state.

## Select

Native `select` with a drawn chevron — not a custom listbox.

```tsx
<Select name="destination" placeholder="Choose a device">
  <option value="studio-mac">Studio Mac</option>
  <option value="pixel-phone">Pixel phone</option>
</Select>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `placeholder` | `string` | — | Label of a disabled first option, shown until a value is chosen. |
| — | `ComponentProps<"select">` | — | All native `select` attributes, plus `ref`. |

Styling matches the other form fields. While the placeholder option is
selected the text renders in `--color-text-subtle`; once a value is chosen
it renders in `--color-text`. `SelectProps` is exported.

Accessibility: a native `select`, so keyboard and screen-reader behavior is
the platform's. The chevron is decorative (`aria-hidden`).

## Stack

Flex container with preset gaps; the base for block layouts.

```tsx
<Stack gap="lg">
  <Heading level={2}>Devices</Heading>
  <DeviceList />
</Stack>

<Stack direction="row" gap="sm">
  <Button variant="primary">Send</Button>
  <Button variant="outline">Cancel</Button>
</Stack>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `direction` | `"row" \| "column"` | `"column"` | Flex direction. |
| `gap` | `"xs" \| "sm" \| "md" \| "lg" \| "xl"` | `"md"` | 0.25rem, 0.5rem, 1rem, 1.5rem, 2rem. |
| `ref` | `Ref<HTMLDivElement>` | — | Passed to the `div` element. |

Also sets `min-width: 0` so flex children can shrink below their content
size. `StackGap` and `StackProps` are exported. Accessibility: purely
layout; screen readers see a plain `div`.

## Text

Paragraph for body copy.

```tsx
<Text>Transfer started.</Text>
<Text variant="muted">Last seen 2 minutes ago</Text>
<Text variant="mono">192.168.1.24</Text>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `variant` | `"default" \| "muted" \| "mono"` | `"default"` | `muted` uses `--color-text-muted`; `mono` uses the monospace face at 0.9em. |
| — | `ComponentProps<"p">` | — | All native paragraph attributes. |

Body copy is 1rem with 1.5 line-height in `--color-text`. Use `muted` for
de-emphasized supporting text; `--color-text-muted` meets WCAG AA on white
(≈ 4.74:1) but not on filled surfaces, so keep muted text off them.
`TextProps` is exported.

## TextArea

Full-width native textarea with vertical resize.

```tsx
<TextArea name="note" placeholder="What are you sending?" rows={6} />
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `rows` | `number` | `4` | Visible height; grows with content via resize. |
| — | `ComponentProps<"textarea">` | — | All native `textarea` attributes, plus `ref`. |

Styling matches the other form fields (filled surface, squircle
`--radius-surface`, 11px by 15px padding, 1rem text). `TextAreaProps` is
exported.

Accessibility: same wiring as `TextInput` — render inside a `Field`, or
provide `aria-label` / `aria-labelledby`.

## TextInput

Full-width native text input, for text-like input types only.

```tsx
<TextInput placeholder="Device name" />
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `InputHTMLAttributes<HTMLInputElement>` | — | All native input attributes, plus `ref`. |

Styling: a filled surface — `--color-surface-filled`, no visible border
(a transparent 1px border lets forced-colors mode draw one), squircle
`--radius-surface`, 48px minimum height, 11px by 15px padding, 1rem text.
Placeholder text uses `--color-text-subtle`; disabled text uses
`--color-text-muted`; there is no hover style. `aria-invalid="true"` adds an
`--color-error-border` outline; the error message itself comes from the
wrapping `Field`. The browser's autofill tint is covered with an inset
shadow matching the filled surface. `TextInput` is for text-like types —
checkboxes, radios, and files need different styling and are not supported.

Accessibility: render inside a `Field` to get the label and message wiring,
or provide `aria-label` / `aria-labelledby` when using it standalone. The
invalid state is carried by the red outline plus the `Field` message, with
`aria-invalid` on the control for assistive technology.

## Markdown prose

`prose.css` styles rendered Markdown inside a `.prose` container:

```tsx
<div className="prose">{renderedMarkdown}</div>
```

Coverage:

- Headings `h1`–`h6` on the same scale as the `Heading` component, weight 500.
- Paragraphs, links (inheriting color, 0.2em underline offset), `strong`/`b`
  at weight 500, `em`/`i`, `del`/`s`, `ins`, `small`, `sub`/`sup`, and
  `abbr[title]` with a dotted underline.
- `mark` with a pill-radius fill background.
- Ordered and unordered lists, nested three levels deep (decimal; disc →
  circle → square), muted markers, and task-list checkboxes with
  `accent-color` set to the text color.
- Blockquotes with a hairline left border and muted text.
- Inline `code` on a grey filled surface with a squircle surface radius;
  fenced `pre` blocks as grey filled surfaces (no visible border) with a
  squircle surface radius and horizontal scroll.
- Horizontal rules as hairline top borders.
- Images (block, centered, squircle surface radius) and `figure`/`figcaption`
  with a centered muted caption.
- `details`/`summary` as bordered disclosure containers with a squircle
  surface radius.
- `kbd` with a pill radius and hairline border.
- Definition lists: `dt` at weight 500, indented `dd`.
- First/last-child margin resets and a 70ch measure at 1.6 line-height.

Tables are intentionally not styled.
