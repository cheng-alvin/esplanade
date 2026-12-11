import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/row.module.css";

export type RowProps =
  | ({ as?: "div" } & ComponentProps<"div">)
  | ({ as: "button" } & ComponentProps<"button">)
  | ({ as: "a" } & ComponentProps<"a">);

/** Full-width row that tints on hover; the list and navigation unit. */
export function Row({ as = "div", className, ...props }: RowProps) {
  const classNames = clsx(styles.row, className);

  if (as === "button") {
    return <button type="button" className={classNames} {...(props as ComponentProps<"button">)} />;
  }
  if (as === "a") {
    return <a className={classNames} {...(props as ComponentProps<"a">)} />;
  }
  return <div className={classNames} {...(props as ComponentProps<"div">)} />;
}
