---
name: ble-peripheral-service
description: >
  Add or extend a Bluetooth LE GATT service or characteristic in the Esplanade Swift
  client (apple/EsplanadeCore/Sources/EsplanadeCore/BLE/). Use whenever the user wants
  the device to advertise or expose something over BLE, add a characteristic
  (read/write/notify), handle central subscriptions, wire advertising, change
  PeripheralServiceManager, or work with CoreBluetooth peripheral code in this repo,
  even if they just say "device discovery", "nearby devices", or "BLE service".
---

# BLE Peripheral Service

The BLE layer in `EsplanadeCore` splits CoreBluetooth's peripheral role into three
pieces so each service and characteristic owns its own behavior instead of one giant
delegate switch. Architecture and current gaps: `apple/docs/ARCHITECTURE.md`.

```
PeripheralServiceManager  — owns CBPeripheralManager, routes ATT requests by UUID
  PeripheralService        — base class; routes to its characteristics
    BasePeripheralCharacteristic — base class; offset-aware read/write, subscriptions
```

## Rules

- Everything is `@MainActor`, and `EsplanadeCore` builds in Swift 6 language mode.
  Keep new types `@MainActor` and strict-concurrency clean; the manager creates its
  `CBPeripheralManager` with `queue: nil` (main queue), which is why this is safe.
- Log with `os.Logger(subsystem: "com.cheng-alvin.EsplanadeCore", category: "...")`;
  no `print`. Follow the repo comment policy (AGENTS.md): doc comments on public API,
  `// MARK:` sections, no narration.
- Types are currently internal. Make something `public` only when an app target
  needs it, and deliberately.
- Don't add CoreBluetooth logic to the manager for one service's needs; put it in the
  service or characteristic.

## Adding a characteristic

Subclass `BasePeripheralCharacteristic`, giving it a UUID, properties, and permissions
that agree with each other (a `.write` property needs `.writeable`; `.notify` needs
subscribers to be tracked, which the base class does):

```swift
@MainActor
final class ExampleCharacteristic: BasePeripheralCharacteristic {
    init() {
        super.init(
            uuid: CBUUID(string: "<generated-uuid>"),
            properties: [.read, .write, .notify],
            permissions: [.readable, .writeable]
        )
    }
}
```

The base class already handles reads (including `offset`, `.invalidOffset` past the
end), multi-part writes, and subscribe/unsubscribe bookkeeping. Override
`handleReadRequest` / `handleWriteRequests` only to validate or react; call `super`
for the default storage behavior, and return the right `CBATTError.Code`.
Generate fresh 128-bit UUIDs for custom services and characteristics rather than reusing
the 16-bit SIG range.

## Adding a service

Subclass `PeripheralService` and pass its characteristics:

```swift
@MainActor
final class ExampleService: PeripheralService {
    init() {
        super.init(
            uuid: CBUUID(string: "<generated-uuid>"),
            characteristics: [ExampleCharacteristic()]
        )
    }
}
```

Then register and advertise from whatever owns the manager:

```swift
manager.delegate = self
manager.add(service: service)
// in peripheralManager(_:didUpdateState:), once state == .poweredOn:
manager.startAdvertising("Esplanade", with: [service.uuid])
```

Advertising silently does nothing if it is already running, if no UUIDs are passed, or
if the radio is not powered on; check `bluetoothState` and the logs when debugging.

## Gotchas

- Characteristic UUID lookup happens by service UUID, then characteristic UUID; two
  services with the same UUID collide (the second `add(service:)` is ignored with a
  warning).
- Write batches are acknowledged once, against the first request — that is correct for
  CoreBluetooth; don't respond per request.
- Notifying subscribers: `updateAndNotify(value:via:)` needs the `CBPeripheralManager`,
  which the manager keeps private. If you need notifications, add a manager-level
  method that calls it, instead of exposing the property.
- `CBManagerState` already has a `CustomStringConvertible` conformance in the manager
  file; don't redeclare it.
- Background use requires the Bluetooth background modes and a `restoreIdentifier`
  passed to `PeripheralServiceManager(restoreIdentifier:)`; the delegate receives
  `willRestoreState`.
- Don't build or run unless the user asks (AGENTS.md).
