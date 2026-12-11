import clsx from "clsx";
import type { ButtonHTMLAttributes, ReactElement, Ref } from "react";

import buttonStyles from "../../styles/components/button.module.css";
import styles from "../../styles/components/icon-button.module.css";

export interface IconButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label"> {
  /** Single icon element, sized to the button. */
  icon: ReactElement;
  /** Accessible name; required because an icon carries no text. */
  "aria-label": string;
  variant?: "secondary" | "ghost";
  size?: "sm" | "md";
  ref?: Ref<HTMLButtonElement>;
}

export function IconButton({ icon, variant = "secondary", size = "md", className, ref, ...rest }: IconButtonProps) {
  return (
    <button
      ref={ref}
      type="button"
      className={clsx(buttonStyles.button, buttonStyles[variant], styles.square, styles[size], className)}
      {...rest}
    >
      {icon}
    </button>
  );
}
