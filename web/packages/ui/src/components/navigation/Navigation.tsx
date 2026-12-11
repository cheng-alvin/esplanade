import clsx from "clsx";
import type { ComponentProps } from "react";

import { Row } from "../row/Row";
import { Stack } from "../stack/Stack";
import styles from "../../styles/components/navigation.module.css";

export interface NavigationProps extends Omit<ComponentProps<"nav">, "aria-label"> {
  /** Accessible name announced for the nav landmark. */
  "aria-label": string;
  items: Array<{ href: string; label: string }>;
  /** Path of the active item, rendered with aria-current="page". */
  current?: string;
}

export function Navigation({
  "aria-label": ariaLabel,
  items,
  current,
  className,
  ...props
}: NavigationProps) {
  return (
    <nav aria-label={ariaLabel} className={clsx(styles.nav, className)} {...props}>
      <Stack gap="xs">
        {items.map((item) => (
          <Row
            key={item.href}
            as="a"
            href={item.href}
            aria-current={item.href === current ? "page" : undefined}
          >
            {item.label}
          </Row>
        ))}
      </Stack>
    </nav>
  );
}
