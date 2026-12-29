import { reactive } from "vue";
import type { NewComment, Scope, Side } from "./api";

// Text that is not saved yet. It lives here and in the browser's storage, not
// in the forms, because a form goes away when its code leaves the diff.
const PREFIX = "diffgrip.draft:";
/** New comments: at most one for each repository, scope and file. */
export const drafts = reactive<Record<string, NewComment>>({});
/** Changed text of saved comments and replies by ID, and new replies by replyKey. */
export const edits = reactive<Record<string, string>>({});

const scopeKey = (repo: string, scope: Scope) => `${repo}/${scope}/`;
export const draftKey = (repo: string, scope: Scope, path: string) => scopeKey(repo, scope) + path;

function store(key: string, value?: unknown) {
  try {
    if (value === undefined) localStorage.removeItem(PREFIX + key);
    else localStorage.setItem(PREFIX + key, JSON.stringify(value));
  } catch {
    // the text still stays in this page
  }
}
export function setDraft(key: string, d?: NewComment) {
  if (d) drafts[key] = d;
  else delete drafts[key];
  store(`new:${key}`, d?.body.trim() ? d : undefined);
}
export const replyKey = (comment: string) => `${comment}/reply`;
export function setEdit(id: string, body?: string) {
  if (body === undefined) delete edits[id];
  else edits[id] = body;
  store(`edit:${id}`, body);
}

try {
  for (const name of Object.keys(localStorage)) {
    if (!name.startsWith(PREFIX)) continue;
    const key = name.slice(PREFIX.length);
    const value = JSON.parse(localStorage.getItem(name)!);
    if (key.startsWith("new:")) drafts[key.slice(4)] = value;
    else edits[key.slice(5)] = value;
  }
} catch (e) {
  console.warn("Could not read unsaved comments", e);
}

export const draftsIn = (repo: string, scope: Scope) =>
  Object.entries(drafts).flatMap(([key, d]) => (key.startsWith(scopeKey(repo, scope)) && d.body.trim() ? [{ key, draft: d }] : []));
export const draftScopes = (repo: string) =>
  [...new Set(Object.entries(drafts).flatMap(([key, d]) => (key.startsWith(`${repo}/`) && d.body.trim() ? [key.split("/")[1] as Scope] : [])))];

export function dropDrafts(repos: string[]) {
  for (const key of Object.keys(drafts)) if (repos.some((r) => key.startsWith(`${r}/`))) setDraft(key);
}

export const lineLabel = (side: Side, start: number, count: number) => `${side === "old" ? "Deleted " : ""}L${start}${count > 1 ? `-L${start + count - 1}` : ""}`;

/** The form that has the cursor, so that it can take it back when it moves. */
export const cursor = { key: "", at: 0 };
