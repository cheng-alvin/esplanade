"use client";

import { useEffect, useRef } from "react";
import type { ComponentPropsWithoutRef, MouseEvent } from "react";
import clsx from "clsx";
import styles from "./dialog.module.css";

type DialogProps = ComponentPropsWithoutRef<"dialog"> & {
  open: boolean;
  onClose: () => void;
};

export function Dialog({ open, onClose, className, children, ...rest }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);

  const handleBackdropClick = (event: MouseEvent<HTMLDialogElement>) => {
    if (event.target === ref.current) {
      onClose();
    }
  };

  return (
    <dialog
      ref={ref}
      className={clsx(styles.dialog, className)}
      onClose={onClose}
      onClick={handleBackdropClick}
      {...rest}
    >
      {children}
    </dialog>
  );
}
