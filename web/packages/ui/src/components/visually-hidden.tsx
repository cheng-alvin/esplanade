import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./visually-hidden.module.css";

export function VisuallyHidden({ className, ...rest }: ComponentPropsWithoutRef<"span">) {
  return <span className={clsx(styles.srOnly, className)} {...rest} />;
}
