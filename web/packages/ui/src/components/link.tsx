import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./link.module.css";

export const Link = forwardRef<HTMLAnchorElement, ComponentPropsWithoutRef<"a">>(
  ({ className, ...rest }, ref) => (
    <a ref={ref} className={clsx(styles.link, className)} {...rest} />
  ),
);

Link.displayName = "Link";
