import clsx from "clsx";
import type { ComponentProps } from "react";

import styles from "../../styles/components/code-block.module.css";
import surface from "../../styles/components/surface.module.css";

export type CodeBlockProps = ComponentProps<"pre">;

export function CodeBlock({ className, children, ref, ...props }: CodeBlockProps) {
  return (
    <pre ref={ref} className={clsx(surface.filled, styles.block, className)} {...props}>
      <code>{children}</code>
    </pre>
  );
}
