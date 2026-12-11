import clsx from "clsx";
import type { AnchorHTMLAttributes, ButtonHTMLAttributes, MouseEventHandler, Ref } from "react";

import styles from "../../styles/components/menu-item.module.css";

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
        className={clsx(styles.item, className)}
        onClick={handleClick as MouseEventHandler<HTMLAnchorElement>}
        {...(rest as AnchorHTMLAttributes<HTMLAnchorElement>)}
      >
        {children}
      </a>
    );
  }

  return (
    <button
      ref={ref as Ref<HTMLButtonElement>}
      type="button"
      className={clsx(styles.item, className)}
      onClick={handleClick as MouseEventHandler<HTMLButtonElement>}
      {...rest}
    >
      {children}
    </button>
  );
}
