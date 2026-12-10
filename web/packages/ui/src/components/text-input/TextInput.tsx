import type { InputHTMLAttributes, Ref } from "react";

import { cn } from "../../cn";
import styles from "./TextInput.module.css";

export interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
}

export function TextInput({ className, ref, ...rest }: TextInputProps) {
  return <input ref={ref} className={cn(styles.input, className)} {...rest} />;
}
