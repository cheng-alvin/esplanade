import type { HTMLAttributes, Ref } from "react";

import { cn } from "../../cn";
import styles from "./VisuallyHidden.module.css";

export interface VisuallyHiddenProps extends HTMLAttributes<HTMLElement> {
  /** Element to render; defaults to "span". */
  as?: "span" | "div";
  ref?: Ref<HTMLElement>;
}

export function VisuallyHidden({ as: Tag = "span", className, ref, ...rest }: VisuallyHiddenProps) {
  return <Tag ref={ref} className={cn(styles.hidden, className)} {...rest} />;
}
