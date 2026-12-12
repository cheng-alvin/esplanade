import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/card.module.css";

export type CardProps = ComponentProps<"div">;

export function Card({ className, ref, ...props }: CardProps) {
  return <div ref={ref} className={clsx(styles.card, className)} {...props} />;
}
