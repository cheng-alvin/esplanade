import type { ButtonHTMLAttributes, ReactElement, Ref } from "react";

import { cn } from "../../cn";
import buttonStyles from "../button/Button.module.css";
import styles from "./IconButton.module.css";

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
      className={cn(buttonStyles.button, buttonStyles[variant], styles.square, styles[size], className)}
      {...rest}
    >
      {icon}
    </button>
  );
}
