import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./heading.module.css";

type HeadingProps = ComponentPropsWithoutRef<"h1"> & {
  level?: 1 | 2 | 3 | 4 | 5 | 6;
};

export function Heading({ level = 2, className, ...rest }: HeadingProps) {
  const Tag = `h${level}` as "h1";
  return <Tag className={clsx(styles.heading, className)} {...rest} />;
}
