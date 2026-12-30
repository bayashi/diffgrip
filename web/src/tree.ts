import type { Changes, TreeFile } from "./api";

type Kind = keyof Changes;
/** In the order they are shown. */
const KINDS: Kind[] = ["modified", "added", "deleted", "renamed"];
export const MARKS: Record<Kind, string> = { modified: "M", added: "+", deleted: "D", renamed: "R" };
export const counts = (changes: Changes) => KINDS.map((kind) => ({ kind, mark: MARKS[kind], n: changes[kind], text: `${changes[kind]} ${changes[kind] === 1 ? "file" : "files"} ${kind}` })).filter((c) => c.n);

export interface Dir {
  /** Joined names when a folder holds only one folder, as in "src/app". */
  name: string;
  path: string;
  /** What is in it is read when it opens. */
  ignored?: boolean;
  /** The number of changed files anywhere below this folder, by kind. */
  changes: Changes;
  dirs: Dir[];
  files: (TreeFile & { name: string })[];
}

/** The files that have every word of the filter in their paths. */
export function matching(files: TreeFile[], filter: string): TreeFile[] {
  const words = filter.toLowerCase().split(/\s+/).filter(Boolean);
  return files.filter((f) => {
    const path = f.path.toLowerCase();
    return words.every((w) => path.includes(w));
  });
}

const empty = (name: string, path: string): Dir => ({ name, path, changes: { modified: 0, added: 0, deleted: 0, renamed: 0 }, dirs: [], files: [] });

export function buildTree(files: TreeFile[]): Dir {
  const root = empty("", "");
  const known = new Map<string, Dir>([["", root]]);
  const dirAt = (path: string): Dir => {
    const found = known.get(path);
    if (found) return found;
    const cut = path.lastIndexOf("/");
    const dir = empty(path.slice(cut + 1), path);
    known.set(path, dir);
    dirAt(path.slice(0, Math.max(cut, 0))).dirs.push(dir);
    return dir;
  };
  for (const f of files) {
    if (f.ignored && f.path.endsWith("/")) {
      dirAt(f.path.slice(0, -1)).ignored = true;
      continue;
    }
    const cut = f.path.lastIndexOf("/");
    dirAt(f.path.slice(0, Math.max(cut, 0))).files.push({ ...f, name: f.path.slice(cut + 1) });
  }
  return finish(root, true);
}

function finish(dir: Dir, isRoot = false): Dir {
  dir.dirs = dir.dirs.map((d) => finish(d)).sort((a, b) => a.name.localeCompare(b.name));
  dir.files.sort((a, b) => a.name.localeCompare(b.name));
  for (const f of dir.files) if (f.status) dir.changes[f.status]++;
  for (const d of dir.dirs) for (const k of KINDS) dir.changes[k] += d.changes[k];
  const only = dir.dirs[0];
  if (!isRoot && dir.dirs.length === 1 && !dir.files.length && only) return { ...only, name: `${dir.name}/${only.name}` };
  return dir;
}
