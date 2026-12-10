import { forwardRef } from "react";
import type { ComponentPropsWithoutRef, ReactNode } from "react";
import clsx from "clsx";
import styles from "./switch.module.css";

type SwitchProps = Omit<ComponentPropsWithoutRef<"input">, "type"> & {
  label: ReactNode;
};

export const Switch = forwardRef<HTMLInputElement, SwitchProps>(
  ({ label, className, ...rest }, ref) => (
    <label className={clsx(styles.switch, className)}>
      <input ref={ref} type="checkbox" role="switch" className={styles.input} {...rest} />
      <span className={styles.track} aria-hidden="true">
        <span className={styles.thumb} />
      </span>
      <span>{label}</span>
    </label>
  ),
);

Switch.displayName = "Switch";
