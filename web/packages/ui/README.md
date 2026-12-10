# @esplanade/ui

Shared React component library for Esplanade web apps. Flat and monochrome,
hairline borders instead of shadows, system fonts only, native elements.

## Design rules encoded by the components

- Pill radius (`--radius-pill`): `Button`, `IconButton`, `TextInput`, `Select` —
  Ollama-style monochrome controls; primary is solid text-on-surface, never blue.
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
- `Field` wires `htmlFor`/`id` and `aria-describedby`; `IconButton` and
  `Spinner` require a label so controls are never nameless.
- Light/dark, reduced motion and forced colours come from
  `src/styles/tokens.css`; import it (plus `reset.css`) once per app.
