import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Block.module.css";

export function Block({ className, ...props }: ComponentProps<"div">) {
  return <div className={clsx(styles.block, className)} {...props} />;
}
