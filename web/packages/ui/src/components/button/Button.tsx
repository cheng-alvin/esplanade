import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "../../styles/components/button.module.css";

export interface ButtonProps extends ComponentProps<"button"> {
  variant?: "primary" | "secondary" | "outline" | "ghost";
  size?: "sm" | "md";
  /** Renders the label in the monospace face for technical labels. */
  mono?: boolean;
  ref?: Ref<HTMLButtonElement>;
}

export function Button({
  variant = "secondary",
  size = "md",
  mono = false,
  className,
  ref,
  type = "button",
  ...props
}: ButtonProps) {
  return (
    <button
      ref={ref}
      type={type}
      className={clsx(styles.button, styles[variant], styles[size], mono && styles.mono, className)}
      {...props}
    />
  );
}
