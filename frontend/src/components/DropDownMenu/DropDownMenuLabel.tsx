import { ReactNode } from "react";
import styles from "./DropDownMenu.module.css";

interface DropDownMenuLabelProps {
  children: ReactNode;
}

export default function DropDownMenuLabel({ children }: DropDownMenuLabelProps) {
  return <div className={styles.label}>{children}</div>;
}