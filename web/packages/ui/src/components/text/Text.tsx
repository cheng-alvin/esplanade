import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/text.module.css";

export interface TextProps extends ComponentProps<"p"> {
  /** "muted" dims secondary text; "mono" sets the technical monospace face. */
  variant?: "default" | "muted" | "mono";
}

export function Text({ variant = "default", className, ...props }: TextProps) {
  return <p className={clsx(styles.text, styles[variant], className)} {...props} />;
}
