import type { SVGProps } from "react";
import type { IconDefinition } from "./types";
import { searchIcon } from "./Search";
import { gridIcon } from "./Grid";
import { listIcon } from "./List";
import { panelLeftIcon } from "./PanelLeft";
import { plusIcon } from "./Plus";
import { windowMinimizeIcon } from "./WindowMinimize";
import { windowMaximizeIcon } from "./WindowMaximize";
import { windowCloseIcon } from "./WindowClose";
import { bookOpenIcon } from "./BookOpen";
import { inboxIcon } from "./Inbox";
import { readingIcon } from "./Reading";
import { seriesIcon } from "./Series";
import { userIcon } from "./User";
import { folderIcon } from "./Folder";
import { folderSolidIcon } from "./FolderSolid";
import { arrowRightIcon } from "./ArrowRight";
import { statsIcon } from "./Stats";
import { settingsIcon } from "./Settings";
import { chevronDownIcon } from "./ChevronDown";
import { chevronRightIcon } from "./ChevronRight";
import { filterIcon } from "./Filter";
import { bookmarkIcon } from "./Bookmark";
import { bookmarkSolidIcon } from "./BookmarkSolid";
import { moreIcon } from "./More";
import { tagIcon } from "./Tag";
import { globeIcon } from "./Globe";
import { fileIcon } from "./File";
import { sizeIcon } from "./Size";
import { clockIcon } from "./Clock";
import { playIcon } from "./Play";
import { refreshIcon } from "./Refresh";
import { paletteIcon } from "./Palette";
import { copyIcon } from "./Copy";
import { resetIcon } from "./Reset";
import { closeIcon } from "./Close";
import { editIcon } from "./Edit";
import { trashIcon } from "./Trash";
import { downloadIcon } from "./Download";
import { warningIcon } from "./Warning";

const icons = {
  Search: searchIcon,
  Grid: gridIcon,
  List: listIcon,
  PanelLeft: panelLeftIcon,
  Plus: plusIcon,
  WindowMinimize: windowMinimizeIcon,
  WindowMaximize: windowMaximizeIcon,
  WindowClose: windowCloseIcon,
  BookOpen: bookOpenIcon,
  Inbox: inboxIcon,
  Reading: readingIcon,
  Series: seriesIcon,
  User: userIcon,
  Folder: folderIcon,
  FolderSolid: folderSolidIcon,
  ArrowRight: arrowRightIcon,
  Stats: statsIcon,
  Settings: settingsIcon,
  ChevronDown: chevronDownIcon,
  ChevronRight: chevronRightIcon,
  Filter: filterIcon,
  Bookmark: bookmarkIcon,
  BookmarkSolid: bookmarkSolidIcon,
  More: moreIcon,
  Tag: tagIcon,
  Globe: globeIcon,
  File: fileIcon,
  Size: sizeIcon,
  Clock: clockIcon,
  Play: playIcon,
  Refresh: refreshIcon,
  Palette: paletteIcon,
  Copy: copyIcon,
  Reset: resetIcon,
  Close: closeIcon,
  Edit: editIcon,
  Trash: trashIcon,
  Download: downloadIcon,
  Warning: warningIcon,
} as const satisfies Record<string, IconDefinition>;

export type IconName = keyof typeof icons;

export interface IconProps extends Omit<SVGProps<SVGSVGElement>, "name" | "children"> {
  name: IconName;
  size?: number | string;
  title?: string;
}

export function Icon({ name, size = 18, title, ...rest }: IconProps) {
  const definition = icons[name];
  const filled = definition.filled ?? false;
  const hasLabel = Boolean(title || rest["aria-label"] || rest["aria-labelledby"]);

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox={definition.viewBox ?? "0 0 24 24"}
      fill={filled ? "currentColor" : "none"}
      stroke={filled ? "none" : "currentColor"}
      strokeWidth={definition.strokeWidth ?? 1.8}
      strokeLinecap="round"
      strokeLinejoin="round"
      focusable="false"
      role={hasLabel ? "img" : undefined}
      aria-label={title}
      aria-hidden={hasLabel ? undefined : true}
      {...rest}
    >
      {title ? <title>{title}</title> : null}
      {definition.body}
    </svg>
  );
}
