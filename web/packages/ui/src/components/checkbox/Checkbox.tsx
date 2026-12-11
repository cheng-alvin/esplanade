import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/checkbox.module.css";

export type CheckboxProps = Omit<ComponentProps<"input">, "type">;

export function Checkbox({ className, ref, ...props }: CheckboxProps) {
  return <input type="checkbox" ref={ref} className={clsx(styles.checkbox, className)} {...props} />;
}
