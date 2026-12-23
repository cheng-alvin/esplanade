import clsx from "clsx";
import type { InputHTMLAttributes, Ref } from "react";

import control from "../../styles/components/control.module.css";
import surface from "../../styles/components/surface.module.css";

export interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
}

export function TextInput({ className, ref, ...rest }: TextInputProps) {
  return <input ref={ref} className={clsx(surface.filled, control.control, className)} {...rest} />;
}
