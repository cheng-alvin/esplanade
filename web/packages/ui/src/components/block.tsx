import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./block.module.css";

export function Block({ className, ...rest }: ComponentPropsWithoutRef<"div">) {
  return <div className={clsx(styles.block, className)} {...rest} />;
}
