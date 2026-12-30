import type { BranchState, Diff, DiffFile, Repo, RepoStatus, Scope, TreeFile } from "./api";
import type { SavedLazy } from "./lazy";
import type { LineRange } from "./lines";

// What a session looked like when the person went to another one. It has the
// old content too, so that the page has its height, and the scroll position
// fits, before anything is read again. It is gone when the page is reloaded.

export interface FilePlace { open: boolean; all: boolean; extra: Set<number>; whole?: DiffFile }
export interface ListPlace {
  expanded: Set<string>;
  filters: Record<string, string>;
  trees: Record<string, TreeFile[] | string>;
  ticks: Record<string, number>;
  statuses: Record<string, RepoStatus>;
}
export interface ViewerPlace { row: number; /** Pixels of the row above the screen. */ inside: number; /** Pixels above the screen in the rendered file, when that was open. */ rendered?: number }
export interface SessionPlace {
  repos: Repo[];
  repoId: string;
  scope: Scope;
  diff?: Diff;
  branchState?: BranchState;
  commitsOpen: boolean;
  viewing: string;
  chosen?: LineRange;
  lazy: SavedLazy;
  files: Map<string, FilePlace>;
  list?: ListPlace;
  viewer?: ViewerPlace;
  /** Of the page, the list and the diff. A narrow window scrolls the page. */
  scroll: number[];
}
