import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/link.module.css";

export type LinkProps = ComponentProps<"a">;

export function Link({ className, ref, ...props }: LinkProps) {
  return <a ref={ref} className={clsx(styles.link, className)} {...props} />;
}
