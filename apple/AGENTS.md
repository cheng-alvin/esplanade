# AGENTS.md — apple/

Guidance for working in `apple/`, the Swift client. The root [`AGENTS.md`](../AGENTS.md) holds cross-cutting rules; this file adds Apple specifics.

## Layout

```
Esplanade.xcodeproj    app targets: EsplanadeiOS, EsplanadeMacOS
EsplanadeCore/         Swift package (tools 6.3, Swift 6 mode) — BLE peripheral layer
EsplanadeiOS/          iOS app target (SwiftUI)
EsplanadeMacOS/        macOS app target (SwiftUI)
docs/                  Apple client docs (ARCHITECTURE.md)
```

## Conventions

- BLE code is `@MainActor`-isolated throughout; preserve that when extending
  `PeripheralServiceManager`, `PeripheralService`, `PeripheralCharacteristic`, or
  `BasePeripheralCharacteristic`.
- `EsplanadeCore` builds in Swift 6 language mode; the app targets use
  `SWIFT_DEFAULT_ACTOR_ISOLATION = MainActor`. Keep new core code strict-concurrency
  clean. Core types are currently internal — add `public` deliberately when an app
  target needs a type.
- Use `os.Logger` with subsystem `com.cheng-alvin.EsplanadeCore` and a per-component
  category; no `print`.
- iOS design philosophy: deliberate minimalism. No filler UI (quick actions, stat
  cards, tips banners); favor native iOS interaction patterns; embrace empty space.
- Carry the "What → Where" interaction model (select content, then select a destination
  device) into other screens where it fits instead of reinventing the flow per feature.
- The app targets use Xcode file-system-synchronized groups: files added under
  `EsplanadeiOS/` or `EsplanadeMacOS/` join the target automatically, so don't edit
  `project.pbxproj` to add source files.

Docs: `docs/ARCHITECTURE.md`.
