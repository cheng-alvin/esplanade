import clsx from "clsx";
import type { LucideIcon } from "lucide-react";
import type { ComponentProps, Ref } from "react";

import styles from "../styles/components/icon-button.module.css";

export interface IconButtonProps extends Omit<ComponentProps<"button">, "children"> {
  /** Lucide icon to render. */
  icon: LucideIcon;
  variant?: "primary" | "secondary" | "outline" | "ghost";
  size?: "sm" | "md";
  /** Accessible name for the icon-only button. */
  "aria-label": string;
  ref?: Ref<HTMLButtonElement>;
}

export function IconButton({
  icon: Icon,
  variant = "secondary",
  size = "md",
  className,
  ref,
  type = "button",
  ...props
}: IconButtonProps) {
  const iconSize = size === "sm" ? 16 : 20;

  return (
    <button
      ref={ref}
      type={type}
      className={clsx(styles.iconButton, styles[variant], styles[size], className)}
      {...props}
    >
      <Icon size={iconSize} strokeWidth={2} aria-hidden="true" />
    </button>
  );
}
