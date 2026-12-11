import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/separator.module.css";

export type SeparatorProps = ComponentProps<"hr">;

export function Separator({ className, ref, ...props }: SeparatorProps) {
  return <hr ref={ref} className={clsx(styles.separator, className)} {...props} />;
}
