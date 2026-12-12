import clsx from "clsx";
import type { InputHTMLAttributes, Ref } from "react";

import styles from "../../styles/components/text-input.module.css";

export interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
}

export function TextInput({ className, ref, ...rest }: TextInputProps) {
  return <input ref={ref} className={clsx(styles.input, className)} {...rest} />;
}
