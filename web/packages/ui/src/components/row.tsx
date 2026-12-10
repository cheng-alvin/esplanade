import type { ComponentPropsWithoutRef, ReactNode } from "react";
import clsx from "clsx";
import styles from "./row.module.css";

type RowProps = ComponentPropsWithoutRef<"div"> & {
  leading?: ReactNode;
  trailing?: ReactNode;
};

export function Row({ leading, trailing, className, children, ...rest }: RowProps) {
  return (
    <div className={clsx(styles.row, className)} {...rest}>
      {leading ? <span className={styles.slot}>{leading}</span> : null}
      <span className={styles.content}>{children}</span>
      {trailing ? <span className={styles.slot}>{trailing}</span> : null}
    </div>
  );
}
