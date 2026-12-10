import type { ComponentPropsWithoutRef, ReactNode } from "react";
import clsx from "clsx";
import styles from "./status-badge.module.css";

type StatusBadgeProps = Omit<ComponentPropsWithoutRef<"span">, "children"> & {
  tone?: "neutral" | "positive" | "warning" | "negative";
  children: ReactNode;
};

export function StatusBadge({ tone = "neutral", className, children, ...rest }: StatusBadgeProps) {
  return (
    <span className={clsx(styles.badge, styles[tone], className)} {...rest}>
      <span className={styles.dot} aria-hidden="true" />
      {children}
    </span>
  );
}
