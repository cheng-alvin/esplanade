import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Link.module.css";

export function Link({ className, ...props }: ComponentProps<"a">) {
  return <a className={clsx(styles.link, className)} {...props} />;
}
