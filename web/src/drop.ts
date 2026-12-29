/** A folder dropped from the file manager. Browsers do not reveal its path. */
export interface Dropped {
  name: string;
  /** Matches folders.Fingerprint on the server. Undefined when it is not a repository. */
  fingerprint?: string;
}

export const hasFiles = (e: DragEvent) => !!e.dataTransfer?.types.includes("Files");

/** Call this directly in the drop handler: the items are gone after it returns. */
export function readDrop(e: DragEvent): Promise<Dropped[]> {
  const entries = [...(e.dataTransfer?.items ?? [])]
    .map((i) => i.webkitGetAsEntry())
    .filter((x): x is FileSystemDirectoryEntry => !!x?.isDirectory);
  return Promise.all(entries.map(async (d) => ({ name: d.name, fingerprint: await fingerprint(d) })));
}

const entry = (dir: FileSystemDirectoryEntry, path: string, kind: "getFile" | "getDirectory") =>
  new Promise<FileSystemEntry | undefined>((done) => dir[kind](path, {}, done, () => done(undefined)));

async function bytes(dir: FileSystemDirectoryEntry, path: string): Promise<Uint8Array<ArrayBuffer> | undefined> {
  const e = (await entry(dir, path, "getFile")) as FileSystemFileEntry | undefined;
  if (!e) return undefined;
  const file = await new Promise<File>((ok, no) => e.file(ok, no));
  return new Uint8Array(await file.arrayBuffer());
}

async function fingerprint(dir: FileSystemDirectoryEntry): Promise<string | undefined> {
  try {
    const none = new Uint8Array();
    let config = await bytes(dir, ".git"); // a file in linked worktrees
    let log = none;
    if (!config) {
      if (!(await entry(dir, ".git", "getDirectory"))) return undefined;
      config = (await bytes(dir, ".git/config")) ?? none;
      log = (await bytes(dir, ".git/logs/HEAD")) ?? none;
    }
    const all = new Uint8Array([...config, 0, ...log]);
    const hash = new Uint8Array(await crypto.subtle.digest("SHA-256", all));
    return [...hash].map((b) => b.toString(16).padStart(2, "0")).join("");
  } catch {
    return undefined;
  }
}
