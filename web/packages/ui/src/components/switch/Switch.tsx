import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Switch.module.css";

export type SwitchProps = Omit<ComponentProps<"input">, "type">;

export function Switch({ className, ...props }: SwitchProps) {
  return <input type="checkbox" role="switch" className={clsx(styles.switch, className)} {...props} />;
}
