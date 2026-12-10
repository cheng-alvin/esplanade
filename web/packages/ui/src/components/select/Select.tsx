import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Select.module.css";

export type SelectProps = ComponentProps<"select">;

export function Select({ className, ...props }: SelectProps) {
  return <select className={clsx(styles.select, className)} {...props} />;
}
