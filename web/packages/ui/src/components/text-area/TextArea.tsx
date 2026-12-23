import clsx from "clsx";
import type { ComponentProps } from "react";

import control from "../../styles/components/control.module.css";
import surface from "../../styles/components/surface.module.css";
import styles from "../../styles/components/text-area.module.css";

export type TextAreaProps = ComponentProps<"textarea">;

export function TextArea({ rows = 4, className, ref, ...props }: TextAreaProps) {
  return (
    <textarea
      ref={ref}
      rows={rows}
      className={clsx(surface.filled, control.control, styles.textarea, className)}
      {...props}
    />
  );
}
