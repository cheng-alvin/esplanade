import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/block.module.css";

export type BlockProps = ComponentProps<"div">;

export function Block({ className, ref, ...props }: BlockProps) {
  return <div ref={ref} className={clsx(styles.block, className)} {...props} />;
}
