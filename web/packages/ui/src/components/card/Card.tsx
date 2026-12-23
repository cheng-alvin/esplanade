import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/card.module.css";
import surface from "../../styles/components/surface.module.css";

export interface CardProps extends ComponentProps<"div"> {
  /** "filled" is the grey highlight box for summaries and callouts. */
  variant?: "bordered" | "filled";
}

export function Card({ variant = "bordered", className, ref, ...props }: CardProps) {
  return (
    <div
      ref={ref}
      className={clsx(
        variant === "filled" ? [surface.filled, styles.filled] : styles.card,
        className,
      )}
      {...props}
    />
  );
}
