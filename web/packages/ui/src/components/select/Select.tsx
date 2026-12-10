import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Select.module.css";

export function Select({ className, ...props }: ComponentProps<"select">) {
  return <select className={clsx(styles.select, className)} {...props} />;
}
