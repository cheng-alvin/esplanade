import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./text-input.module.css";

export const TextInput = forwardRef<HTMLInputElement, ComponentPropsWithoutRef<"input">>(
  ({ className, ...rest }, ref) => (
    <input ref={ref} className={clsx(styles.input, className)} {...rest} />
  ),
);

TextInput.displayName = "TextInput";
