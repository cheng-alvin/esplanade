"use client";

import clsx from "clsx";
import { useState } from "react";
import type { ComponentProps } from "react";

import control from "../../styles/components/control.module.css";
import styles from "../../styles/components/password-input.module.css";
import surface from "../../styles/components/surface.module.css";

export type PasswordInputProps = Omit<ComponentProps<"input">, "type">;

export function PasswordInput({ className, ref, disabled, ...props }: PasswordInputProps) {
  const [visible, setVisible] = useState(false);

  return (
    <div className={styles.wrapper}>
      <input
        ref={ref}
        type={visible ? "text" : "password"}
        disabled={disabled}
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        className={clsx(surface.filled, control.control, styles.input, className)}
        {...props}
      />
      <button
        type="button"
        className={styles.toggle}
        disabled={disabled}
        aria-label={visible ? "Hide password" : "Show password"}
        onClick={() => setVisible((current) => !current)}
      >
        {visible ? "Hide" : "Show"}
      </button>
    </div>
  );
}
