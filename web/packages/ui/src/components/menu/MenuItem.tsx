import type { ButtonHTMLAttributes, MouseEventHandler, Ref } from "react";

import { cn } from "../../cn";
import styles from "./MenuItem.module.css";

export interface MenuItemProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "onClick" | "type"> {
  /** Render as a link instead of a button. */
  href?: string;
  onClick?: MouseEventHandler<HTMLElement>;
  ref?: Ref<HTMLButtonElement | HTMLAnchorElement>;
}

export function MenuItem({ href, className, onClick, ref, children, ...rest }: MenuItemProps) {
  const handleClick: MouseEventHandler<HTMLElement> = (event) => {
    event.currentTarget.closest("details")?.removeAttribute("open");
    onClick?.(event);
  };

  if (href !== undefined) {
    return (
      <a
        ref={ref as Ref<HTMLAnchorElement>}
        href={href}
        className={cn(styles.item, className)}
        onClick={handleClick as MouseEventHandler<HTMLAnchorElement>}
        {...rest}
      >
        {children}
      </a>
    );
  }

  return (
    <button
      ref={ref as Ref<HTMLButtonElement>}
      type="button"
      className={cn(styles.item, className)}
      onClick={handleClick as MouseEventHandler<HTMLButtonElement>}
      {...rest}
    >
      {children}
    </button>
  );
}
