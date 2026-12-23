"use client";

import { useState, type FormEvent } from "react";
import { flushSync } from "react-dom";
import { Button, Field, Stack, Text, TextInput } from "@esplanade/ui";

import styles from "./page.module.css";

export function SignupForm() {
  const [error, setError] = useState<string>();
  const [submitted, setSubmitted] = useState(false);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const email = form.elements.namedItem("email") as HTMLInputElement;
    const value = email.value.trim();
    const nextError =
      value === ""
        ? "Enter your email address."
        : !email.validity.valid
          ? "Enter a valid email address."
          : undefined;

    // Render the error state first so the focused field is announced with its message.
    flushSync(() => {
      setError(nextError);
      setSubmitted(!nextError);
    });
    if (nextError) email.focus();
    // TODO: send the address to the updates list once a signup endpoint exists.
  }

  function handleChange(event: FormEvent<HTMLFormElement>) {
    const { name } = event.target as HTMLInputElement;
    if (name !== "email") return;
    setError(undefined);
    setSubmitted(false);
  }

  return (
    <form noValidate onSubmit={handleSubmit} onChange={handleChange}>
      <Stack gap="sm">
        <Field label="Email address" hint="One email when Esplanade launches." error={error}>
          <TextInput
            type="email"
            name="email"
            placeholder="you@example.com"
            autoComplete="email"
            required
          />
        </Field>
        <Button type="submit" variant="primary" className={styles.submitButton}>
          Notify me
        </Button>
        {submitted ? (
          <Text role="status">You&apos;re on the list. We&apos;ll be in touch.</Text>
        ) : null}
      </Stack>
    </form>
  );
}
