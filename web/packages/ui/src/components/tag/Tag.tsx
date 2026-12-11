import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "../../styles/components/tag.module.css";

export interface TagProps extends ComponentProps<"span"> {
  /** Muted meaning tint; always pair with visible text carrying the meaning. */
  tone?: "neutral" | "success" | "warning" | "danger";
  ref?: Ref<HTMLSpanElement>;
}

export function Tag({ tone = "neutral", className, ref, ...props }: TagProps) {
  return <span ref={ref} className={clsx(styles.tag, styles[tone], className)} {...props} />;
}
