import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Card.module.css";

export type CardProps = ComponentProps<"div">;

export function Card({ className, ...props }: CardProps) {
  return <div className={clsx(styles.card, className)} {...props} />;
}
