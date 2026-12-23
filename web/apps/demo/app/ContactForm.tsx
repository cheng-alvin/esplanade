"use client";

import { useState, type FormEvent } from "react";
import { flushSync } from "react-dom";
import { Button, Card, Field, Heading, Select, Stack, Text, TextInput } from "@esplanade/ui";

import styles from "./page.module.css";

const messages = {
  firstName: "Add your first name.",
  lastName: "Add your last name.",
  company: "Add your company.",
  email: "Add your work email.",
  devices: "Choose an estimate.",
};

type FieldName = keyof typeof messages;
type Errors = Partial<Record<FieldName, string>>;

function validate(form: HTMLFormElement): Errors {
  const data = new FormData(form);
  const email = form.elements.namedItem("email") as HTMLInputElement;
  const errors: Errors = {};

  // Keys are added in field order, so the first one is the field to focus.
  for (const name of Object.keys(messages) as FieldName[]) {
    if (!String(data.get(name) ?? "").trim()) errors[name] = messages[name];
    else if (name === "email" && !email.validity.valid) errors[name] = "Enter a valid email address.";
  }

  return errors;
}

export function ContactForm() {
  const [errors, setErrors] = useState<Errors>({});
  const [sent, setSent] = useState(false);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const next = validate(form);
    const [firstInvalid] = Object.keys(next);

    // Render the error state first so the focused field is announced with its message.
    flushSync(() => {
      setErrors(next);
      setSent(!firstInvalid);
    });
    if (firstInvalid) (form.elements.namedItem(firstInvalid) as HTMLElement).focus();
  }

  function handleChange(event: FormEvent<HTMLFormElement>) {
    const { name } = event.target as HTMLInputElement;
    setErrors((current) => ({ ...current, [name]: undefined }));
    setSent(false);
  }

  return (
    <Card>
      <form noValidate onSubmit={handleSubmit} onChange={handleChange}>
        <Stack gap="lg">
          <Heading level={2}>Talk to us</Heading>
          <div className={styles.pair}>
            <Field label="First name" error={errors.firstName}>
              <TextInput name="firstName" autoComplete="given-name" required />
            </Field>
            <Field label="Last name" error={errors.lastName}>
              <TextInput name="lastName" autoComplete="family-name" required />
            </Field>
          </div>
          <Field label="Company" error={errors.company}>
            <TextInput name="company" autoComplete="organization" required />
          </Field>
          <Field label="Work email" error={errors.email}>
            <TextInput
              type="email"
              name="email"
              placeholder="you@company.com"
              autoComplete="email"
              required
            />
          </Field>
          <Field label="Devices you use" error={errors.devices}>
            <Select name="devices" placeholder="Choose one" required>
              <option value="2">2</option>
              <option value="3-5">3 to 5</option>
              <option value="6+">6 or more</option>
            </Select>
          </Field>
          <Button type="submit" variant="primary">
            Submit
          </Button>
          {sent ? <Text role="status">All fields look good. This demo sends nothing.</Text> : null}
        </Stack>
      </form>
    </Card>
  );
}
