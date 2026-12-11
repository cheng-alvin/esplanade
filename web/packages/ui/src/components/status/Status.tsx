import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/status.module.css";

export interface StatusProps extends ComponentProps<"span"> {
  /** Dot tint only; the label text must carry the meaning on its own. */
  tone?: "neutral" | "success" | "warning" | "danger";
  children: string;
}

export function Status({ tone = "neutral", className, children, ...props }: StatusProps) {
  return (
    <span className={clsx(styles.status, className)} {...props}>
      <span aria-hidden="true" className={clsx(styles.dot, styles[tone])} />
      {children}
    </span>
  );
}
