import { forwardRef } from "react";
import type { ComponentPropsWithoutRef } from "react";
import clsx from "clsx";
import styles from "./icon-button.module.css";

type IconButtonProps = Omit<ComponentPropsWithoutRef<"button">, "aria-label"> & {
  "aria-label": string;
};

export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(
  ({ className, type = "button", ...rest }, ref) => (
    <button ref={ref} type={type} className={clsx(styles.iconButton, className)} {...rest} />
  ),
);

IconButton.displayName = "IconButton";
