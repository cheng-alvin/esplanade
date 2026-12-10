import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./code.module.css";

export function Code({ className, ...rest }: ComponentPropsWithoutRef<"code">) {
  return <code className={clsx(styles.code, className)} {...rest} />;
}
