import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Link.module.css";

export type LinkProps = ComponentProps<"a">;

export function Link({ className, ...props }: LinkProps) {
  return <a className={clsx(styles.link, className)} {...props} />;
}
