import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/spinner.module.css";

export type SpinnerProps = ComponentProps<"span">;

/**
 * Decorative loading indicator, hidden from assistive tech; always pair it
 * with visually hidden text (e.g. a <VisuallyHidden> label) naming the wait.
 */
export function Spinner({ className, ...props }: SpinnerProps) {
  return <span aria-hidden="true" className={clsx(styles.spinner, className)} {...props} />;
}
