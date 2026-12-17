# Apple Client Architecture

The Apple client lives in `apple/`: an Xcode project with two app targets and a local
Swift package, `EsplanadeCore`, intended to be shared between them.

## Current state

- `EsplanadeiOS` and `EsplanadeMacOS` are still the Xcode SwiftUI template (a "Hello,
  world!" `ContentView` and an `App` entry point each).
- `EsplanadeCore` contains only a BLE peripheral layer. It is **not yet linked** to
  either app target (their Frameworks build phases are empty and the project has no
  package reference).
- There is no Central (scanner) side, no networking client for the server, and no tests.

## Layout

```
apple/
├── Esplanade.xcodeproj/        iOS + macOS app targets
├── EsplanadeCore/              local Swift package
│   ├── Package.swift           swift-tools-version 6.3, Swift 6 language mode
│   └── Sources/EsplanadeCore/BLE/
│       ├── PeripheralServiceManager.swift
│       ├── PeripheralService.swift
│       └── PeripheralCharacteristic.swift
├── EsplanadeiOS/               iOS app sources (SwiftUI)
├── EsplanadeMacOS/             macOS app sources (SwiftUI)
├── EsplanadeIcon.icon/         app icon (Icon Composer), layer image Rickett.png
└── buildServer.json            xcode-build-server config for editor tooling
```

## Build settings that matter

| Setting | Value |
| --- | --- |
| Package platforms | macOS 11, iOS 14 |
| Package language mode | Swift 6 |
| App deployment targets | iOS 26.5, macOS 26.5 |
| App `SWIFT_VERSION` | 5.0, with `SWIFT_DEFAULT_ACTOR_ISOLATION = MainActor` and approachable concurrency |
| Bundle IDs | `com.cheng-alvin.EsplanadeiOS`, `com.cheng-alvin.EsplanadeMacOS` |
| macOS | App Sandbox and Hardened Runtime on |
| Targets | iPhone and iPad (`1,2`); no Catalyst, no Designed-for-iPad on Mac or Vision |

Both app targets use file-system-synchronized groups, so source files added inside
`EsplanadeiOS/` or `EsplanadeMacOS/` are picked up without editing the project file.
`buildServer.json` holds an absolute workspace path; regenerate it with
`xcode-build-server` if the checkout location changes.

## BLE peripheral layer

Everything is `@MainActor` and uses CoreBluetooth's `CBPeripheralManager`. The layer
turns CoreBluetooth's single delegate callback stream into per-service and
per-characteristic objects.

```
PeripheralServiceManager  (owns CBPeripheralManager, routes ATT requests)
   └─ PeripheralServiceProtocol  ← PeripheralService (base class)
         └─ PeripheralCharacteristic  ← BasePeripheralCharacteristic (base class)
```

**`PeripheralServiceManager`** (`NSObject`, `CBPeripheralManagerDelegate`):

- `init(restoreIdentifier:)` creates the peripheral manager with the power-alert option
  and optional state-restoration ID.
- `add(service:)` builds the `CBMutableService`, registers it, and records the
  implementation by service UUID; duplicates are logged and ignored. `remove(service:)`
  and `cleanup()` undo this.
- `startAdvertising(_:with:)` requires non-empty service UUIDs and a powered-on radio,
  and silently returns when already advertising. `stopAdvertising()` is a no-op when idle.
- Read, write, subscribe, and unsubscribe requests are looked up by the
  characteristic's service UUID and forwarded to that service's implementation.
  Unknown services answer `.attributeNotFound`. Write batches are answered once, against
  the first request, as CoreBluetooth requires.
- State changes, advertising results, state restoration, and "ready to update
  subscribers" are forwarded to `PeripheralServiceManagerDelegate`.
- `CBManagerState` gains a `CustomStringConvertible` conformance here; don't redeclare
  it.

**`PeripheralServiceProtocol` / `PeripheralService`:** a service has a `uuid`,
`isPrimary`, and characteristics. The base class takes `PeripheralCharacteristic`
objects (setting `peripheralCharacteristics` rebuilds the mutable characteristics) and
routes reads, writes, and subscription changes to the matching characteristic by UUID;
unknown characteristics answer `.requestNotSupported`.

**`PeripheralCharacteristic` / `BasePeripheralCharacteristic`:** holds `uuid`,
`properties`, `permissions`, the cached `value`, and `subscribedCentrals`. The base
class implements offset-aware reads (`.invalidOffset` past the end), offset-aware writes
(offset 0 replaces; later offsets append or splice; gaps are `.invalidOffset`),
subscription tracking by central identifier, and `updateAndNotify(value:via:)`.

Known gaps in this layer:

- Types are internal, so an app target cannot use them until they are made `public`
  deliberately.
- `PeripheralServiceManager` keeps its `CBPeripheralManager` private, so
  `updateAndNotify(value:via:)` has no caller outside the manager. Add a manager-level
  notify method rather than exposing the property.
- No concrete Esplanade services or UUIDs are defined yet.

## Design direction

Deliberate minimalism on iOS: no filler UI, native interaction patterns, empty space is
fine. The "What → Where" model — select content, then select a destination device — is
the default flow for sharing features.
