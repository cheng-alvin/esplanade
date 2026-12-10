import type { ComponentPropsWithoutRef, ReactNode } from "react";
import clsx from "clsx";
import styles from "./menu.module.css";

type MenuProps = {
  trigger: ReactNode;
  children: ReactNode;
  className?: string;
};

export function Menu({ trigger, children, className }: MenuProps) {
  return (
    <details className={clsx(styles.menu, className)}>
      <summary className={styles.trigger}>{trigger}</summary>
      <div className={styles.panel}>{children}</div>
    </details>
  );
}

export function MenuItem({ className, type = "button", ...rest }: ComponentPropsWithoutRef<"button">) {
  return <button type={type} className={clsx(styles.item, className)} {...rest} />;
}
