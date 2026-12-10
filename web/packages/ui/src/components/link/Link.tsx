import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Link.module.css";

export type LinkProps = ComponentProps<"a">;

export function Link({ className, ref, ...props }: LinkProps) {
  return <a ref={ref} className={clsx(styles.link, className)} {...props} />;
}
