import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Tag.module.css";

export interface TagProps extends ComponentProps<"span"> {
  /** Muted meaning tint; always pair with visible text carrying the meaning. */
  tone?: "neutral" | "success" | "warning" | "danger";
}

export function Tag({ tone = "neutral", className, ...props }: TagProps) {
  return <span className={clsx(styles.tag, styles[tone], className)} {...props} />;
}
