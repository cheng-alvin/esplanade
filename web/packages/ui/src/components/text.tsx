import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./text.module.css";

type TextProps = ComponentPropsWithoutRef<"p"> & {
  variant?: "body" | "secondary" | "muted";
};

export function Text({ variant = "body", className, ...rest }: TextProps) {
  return <p className={clsx(styles.text, variant !== "body" && styles[variant], className)} {...rest} />;
}
