import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Block.module.css";

export type BlockProps = ComponentProps<"div">;

export function Block({ className, ...props }: BlockProps) {
  return <div className={clsx(styles.block, className)} {...props} />;
}
