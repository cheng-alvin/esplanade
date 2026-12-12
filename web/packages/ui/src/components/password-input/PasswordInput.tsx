"use client";

import clsx from "clsx";
import { useState } from "react";
import type { InputHTMLAttributes, Ref } from "react";

import styles from "../../styles/components/password-input.module.css";

export interface PasswordInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "type"> {
  ref?: Ref<HTMLInputElement>;
}

export function PasswordInput({ className, ref, ...props }: PasswordInputProps) {
  const [visible, setVisible] = useState(false);

  return (
    <div className={styles.wrapper}>
      <input
        ref={ref}
        type={visible ? "text" : "password"}
        className={clsx(styles.input, className)}
        {...props}
      />
      <button
        type="button"
        className={styles.toggle}
        aria-label={visible ? "Hide password" : "Show password"}
        aria-pressed={visible}
        disabled={props.disabled}
        onClick={() => setVisible((current) => !current)}
      >
        {visible ? "Hide" : "Show"}
      </button>
    </div>
  );
}
