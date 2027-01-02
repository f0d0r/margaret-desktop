import { useEffect, useState } from "react";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import type { BookDetails } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";
import { Button } from "../Button";
import { Icon } from "../Icon";
import { Rating } from "../Rating";
import styles from "./BookInspector.module.css";

export interface BookInspectorProps {
  details: BookDetails;
}

const FORMAT_CHIP_ALIASES: Record<string, string> = {
  AZW: "mobi",
  AZW3: "mobi",
  KF8: "mobi",
  FB2: "fb",
  FB3: "fb",
  FBZ: "fb",
  KEPUB: "epub",
};

function formatChipClass(format: string): string {
  const key = format.toUpperCase();
  return styles[`chip_${FORMAT_CHIP_ALIASES[key] ?? key.toLowerCase()}`] ?? "";
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  const units = ["KB", "MB", "GB"];
  let value = bytes / 1024;
  let unit = units[0];
  for (let i = 1; i < units.length && value >= 1024; i++) {
    value /= 1024;
    unit = units[i];
  }
  return `${value.toFixed(1)} ${unit}`;
}

function schemeLabel(scheme: string, value: string): string {
  const key = scheme.toLowerCase();
  if (key === "isbn") {
    const digits = value.replace(/[^0-9Xx]/g, "");
    if (digits.length === 13) return "ISBN-13";
    if (digits.length === 10) return "ISBN-10";
    return "ISBN";
  }
  if (key === "calibre") return "Calibre UUID";
  return scheme.charAt(0).toUpperCase() + scheme.slice(1);
}

type MetaIconName = "BookOpen" | "Series" | "Globe" | "Clock";

interface MetaRow {
  icon: MetaIconName;
  key: string;
  val: string;
}

/**
 * Right-hand details panel for the selected book (draft inspector):
 * blurred cover ambient, large cover, title/authors, stars, description,
 * meta list, identifiers, tags and the formats list. Empty sections
 * hide themselves.
 */
export function BookInspector({ details }: BookInspectorProps) {
  const { locale } = useLanguage();
  const [coverFailed, setCoverFailed] = useState(false);
  useEffect(() => {
    setCoverFailed(false);
  }, [details.coverUrl]);
  const coverSrc = details.coverUrl && !coverFailed ? details.coverUrl : "/assets/no-cover.png";

  const authors = (details.authors ?? []).map((a) => a.name).join(", ");

  const languageNames = (details.languages ?? [])
    .map((code) => {
      try {
        return new Intl.DisplayNames([locale], { type: "language" }).of(code) ?? code;
      } catch {
        return code;
      }
    })
    .filter(Boolean);

  const dateFmt = new Intl.DateTimeFormat(locale, { dateStyle: "medium" });
  const formatDate = (raw: string | null | undefined) => {
    if (!raw) return "";
    const parsed = new Date(raw);
    return Number.isNaN(parsed.getTime()) ? raw : dateFmt.format(parsed);
  };

  const seriesValue = details.series
    ? details.seriesPosition
      ? `${details.series.name} #${details.seriesPosition}`
      : details.series.name
    : "";

  const metaRows: MetaRow[] = (
    [
      { icon: "BookOpen", key: m.metaPublisher(), val: details.publisher?.name ?? "" },
      { icon: "Series", key: m.metaSeries(), val: seriesValue },
      { icon: "Globe", key: m.metaLanguage(), val: languageNames.join(", ") },
      { icon: "Clock", key: m.metaAdded(), val: formatDate(details.createdAt) },
    ] as MetaRow[]
  ).filter((row) => row.val);

  const identifiers = details.identifiers ?? [];
  const tags = details.tags ?? [];
  const files = details.files ?? [];

  return (
    <div className={styles.inspector}>
      <img
        className={styles.ambient}
        src={details.coverUrl ?? "/assets/no-cover.png"}
        alt=""
        aria-hidden="true"
      />
      <div className={styles.shade} aria-hidden="true" />

      <div className={styles.inner}>
        <div className={styles.topRow}>
          {/* Placeholder: the book action menu arrives with a later ticket. */}
          <Button variant="circle" icon="More" aria-label={m.moreActions()} title={m.moreActions()} disabled />
        </div>

        <div className={styles.coverWrap}>
          <img
            className={styles.cover}
            src={coverSrc}
            alt={details.title}
            loading="lazy"
            decoding="async"
            onError={() => setCoverFailed(true)}
          />
        </div>

        <div className={styles.heading}>
          <h2 className={styles.title}>{details.title}</h2>
          {authors && <p className={styles.author}>{authors}</p>}
        </div>

        <Rating value={details.rating} compact={false} />

        {details.description && (
          <p className={styles.description}>{details.description}</p>
        )}

        {metaRows.length > 0 && (
          <dl className={styles.meta}>
            {metaRows.map((row) => (
              <div key={row.key} className={styles.metaRow}>
                <Icon name={row.icon} size={15} className={styles.metaIcon} />
                <dt className={styles.metaKey}>{row.key}</dt>
                <dd className={styles.metaValue} title={row.val}>
                  {row.val}
                </dd>
              </div>
            ))}
          </dl>
        )}

        {identifiers.length > 0 && (
          <section className={styles.identifiers} aria-label={m.metaIdentifiers()}>
            <h3 className={styles.sectionTitle}>{m.metaIdentifiers()}</h3>
            <dl className={styles.identifiersList}>
              {identifiers.map((identifier) => (
                <div key={identifier.id} className={styles.identifierRow}>
                  <dt className={styles.identifierScheme}>
                    {schemeLabel(identifier.scheme, identifier.value)}
                  </dt>
                  <dd className={styles.identifierValue} title={identifier.value}>
                    {identifier.value}
                  </dd>
                </div>
              ))}
            </dl>
          </section>
        )}

        {tags.length > 0 && (
          <section className={styles.tags} aria-label={m.metaTags()}>
            <div className={styles.tagsList}>
              {tags.map((tag) => (
                <span key={tag.id} className={styles.tagChip}>
                  {tag.name}
                </span>
              ))}
            </div>
          </section>
        )}

        {files.length > 0 && (
          <section className={styles.formats} aria-label={m.metaFormats()}>
            <h3 className={styles.sectionTitle}>{m.metaFormats()}</h3>
            <div className={styles.formatsList}>
              {files.map((file) => (
                <div key={file.id} className={styles.formatRow} title={file.fileName}>
                  <span className={[styles.formatChip, formatChipClass(file.format)].filter(Boolean).join(" ")}>
                    {file.format.toUpperCase()}
                  </span>
                  <span className={styles.formatName}>{file.fileName}</span>
                  <span className={styles.formatSize}>{formatBytes(file.size)}</span>
                  <Icon name="Download" size={14} className={styles.formatDownload} />
                </div>
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}
