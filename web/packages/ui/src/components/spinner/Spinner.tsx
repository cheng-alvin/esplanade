import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Spinner.module.css";

export type SpinnerProps = ComponentProps<"span">;

export function Spinner({ className, ...props }: SpinnerProps) {
  return <span aria-hidden="true" className={clsx(styles.spinner, className)} {...props} />;
}
