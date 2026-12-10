import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Separator.module.css";

export type SeparatorProps = ComponentProps<"hr">;

export function Separator({ className, ...props }: SeparatorProps) {
  return <hr className={clsx(styles.separator, className)} {...props} />;
}
