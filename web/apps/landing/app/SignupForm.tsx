"use client";

import { useState, type FormEvent } from "react";
import { Button, Field, Stack, Text, TextInput } from "@esplanade/ui";

import styles from "./page.module.css";

export function SignupForm() {
  const [submitted, setSubmitted] = useState(false);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    // TODO: send the email address to the waitlist service.
    setSubmitted(true);
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <Stack gap="md">
        <Field label="Email address" hint="We'll only send the release announcement.">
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
