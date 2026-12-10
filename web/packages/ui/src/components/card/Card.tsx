import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "./Card.module.css";

export type CardProps = ComponentProps<"div">;

export function Card({ className, ref, ...props }: CardProps) {
  return <div ref={ref} className={clsx(styles.card, className)} {...props} />;
}
