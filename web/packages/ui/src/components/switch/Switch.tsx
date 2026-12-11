import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/switch.module.css";

export type SwitchProps = Omit<ComponentProps<"input">, "type">;

export function Switch({ className, ref, ...props }: SwitchProps) {
  return (
    <input
      type="checkbox"
      role="switch"
      ref={ref}
      className={clsx(styles.switch, className)}
      {...props}
    />
  );
}
