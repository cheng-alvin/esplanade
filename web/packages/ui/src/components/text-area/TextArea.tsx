import clsx from "clsx";
import type { Ref, TextareaHTMLAttributes } from "react";

import styles from "../../styles/components/text-area.module.css";

export interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  ref?: Ref<HTMLTextAreaElement>;
}

export function TextArea({ className, ref, rows = 4, ...rest }: TextAreaProps) {
  return (
    <textarea ref={ref} rows={rows} className={clsx(styles.textarea, className)} {...rest} />
  );
}
