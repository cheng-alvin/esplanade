import clsx from "clsx";
import type { ComponentProps, ElementType } from "react";

import styles from "../../styles/components/heading.module.css";

export type HeadingLevel = 1 | 2 | 3 | 4 | 5 | 6;

export interface HeadingProps extends ComponentProps<"h1"> {
  /** Semantic level rendered as its heading element. */
  level?: HeadingLevel;
}

export function Heading({ level = 2, className, ...props }: HeadingProps) {
  const Tag = `h${level}` as ElementType;

  return <Tag className={clsx(styles.heading, styles[`h${level}`], className)} {...props} />;
}
