import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Checkbox.module.css";

export type CheckboxProps = Omit<ComponentProps<"input">, "type">;

export function Checkbox({ className, ...props }: CheckboxProps) {
  return <input type="checkbox" className={clsx(styles.checkbox, className)} {...props} />;
}
