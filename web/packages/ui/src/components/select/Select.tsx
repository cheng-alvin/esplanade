import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/select.module.css";

export type SelectProps = ComponentProps<"select">;

export function Select({ className, ref, ...props }: SelectProps) {
  return <select ref={ref} className={clsx(styles.select, className)} {...props} />;
}
