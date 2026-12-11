# @esplanade/ui

Shared React component library for Esplanade web apps. Flat and monochrome,
hairline borders instead of shadows, system fonts only, native elements.

## Design rules encoded by the components

- Pill radius (`--radius-pill`): `Button`, `IconButton`, `TextInput`, `Select`,
  `Switch`, `Spinner` — Ollama-style monochrome controls; primary is solid
  text-on-surface, never blue.
- 6px radius (`--radius-row`): `Row`, `Block`, `Menu` panel, `MenuItem`, `Tag`,
  `FileInput` — Notion-style full-width rows and blocks that tint on hover.
- 12px radius (`--radius-card`): `Card`, `EmptyState`, `Dialog`, `TextArea`.
- Blue (`--color-blue`) is reserved for `Link`, focus outlines and text
  selection — never a primary button.
- Native elements: `input`, `select`, `textarea`, `dialog`, `progress`,
  `details`/`summary`, checkbox/radio/switch, `FileInput` — no drawn window
  chrome, no webfonts.
- `Dialog` is the only overlay: a single flat scrim, no blur, no gradients.
- State is never colour alone: `Field` errors pair an icon with text, `Status`
  pairs a dot with a label, `Tag` tones reinforce a consumer-provided label.
- `Field` wires `htmlFor`/`id` and `aria-describedby`; `IconButton` requires an
  accessible name; `Spinner` and `Progress` must be paired with labels supplied
  by the consumer.
- Light/dark, reduced motion and forced colours come from
  `src/styles/tokens.css`; import it (plus `reset.css`) once per app.

Component CSS Modules live in `src/styles/components/`. Global tokens and the
reset remain at `src/styles/tokens.css` and `src/styles/reset.css`.

## Component & class reference

Class names below are the source names before CSS Modules transformation.
Unless noted otherwise, components accept their native element attributes and a
`className`. The global reset supplies `:focus-visible` outlines; additional
state selectors are listed with the classes that define them.

### Typography & layout

#### `Block`

**Props:** all `div` props.

- `.block` — Hairline bordered, 6px-radius container with 1.25rem/1.5rem padding.

#### `Card`

**Props:** all `div` props.

- `.card` — Hairline bordered, 12px-radius container with 1.5rem padding.

#### `Heading`

**Props:** `level` (`1`–`6`, default `2`) chooses the semantic heading element;
all `h1` props are supported.

- `.heading` — Shared rounded system font, weight, line-height, tracking, and text color.
- `.h1` — 2.25rem type.
- `.h2` — 1.75rem type.
- `.h3` — 1.375rem type.
- `.h4` — 1.125rem type.
- `.h5` — 1rem type.
- `.h6` — 0.875rem type.

#### `Link`

**Props:** all anchor props.

- `.link` — Blue text without an underline.
- `.link:hover` — Adds the underline on hover.

#### `Row`

**Props:** `as` selects `div` (default), `button`, or `a`, with the matching
native props; button rows default to `type="button"`.

- `.row` — Full-width flex row with alignment, gap, padding, and 6px radius.
- `button.row`, `a.row` — Gives interactive rows a pointer cursor.
- `button.row:hover:not(:disabled)`, `a.row:hover` — Tints enabled interactive rows.
- `button.row:disabled` — Mutes text and restores the default cursor.
- `.row:focus-visible` — Draws an inset blue focus ring that does not clip.

#### `Separator`

**Props:** all `hr` props.

- `.separator` — Removes other borders and draws one hairline top border.

#### `Stack`

**Props:** `direction` (`column` default, or `row`) and `gap` (`xs`, `sm`, `md`
default, `lg`, `xl`); all `div` props are supported.

- `.stack` — Flex base with `min-width: 0` for shrinkable content.
- `.row` — Horizontal direction.
- `.column` — Vertical direction.
- `.xs` — 0.25rem gap.
- `.sm` — 0.5rem gap.
- `.md` — 1rem gap.
- `.lg` — 1.5rem gap.
- `.xl` — 2rem gap.

#### `Text`

**Props:** `variant` (`default`, `muted`, or `mono`); all paragraph props are
supported. `default` uses only `.text`; there is no `.default` class.

- `.text` — Sets the standard text color.
- `.muted` — Uses the muted text color.
- `.mono` — Uses the monospace face at 0.9em.

### Controls

#### `Button`

**Props:** `variant` (`secondary` default, `primary`, `ghost`), `size` (`md`
default, `sm`), and `mono`; native button props are supported and `type`
defaults to `button`.

- `.button` — Inline-flex pill base with alignment, spacing, border, cursor, and transitions.
- `.button:disabled` — Halves opacity and restores the default cursor.
- `.sm` — Compact padding and 0.8125rem type.
- `.md` — Standard padding and 0.875rem type.
- `.primary` — Solid text-color background with surface-color label and border.
- `.primary:hover:not(:disabled)` — Softens the enabled primary background and border.
- `.secondary` — Surface background with hairline border and standard text.
- `.secondary:hover:not(:disabled)` — Applies the hover tint when enabled.
- `.ghost` — Transparent background with standard text.
- `.ghost:hover:not(:disabled)` — Applies the hover tint when enabled.
- `.mono` — Monospace technical label at 0.8125rem.

#### `Checkbox`

**Props:** native input props except `type`; the component always renders
`type="checkbox"`.

- `.checkbox` — 1rem square native checkbox with a monochrome accent and border.

#### `IconButton`

**Props:** required `icon` React element and `aria-label`; `variant`
(`secondary` default or `ghost`) and `size` (`md` default or `sm`). Native
button attributes are otherwise supported, and `type` defaults to `button`.

- `.square` — Removes padding so the icon button is square.
- `.sm` — 28px width and height.
- `.md` — 32px width and height.
- `.square > svg` — Sizes a direct SVG icon to 16px square.

`IconButton` also composes `Button`'s `.button`, `.secondary` or `.ghost`, their
enabled-hover selectors, and `.button:disabled`.

#### `Switch`

**Props:** native input props except `type`; always renders a checkbox with
`role="switch"`.

- `.switch` — Custom 2.25rem × 1.25rem pill track with border, cursor, and transitions.
- `.switch::before` — Draws the circular thumb in its unchecked position.
- `.switch:checked` — Fills the checked track with the text color.
- `.switch:checked::before` — Slides the thumb right and removes its border.
- `.switch:disabled` — Halves opacity and restores the default cursor.

### Forms

#### `Field`

**Props:** required `label` and one control React element; optional `hint` and
`error` strings. It generates `id`, `htmlFor`, `aria-describedby`, and
`aria-invalid` wiring while preserving a consumer-provided control `id`.

- `.field` — Vertical flex layout with a small gap.
- `.label` — Medium-weight 0.875rem label.
- `.hint` — Muted 0.8125rem help text.
- `.error` — Danger-colored 0.8125rem flex line for the inline warning icon and message.

#### `FileInput`

**Props:** native input attributes except `type`; always renders `type="file"`.

- `.input` — Full-width raised-surface file control with 6px radius and pointer cursor.
- `.input:hover` — Strengthens the border color.
- `.input:disabled` — Mutes the text color.

#### `RadioGroup`

**Props:** required `label`, `name`, and `options` (`value`, `label`, optional
`disabled`). Use `value` for controlled selection or `defaultValue` for
uncontrolled selection; `onChange` receives the fieldset change event.

- `.group` — Borderless fieldset.
- `.legend` — Medium-weight 0.875rem group caption with bottom spacing.
- `.options` — Vertical flex list with an 8px gap.
- `.option` — Horizontal label/radio layout with pointer cursor.
- `.radio` — Native monochrome-accented radio without default margin.

#### `Select`

**Props:** all native `select` props.

- `.select` — Pill-shaped native select with hairline border and surface background.

#### `TextArea`

**Props:** all native `textarea` attributes.

- `.area` — Full-width, vertically resizable area with an 80px minimum height and 12px radius.
- `.area::placeholder` — Mutes placeholder text.
- `.area:hover` — Strengthens the border color.
- `.area:disabled` — Mutes the text color.

#### `TextInput`

**Props:** all native input attributes.

- `.input` — Full-width raised-surface pill input with hairline border.
- `.input::placeholder` — Mutes placeholder text.
- `.input:hover` — Strengthens the border color.
- `.input:disabled` — Mutes the text color.

### Feedback

#### `EmptyState`

**Props:** required `title`; optional `description`, single `action` React node,
`className`, and `ref`.

- `.empty` — Centered raised-surface card with vertical spacing, padding, border, and 12px radius.
- `.action` — Adds top separation before the optional action.

#### `Progress`

**Props:** all native `progress` props; set `value`/`max` for determinate
progress or omit `value` for indeterminate. Pair it with a visible text label
connected through `aria-describedby` or a label.

- `.progress` — Gives the native progress bar a monochrome accent.

#### `Spinner`

**Props:** all native `span` props. The spinner sets `aria-hidden="true"` by
default; pair it with an accessible loading label, such as `VisuallyHidden`.

- `.spinner` — Circular 1rem border spinner using the `spin` keyframe animation.
- `.spinner` under `prefers-reduced-motion: reduce` — Replaces rotation with
  the `pulse` opacity animation.

The module defines `@keyframes spin` for a full rotation and `@keyframes pulse`
for a 50%-progress opacity dip.

#### `Status`

**Props:** required string `children`; `tone` (`neutral` default, `success`,
`warning`, `danger`) changes only the decorative dot. Neutral uses `.dot`
alone; there is no `.neutral` class.

- `.status` — Inline-flex label with dot spacing and 0.875rem type.
- `.dot` — 0.5rem circular dot, muted by default and hidden from assistive tech by the component.
- `.success` — Success-color dot.
- `.warning` — Warning-color dot.
- `.danger` — Danger-color dot.

#### `Tag`

**Props:** `tone` (`neutral` default, `success`, `warning`, `danger`) plus all
span props. Neutral uses `.tag` alone; there is no `.neutral` class.

- `.tag` — Compact inline-flex label with border, hover-surface background, and 6px radius.
- `.success` — Success background and foreground.
- `.warning` — Warning background and foreground.
- `.danger` — Danger background and foreground.

#### `VisuallyHidden`

**Props:** `as` (`span` default or `div`), standard HTML attributes, and `ref`.
Content remains available to assistive technology without occupying visible space.

- `.hidden` — Clips content to an absolute 1px box with no wrapping or visible border.

### Overlay & navigation

#### `Dialog`

**Props:** required controlled `open` and `title` React node; optional
`onOpenChange` reports explicit, close-button, and native Escape/close paths.
Other native `dialog` props except `title` are supported.

- `.dialog` — Responsive flat dialog with surface background, hairline border, and 12px radius.
- `.dialog::backdrop` — Applies the single flat scrim.
- `.header` — Flex header that separates the title and close button.
- `.title` — Rounded, semibold 1.125rem dialog title.

#### `Menu`

**Props:** required `trigger` React node plus native `details` props, including
`open`, `defaultOpen`, and `onToggle`.

- `.menu` — Relative inline-block positioning context for the panel.
- `.trigger` — Pill summary trigger with border, surface background, and pointer cursor.
- `.trigger::-webkit-details-marker` — Hides the native WebKit disclosure marker.
- `.trigger:hover` — Applies the hover tint.
- `.panel` — Absolute dropdown panel with minimum width, stacking, padding, border, and 6px radius.

#### `MenuItem`

**Props:** `href` renders an anchor instead of the default `type="button"`
button. `onClick` receives an `HTMLElement` event and closes the nearest
`details` before invoking the consumer callback; native disabled behavior
applies to button items.

- `.item` — Full-width flex item with padding, 6px radius, aligned text, and pointer cursor.
- `.item:hover` — Applies the hover tint.

#### `Navigation`

**Props:** required `aria-label` and `items` (`href`/`label` pairs); optional
`current` marks the matching item with `aria-current="page"`. Other native
`nav` props are supported. Items are composed from `Stack` and linked `Row`.

- `.nav` — Sets 0.875rem navigation type.
- `.nav a[aria-current="page"]` — Emphasizes the current linked row with weight and hover tint.
