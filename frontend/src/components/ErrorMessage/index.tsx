import styles from "./ErrorMessage.module.css";

interface ErrorMessageProps {
  id?: string;
  message?: string;
  reserveSpace?: boolean;
}

export default function ErrorMessage({
  id,
  message,
  reserveSpace = false,
}: ErrorMessageProps) {
  if (message) {
    return (
      <p id={id} className={styles.error} role="alert">
        {message}
      </p>
    );
  }
  if (reserveSpace) {
    return <p className={styles.error} aria-hidden="true" />;
  }
  return null;
}
