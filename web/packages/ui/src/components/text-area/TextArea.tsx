import clsx from "clsx";
import type { TextareaHTMLAttributes, Ref } from "react";

import styles from "./TextArea.module.css";

export interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  ref?: Ref<HTMLTextAreaElement>;
}

export function TextArea({ className, ref, ...rest }: TextAreaProps) {
  return <textarea ref={ref} className={clsx(styles.area, className)} {...rest} />;
}
