import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./card.module.css";

export function Card({ className, ...rest }: ComponentPropsWithoutRef<"div">) {
  return <div className={clsx(styles.card, className)} {...rest} />;
}
