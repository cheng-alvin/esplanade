import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Checkbox.module.css";

export type CheckboxProps = Omit<ComponentProps<"input">, "type">;

export function Checkbox({ className, ref, ...props }: CheckboxProps) {
  return <input type="checkbox" ref={ref} className={clsx(styles.checkbox, className)} {...props} />;
}
