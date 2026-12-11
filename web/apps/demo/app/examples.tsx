"use client";

import { useState } from "react";
import {
  Button,
  Card,
  Checkbox,
  Dialog,
  Field,
  FileInput,
  Heading,
  IconButton,
  Menu,
  MenuItem,
  RadioGroup,
  Select,
  Stack,
  Switch,
  Text,
  TextArea,
  TextInput,
} from "@esplanade/ui";

import styles from "./page.module.css";

function PlusIcon() {
  return (
    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" aria-hidden="true">
      <path d="M8 3v10M3 8h10" />
    </svg>
  );
}

export function ControlsExample() {
  const [checked, setChecked] = useState(true);
  const [enabled, setEnabled] = useState(false);
  const [additions, setAdditions] = useState(0);

  return (
    <div className={styles.grid}>
      <Card>
        <Stack gap="md">
          <Heading level={3}>Button</Heading>
          <Stack direction="row" gap="sm" className={styles.wrap}>
            <Button variant="primary">Primary</Button>
            <Button>Secondary</Button>
            <Button variant="ghost">Ghost</Button>
            <Button size="sm" mono>
              Small mono
            </Button>
            <Button disabled>Disabled</Button>
          </Stack>
        </Stack>
      </Card>

      <Card>
        <Stack gap="md">
          <Heading level={3}>IconButton</Heading>
          <Stack direction="row" gap="sm" className={styles.wrap}>
            <IconButton
              aria-label="Add device"
              icon={<PlusIcon />}
              onClick={() => setAdditions((count) => count + 1)}
            />
            <IconButton aria-label="Add device" icon={<PlusIcon />} variant="ghost" size="sm" />
          </Stack>
          <Text variant="muted" aria-live="polite">
            Add device activated {additions} {additions === 1 ? "time" : "times"}.
          </Text>
        </Stack>
      </Card>

      <Card>
        <Stack gap="md">
          <Heading level={3}>Checkbox</Heading>
          <label className={styles.choice}>
            <Checkbox
              checked={checked}
              onChange={(event) => setChecked(event.currentTarget.checked)}
            />
            Sync clipboard
          </label>
          <Text variant="muted" aria-live="polite">
            Clipboard sync is {checked ? "on" : "off"}.
          </Text>
        </Stack>
      </Card>

      <Card>
        <Stack gap="md">
          <Heading level={3}>Switch</Heading>
          <label className={styles.choice}>
            <Switch
              checked={enabled}
              onChange={(event) => setEnabled(event.currentTarget.checked)}
            />
            Discover nearby devices
          </label>
          <label className={styles.choice}>
            <Switch disabled />
            Disabled switch
          </label>
          <Text variant="muted" aria-live="polite">
            Discovery is {enabled ? "enabled" : "disabled"}.
          </Text>
        </Stack>
      </Card>
    </div>
  );
}

export function FormExamples() {
  const [deviceName, setDeviceName] = useState("Esplanade Mac");
  const [notes, setNotes] = useState("");
  const [destination, setDestination] = useState("mac");
  const [channel, setChannel] = useState("stable");
  const [fileName, setFileName] = useState("No file selected");

  return (
    <Stack gap="lg">
      <div className={styles.grid}>
        <Field
          label="Device name"
          hint="This name is visible to your other devices."
          error={deviceName.trim() ? undefined : "Enter a device name."}
        >
          <TextInput
            value={deviceName}
            onChange={(event) => setDeviceName(event.currentTarget.value)}
            placeholder="Device name"
          />
        </Field>

        <Field label="Destination device">
          <Select
            value={destination}
            onChange={(event) => setDestination(event.currentTarget.value)}
          >
            <option value="mac">MacBook Pro</option>
            <option value="phone">iPhone</option>
            <option value="tablet">iPad</option>
          </Select>
        </Field>

        <Field label="Attachment" hint={fileName}>
          <FileInput
            onChange={(event) =>
              setFileName(event.currentTarget.files?.[0]?.name ?? "No file selected")
            }
          />
        </Field>
      </div>

      <Field label="Transfer note" hint="Add an optional note for this transfer.">
        <TextArea
          value={notes}
          onChange={(event) => setNotes(event.currentTarget.value)}
          placeholder="What are you sending?"
          rows={4}
        />
      </Field>

      <RadioGroup
        label="Release channel"
        name="release-channel"
        options={[
          { value: "stable", label: "Stable" },
          { value: "beta", label: "Beta" },
          { value: "nightly", label: "Nightly (unavailable)", disabled: true },
        ]}
        value={channel}
        onChange={(event) => {
          if (event.target instanceof HTMLInputElement) setChannel(event.target.value);
        }}
      />

      <Text variant="muted" aria-live="polite">
        Destination: {destination}. Release channel: {channel}. Note length: {notes.length}.
      </Text>
    </Stack>
  );
}

export function DialogExample() {
  const [open, setOpen] = useState(false);

  return (
    <Card>
      <Stack gap="md">
        <Heading level={3}>Dialog</Heading>
        <Text variant="muted">
          Open a native modal dialog, then close it with Done, Close, or Escape.
        </Text>
        <div>
          <Button variant="primary" aria-haspopup="dialog" onClick={() => setOpen(true)}>
            Open dialog
          </Button>
        </div>
        <Dialog open={open} onOpenChange={setOpen} title="Send to MacBook Pro?">
          <Stack gap="lg">
            <Text>The selected files will be encrypted and sent directly to this device.</Text>
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Button variant="primary" onClick={() => setOpen(false)}>
                Done
              </Button>
              <Button onClick={() => setOpen(false)}>Cancel</Button>
            </Stack>
          </Stack>
        </Dialog>
      </Stack>
    </Card>
  );
}

export function MenuExample() {
  const [open, setOpen] = useState(false);
  const [action, setAction] = useState("No action selected");

  return (
    <Card>
      <Stack gap="md">
        <Heading level={3}>Menu & MenuItem</Heading>
        <div>
          <Menu trigger="Device actions" onToggle={(event) => setOpen(event.currentTarget.open)}>
            <MenuItem onClick={() => setAction("Rename selected")}>Rename</MenuItem>
            <MenuItem href="#forms" onClick={() => setAction("Settings link selected")}>
              Form settings
            </MenuItem>
            <MenuItem disabled>Unavailable action</MenuItem>
          </Menu>
        </div>
        <Text variant="muted" aria-live="polite">
          Menu is {open ? "open" : "closed"}. {action}.
        </Text>
      </Stack>
    </Card>
  );
}
