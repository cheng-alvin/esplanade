import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Card.module.css";

export function Card({ className, ...props }: ComponentProps<"div">) {
  return <div className={clsx(styles.card, className)} {...props} />;
}
