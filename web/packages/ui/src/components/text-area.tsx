import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./text-area.module.css";

export const TextArea = forwardRef<HTMLTextAreaElement, ComponentPropsWithoutRef<"textarea">>(
  ({ className, ...rest }, ref) => (
    <textarea ref={ref} className={clsx(styles.textArea, className)} {...rest} />
  ),
);

TextArea.displayName = "TextArea";
