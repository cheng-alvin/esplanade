import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./nav.module.css";

type NavProps = ComponentPropsWithoutRef<"nav"> & {
  label: string;
};

export function Nav({ label, className, children, ...rest }: NavProps) {
  return (
    <nav aria-label={label} className={clsx(styles.nav, className)} {...rest}>
      <ul className={styles.list}>{children}</ul>
    </nav>
  );
}

type NavItemProps = ComponentPropsWithoutRef<"a"> & {
  active?: boolean;
};

export const NavItem = forwardRef<HTMLAnchorElement, NavItemProps>(
  ({ active = false, className, ...rest }, ref) => (
    <li className={styles.item}>
      <a
        ref={ref}
        aria-current={active ? "page" : undefined}
        className={clsx(styles.link, active && styles.active, className)}
        {...rest}
      />
    </li>
  ),
);

NavItem.displayName = "NavItem";
