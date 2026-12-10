import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./separator.module.css";

export function Separator({ className, ...rest }: ComponentPropsWithoutRef<"hr">) {
  return <hr className={clsx(styles.separator, className)} {...rest} />;
}
