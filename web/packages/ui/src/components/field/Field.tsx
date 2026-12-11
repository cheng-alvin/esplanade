import { cloneElement, useId } from "react";
import clsx from "clsx";
import type { ComponentProps, ReactElement, ReactNode } from "react";

import styles from "../../styles/components/field.module.css";

export interface FieldProps extends ComponentProps<"div"> {
  label: string;
  hint?: string;
  error?: string;
  /** Single control element; receives the generated id and described-by wiring. */
  children: ReactElement;
}

export function Field({ label, hint, error, children, className, ...props }: FieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;

  const describedBy =
    [hint ? hintId : null, error ? errorId : null].filter(Boolean).join(" ") || undefined;

  const control = children as ReactElement<{
    id?: string;
    "aria-describedby"?: string;
    "aria-invalid"?: boolean;
  }>;

  const wired = cloneElement(control, {
    id: control.props.id ?? id,
    "aria-describedby": describedBy,
    ...(error ? { "aria-invalid": true } : {}),
  });

  return (
    <div className={clsx(styles.field, className)} {...props}>
      <label className={styles.label} htmlFor={control.props.id ?? id}>
        {label}
      </label>
      {wired}
      {hint ? (
        <p id={hintId} className={styles.hint}>
          {hint}
        </p>
      ) : null}
      {error ? (
        <p id={errorId} className={styles.error}>
          <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
            <path d="M8 1.5 15 14H1L8 1.5z" fill="currentColor" />
            <rect x="7.25" y="6" width="1.5" height="4" rx="0.75" fill="var(--color-surface)" />
            <rect x="7.25" y="11.5" width="1.5" height="1.5" rx="0.75" fill="var(--color-surface)" />
          </svg>
          {error}
        </p>
      ) : null}
    </div>
  );
}
