import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Button.module.css";

export interface ButtonProps extends ComponentProps<"button"> {
  variant?: "primary" | "secondary" | "ghost";
  size?: "sm" | "md";
  /** Renders the label in the monospace face for technical labels. */
  mono?: boolean;
}

export function Button({
  variant = "secondary",
  size = "md",
  mono = false,
  className,
  type = "button",
  ...props
}: ButtonProps) {
  return (
    <button
      type={type}
      className={clsx(styles.button, styles[variant], styles[size], mono && styles.mono, className)}
      {...props}
    />
  );
}
