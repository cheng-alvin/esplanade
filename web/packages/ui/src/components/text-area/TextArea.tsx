import type { TextareaHTMLAttributes, Ref } from "react";

import { cn } from "../../cn";
import styles from "./TextArea.module.css";

export interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  ref?: Ref<HTMLTextAreaElement>;
}

export function TextArea({ className, ref, ...rest }: TextAreaProps) {
  return <textarea ref={ref} className={cn(styles.area, className)} {...rest} />;
}
