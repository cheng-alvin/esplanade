import { forwardRef } from "react";
import type { ComponentPropsWithoutRef, ReactNode } from "react";
import clsx from "clsx";
import styles from "./radio.module.css";

type RadioGroupProps = ComponentPropsWithoutRef<"fieldset"> & {
  label: ReactNode;
};

export function RadioGroup({ label, className, children, ...rest }: RadioGroupProps) {
  return (
    <fieldset className={clsx(styles.group, className)} {...rest}>
      <legend className={styles.legend}>{label}</legend>
      {children}
    </fieldset>
  );
}

type RadioProps = Omit<ComponentPropsWithoutRef<"input">, "type"> & {
  label: ReactNode;
};

export const Radio = forwardRef<HTMLInputElement, RadioProps>(
  ({ label, className, ...rest }, ref) => (
    <label className={clsx(styles.radio, className)}>
      <input ref={ref} type="radio" {...rest} />
      <span>{label}</span>
    </label>
  ),
);

Radio.displayName = "Radio";
