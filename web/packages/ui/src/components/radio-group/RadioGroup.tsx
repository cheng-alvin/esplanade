import clsx from "clsx";
import type { ChangeEvent, FieldsetHTMLAttributes, Ref } from "react";

import styles from "../../styles/components/radio-group.module.css";

export interface RadioGroupProps extends FieldsetHTMLAttributes<HTMLFieldSetElement> {
  /** Visible caption rendered as the group's legend. */
  label: string;
  name: string;
  options: Array<{ value: string; label: string; disabled?: boolean }>;
  /** Selected value in controlled mode; omit for uncontrolled use with `defaultValue`. */
  value?: string;
  defaultValue?: string;
  onChange?: (event: ChangeEvent<HTMLFieldSetElement>) => void;
  ref?: Ref<HTMLFieldSetElement>;
}

export function RadioGroup({
  label,
  name,
  options,
  value,
  defaultValue,
  className,
  ref,
  ...rest
}: RadioGroupProps) {
  const controlled = value !== undefined;

  return (
    <fieldset ref={ref} className={clsx(styles.group, className)} {...rest}>
      <legend className={styles.legend}>{label}</legend>
      <div className={styles.options}>
        {options.map((option) => (
          <label key={option.value} className={styles.option}>
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={controlled ? option.value === value : undefined}
              defaultChecked={controlled ? undefined : option.value === defaultValue}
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
