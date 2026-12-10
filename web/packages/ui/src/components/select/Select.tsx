import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Select.module.css";

export type SelectProps = ComponentProps<"select">;

export function Select({ className, ref, ...props }: SelectProps) {
  return <select ref={ref} className={clsx(styles.select, className)} {...props} />;
}
