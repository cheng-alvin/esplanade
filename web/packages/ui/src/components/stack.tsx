import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./stack.module.css";

type StackProps = ComponentPropsWithoutRef<"div"> & {
  gap?: "sm" | "md" | "lg";
};

export function Stack({ gap = "md", className, ...rest }: StackProps) {
  return <div className={clsx(styles.stack, styles[gap], className)} {...rest} />;
}
