import clsx from "clsx";
import type { ComponentProps } from "react";

import control from "../../styles/components/control.module.css";
import styles from "../../styles/components/select.module.css";
import surface from "../../styles/components/surface.module.css";

export interface SelectProps extends ComponentProps<"select"> {
  /** Label of a disabled first option, shown until a value is chosen. */
  placeholder?: string;
}

export function Select({
  placeholder,
  value,
  defaultValue,
  className,
  children,
  ref,
  ...props
}: SelectProps) {
  const initialValue = defaultValue ?? (placeholder ? "" : undefined);

  return (
    <div className={styles.wrapper}>
      <select
        ref={ref}
        className={clsx(surface.filled, control.control, styles.select, className)}
        value={value}
        defaultValue={value === undefined ? initialValue : undefined}
        {...props}
      >
        {placeholder ? (
          <option value="" disabled hidden>
            {placeholder}
          </option>
        ) : null}
        {children}
      </select>
      <svg className={styles.chevron} viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
        <path
          d="m2.5 5.5 5.5 5.5 5.5-5.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    </div>
  );
}
