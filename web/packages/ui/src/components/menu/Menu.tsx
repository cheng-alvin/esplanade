import clsx from "clsx";
import type { ComponentProps, ReactNode } from "react";

import styles from "../../styles/components/menu.module.css";

export interface MenuProps extends ComponentProps<"details"> {
  /** Content of the pill trigger rendered inside <summary>. */
  trigger: ReactNode;
}

export function Menu({ trigger, className, children, ...props }: MenuProps) {
  return (
    <details className={clsx(styles.menu, className)} {...props}>
      <summary className={styles.trigger}>{trigger}</summary>
      <div className={styles.panel}>{children}</div>
    </details>
  );
}
