import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./select.module.css";

export const Select = forwardRef<HTMLSelectElement, ComponentPropsWithoutRef<"select">>(
  ({ className, ...rest }, ref) => (
    <span className={styles.wrapper}>
      <select ref={ref} className={clsx(styles.select, className)} {...rest} />
      <span className={styles.caret} aria-hidden="true" />
    </span>
  ),
);

Select.displayName = "Select";
