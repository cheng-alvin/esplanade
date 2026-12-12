import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "../../styles/components/select.module.css";

export interface SelectProps extends ComponentProps<"select"> {
  placeholder?: string;
  ref?: Ref<HTMLSelectElement>;
}

export function Select({
  children,
  className,
  defaultValue,
  placeholder,
  ref,
  value,
  ...props
}: SelectProps) {
  return (
    <div className={styles.wrapper}>
      <select
        ref={ref}
        className={clsx(styles.select, className)}
        defaultValue={
          defaultValue ?? (placeholder !== undefined && value === undefined ? "" : undefined)
        }
        value={value}
        {...props}
      >
        {placeholder !== undefined ? (
          <option value="" disabled hidden>
            {placeholder}
          </option>
        ) : null}
        {children}
      </select>
      <svg
        className={styles.chevron}
        viewBox="0 0 16 16"
        width="16"
        height="16"
        aria-hidden="true"
      >
        <path
          d="m4 6 4 4 4-4"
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
