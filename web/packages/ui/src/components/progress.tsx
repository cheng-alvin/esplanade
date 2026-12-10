import clsx from "clsx";
import styles from "./progress.module.css";

type ProgressProps = {
  label: string;
  value: number;
  max?: number;
  className?: string;
};

export function Progress({ label, value, max = 100, className }: ProgressProps) {
  return (
    <div className={clsx(styles.progress, className)}>
      <span className={styles.meta}>
        <span>{label}</span>
        <span>
          {value} / {max}
        </span>
      </span>
      <progress className={styles.bar} value={value} max={max} aria-label={label} />
    </div>
  );
}
