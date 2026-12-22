# Component reference

Complete reference for the eight components in `@esplanade/ui`. All components
accept their native element attributes and `className` unless noted otherwise.
For the visual language behind these components, see [DESIGN.md](./DESIGN.md).

## Global styles

Import once per app, in this order, before application CSS:

```tsx
import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";
import "@esplanade/ui/prose.css";
```

- `tokens.css` defines the palette, radii, and font stacks as CSS custom
  properties, plus monochrome text selection and forced-colors overrides.
- `reset.css` applies box-sizing and margin resets, body typography, the
  `:focus-visible` focus ring, and the reduced-motion media query.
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
(`:focus-visible`, 2px outline at 50% opacity, offset 2px) and is the only
chromatic color in the kit.

## Card

Native `div` container: white background, 1px `--color-border` border, 12px
radius (`--radius-card`), 1.5rem padding. The only non-pill radius in the kit.

```tsx
<Card>
  <Heading level={3}>Recent transfers</Heading>
  <Text variant="muted">Nothing yet.</Text>
</Card>
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `ComponentProps<"div">` | — | All native `div` attributes, plus `ref`. |

Accessibility: a generic container with no semantics of its own. Give cards a
heading (e.g. `Heading level={3}`) so their purpose is clear to screen-reader
users navigating by regions or headings.

## Field

Wraps one form control with a label and optional hint and error text, and
wires the accessibility attributes automatically.

```tsx
<Field label="Device name" hint="Shown to your other devices">
  <TextInput defaultValue="MacBook Pro" />
</Field>

<Field label="Device name" error="Enter a name">
  <TextInput defaultValue="" aria-invalid={undefined} />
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
- Sets `aria-describedby` on the control to the hint and error ids that exist
  (both, either, or none).
- Sets `aria-invalid="true"` on the control when `error` is provided. It is
  never removed, so a control rendered inside an error Field always reads as
  invalid while it is there.

The error message is grayscale: a warning-triangle icon (decorative,
`aria-hidden`) followed by 0.8125rem text at weight 500 in `--color-text`.
Errors are never red — severity is carried by the icon, position, and the
control's darkened border, not a chromatic hue. `FieldProps` is exported.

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
(≈ 4.74:1). `TextProps` is exported.

## TextInput

Full-width native text input.

```tsx
<TextInput placeholder="Device name" />
```

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| — | `InputHTMLAttributes<HTMLInputElement>` | — | All native input attributes, plus `ref`. |

Styling: white background, 1px `--color-border` border, pill radius, 10px 20px
padding, 1rem text. Placeholder text uses `--color-text-subtle`. Hover
darkens the border to `--color-border-strong`; `aria-invalid="true"`
darkens it to `--color-text`; disabled text uses `--color-text-muted`.

Accessibility: render inside a `Field` to get the label and message wiring,
or provide `aria-label` / `aria-labelledby` when using it standalone. The
invalid state is signaled by border weight of tone — the border turns black —
not by color alone, and `Field` sets the attribute for you.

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
- Inline `code` with a pill radius and subtle background; fenced `pre` blocks
  as bordered 12px-radius containers with horizontal scroll.
- Horizontal rules as hairline top borders.
- Images (block, centered, 12px radius) and `figure`/`figcaption` with a
  centered muted caption.
- `details`/`summary` as bordered 12px-radius disclosure containers.
- `kbd` with a pill radius and hairline border.
- Definition lists: `dt` at weight 500, indented `dd`.
- First/last-child margin resets and a 70ch measure at 1.6 line-height.

Tables are intentionally not styled.
