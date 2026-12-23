import { cloneElement, useId } from "react";
import clsx from "clsx";
import type { ComponentProps, ReactElement } from "react";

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

  const control = children as ReactElement<{
    id?: string;
    "aria-describedby"?: string;
    "aria-invalid"?: boolean;
  }>;
  const controlId = control.props.id ?? id;

  const describedBy =
    [control.props["aria-describedby"], hint && hintId, error && errorId]
      .filter(Boolean)
      .join(" ") || undefined;

  const wired = cloneElement(control, {
    id: controlId,
    "aria-describedby": describedBy,
    ...(error ? { "aria-invalid": true } : {}),
  });

  return (
    <div className={clsx(styles.field, className)} {...props}>
      <label className={styles.label} htmlFor={controlId}>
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
          {error}
        </p>
      ) : null}
    </div>
  );
}
