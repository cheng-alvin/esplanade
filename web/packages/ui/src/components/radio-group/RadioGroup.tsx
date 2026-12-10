import type { FieldsetHTMLAttributes, Ref } from "react";

import { cn } from "../../cn";
import styles from "./RadioGroup.module.css";

export interface RadioGroupProps extends FieldsetHTMLAttributes<HTMLFieldSetElement> {
  /** Visible caption rendered as the group's legend. */
  label: string;
  name: string;
  options: Array<{ value: string; label: string; disabled?: boolean }>;
  ref?: Ref<HTMLFieldSetElement>;
}

export function RadioGroup({ label, name, options, className, ref, ...rest }: RadioGroupProps) {
  return (
    <fieldset ref={ref} className={cn(styles.group, className)} {...rest}>
      <legend className={styles.legend}>{label}</legend>
      <div className={styles.options}>
        {options.map((option) => (
          <label key={option.value} className={styles.option}>
            <input
              type="radio"
              name={name}
              value={option.value}
              disabled={option.disabled}
              className={styles.radio}
            />
            {option.label}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
