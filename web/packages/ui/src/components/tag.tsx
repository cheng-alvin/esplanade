import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./tag.module.css";

export function Tag({ className, ...rest }: ComponentPropsWithoutRef<"span">) {
  return <span className={clsx(styles.tag, className)} {...rest} />;
}
