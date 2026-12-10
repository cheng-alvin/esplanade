import clsx from "clsx";
import type { ComponentProps, ReactNode } from "react";

import styles from "./Menu.module.css";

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

export type MenuItemProps =
  | ({ as?: "button" } & ComponentProps<"button">)
  | ({ as: "a" } & ComponentProps<"a">);

export function MenuItem({ as = "button", className, ...props }: MenuItemProps) {
  const classNames = clsx(styles.item, className);

  if (as === "a") {
    return <a className={classNames} {...(props as ComponentProps<"a">)} />;
  }
  return <button type="button" className={classNames} {...(props as ComponentProps<"button">)} />;
}
