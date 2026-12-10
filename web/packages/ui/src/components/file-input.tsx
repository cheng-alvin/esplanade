import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./file-input.module.css";

export const FileInput = forwardRef<HTMLInputElement, ComponentPropsWithoutRef<"input">>(
  ({ className, ...rest }, ref) => (
    <input ref={ref} type="file" className={clsx(styles.file, className)} {...rest} />
  ),
);

FileInput.displayName = "FileInput";
