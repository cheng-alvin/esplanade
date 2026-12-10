import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Separator.module.css";

export type SeparatorProps = ComponentProps<"hr">;

export function Separator({ className, ref, ...props }: SeparatorProps) {
  return <hr ref={ref} className={clsx(styles.separator, className)} {...props} />;
}
