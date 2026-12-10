import type { ReactNode } from "react";
import styles from "./spinner.module.css";

export function Spinner({ children = "Loading" }: { children?: ReactNode }) {
  return (
    <span className={styles.wrapper}>
      <span className={styles.indicator} aria-hidden="true" />
      <span className={styles.srOnly}>{children}</span>
    </span>
  );
}
