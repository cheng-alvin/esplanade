import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Separator.module.css";

export function Separator({ className, ...props }: ComponentProps<"hr">) {
  return <hr className={clsx(styles.separator, className)} {...props} />;
}
