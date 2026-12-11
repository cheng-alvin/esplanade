"use client";

import { useEffect, useId, useRef } from "react";
import clsx from "clsx";
import type { ComponentProps, ReactNode } from "react";

import { IconButton } from "../icon-button/IconButton";
import styles from "../../styles/components/dialog.module.css";

export interface DialogProps extends Omit<ComponentProps<"dialog">, "title"> {
  open: boolean;
  /** Called when the dialog closes, including the native Esc (cancel) path. */
  onOpenChange?: (open: boolean) => void;
  title: ReactNode;
}

export function Dialog({
  open,
  onOpenChange,
  title,
  children,
  className,
  ...props
}: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    if (!open && dialog.open) dialog.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      className={clsx(styles.dialog, className)}
      onClose={() => onOpenChange?.(false)}
      onCancel={() => onOpenChange?.(false)}
      {...props}
    >
      <div className={styles.header}>
        <h2 id={titleId} className={styles.title}>
          {title}
        </h2>
        <IconButton
          aria-label="Close"
          icon={<span aria-hidden="true">✕</span>}
          onClick={() => ref.current?.close()}
        />
      </div>
      {children}
    </dialog>
  );
}
