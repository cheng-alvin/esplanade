import clsx from "clsx";
import type { InputHTMLAttributes, Ref } from "react";

import styles from "../../styles/components/file-input.module.css";

export interface FileInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "type"> {
  ref?: Ref<HTMLInputElement>;
}

export function FileInput({ className, ref, ...rest }: FileInputProps) {
  return <input ref={ref} type="file" className={clsx(styles.input, className)} {...rest} />;
}
