import clsx from "clsx";
import type { HTMLAttributes, Ref } from "react";

import styles from "../../styles/components/visually-hidden.module.css";

export interface VisuallyHiddenProps extends HTMLAttributes<HTMLElement> {
  /** Element to render; defaults to "span". */
  as?: "span" | "div";
  ref?: Ref<HTMLElement>;
}

export function VisuallyHidden({ as = "span", className, ref, ...rest }: VisuallyHiddenProps) {
  const classNames = clsx(styles.hidden, className);

  if (as === "div") {
    return <div ref={ref as Ref<HTMLDivElement>} className={classNames} {...rest} />;
  }
  return <span ref={ref as Ref<HTMLSpanElement>} className={classNames} {...rest} />;
}
