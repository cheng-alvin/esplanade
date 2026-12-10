import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Spinner.module.css";

export function Spinner({ className, ...props }: ComponentProps<"span">) {
  return <span aria-hidden="true" className={clsx(styles.spinner, className)} {...props} />;
}
