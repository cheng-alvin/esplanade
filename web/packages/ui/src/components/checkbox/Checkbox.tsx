import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Checkbox.module.css";

export function Checkbox({ className, ...props }: Omit<ComponentProps<"input">, "type">) {
  return <input type="checkbox" className={clsx(styles.checkbox, className)} {...props} />;
}
