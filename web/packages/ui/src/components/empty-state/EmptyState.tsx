import clsx from "clsx";
import type { ReactNode, Ref } from "react";

import { Heading } from "../heading/Heading";
import { Text } from "../text/Text";
import styles from "../../styles/components/empty-state.module.css";

export interface EmptyStateProps {
  title: string;
  description?: string;
  /** Optional single action, rendered below the description. */
  action?: ReactNode;
  className?: string;
  ref?: Ref<HTMLDivElement>;
}

export function EmptyState({ title, description, action, className, ref }: EmptyStateProps) {
  return (
    <div ref={ref} className={clsx(styles.empty, className)}>
      <Heading level={3}>
        {title}
      </Heading>
      {description ? <Text variant="muted">{description}</Text> : null}
      {action ? <div className={styles.action}>{action}</div> : null}
    </div>
  );
}
