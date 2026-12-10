import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "./Stack.module.css";

export type StackGap = "xs" | "sm" | "md" | "lg" | "xl";

export interface StackProps extends ComponentProps<"div"> {
  direction?: "row" | "column";
  gap?: StackGap;
}

/** Flex container with preset gaps; the base for block layouts. */
export function Stack({ direction = "column", gap = "md", className, ...props }: StackProps) {
  return (
    <div className={clsx(styles.stack, styles[direction], styles[gap], className)} {...props} />
  );
}
