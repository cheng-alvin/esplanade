import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Block.module.css";

export type BlockProps = ComponentProps<"div">;

export function Block({ className, ref, ...props }: BlockProps) {
  return <div ref={ref} className={clsx(styles.block, className)} {...props} />;
}
