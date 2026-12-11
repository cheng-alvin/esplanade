import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/progress.module.css";

export type ProgressProps = ComponentProps<"progress">;

/**
 * Native progress bar; omit `value` for indeterminate. Always pair it with a
 * visible text label (e.g. "Copying… 3 of 10") and point aria-describedby or
 * a <label> at that text — the bar alone is not an accessible status.
 */
export function Progress({ className, ref, ...props }: ProgressProps) {
  return <progress ref={ref} className={clsx(styles.progress, className)} {...props} />;
}
