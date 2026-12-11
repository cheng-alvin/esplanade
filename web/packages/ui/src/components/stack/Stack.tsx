import clsx from "clsx";
import type { ComponentProps, Ref } from "react";

import styles from "../../styles/components/stack.module.css";

export type StackGap = "xs" | "sm" | "md" | "lg" | "xl";

export interface StackProps extends ComponentProps<"div"> {
  direction?: "row" | "column";
  gap?: StackGap;
  ref?: Ref<HTMLDivElement>;
}

/** Flex container with preset gaps; the base for block layouts. */
export function Stack({ direction = "column", gap = "md", className, ref, ...props }: StackProps) {
  return (
    <div
      ref={ref}
      className={clsx(styles.stack, styles[direction], styles[gap], className)}
      {...props}
    />
  );
}
