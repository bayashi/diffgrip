import type { FileSizes } from "./api";

/** Bytes. The server has the same limit. */
export const MAX_IMAGE = 20 * 1024 * 1024;

export const hasImage = (path: string) => /\.(png|jpe?g|gif|webp|avif|bmp|ico|svg)$/i.test(path);

export const isSvg = (path: string) => /\.svg$/i.test(path);

const exact = (n: number) => `${n.toLocaleString("en-US")} ${n === 1 ? "byte" : "bytes"}`;

function sizeText(n: number): string {
  if (n < 1024) return exact(n);
  const kb = n / 1024;
  return kb < 1023.95 ? `${kb.toFixed(1)} KB` : `${(kb / 1024).toFixed(1)} MB`;
}

export function sizesText({ old: before, new: after }: FileSizes): string {
  if (before === undefined && after === undefined) return ""; // it changed again meanwhile
  if (before === undefined || after === undefined) return sizeText((before ?? after)!);
  if (before === after) return `${sizeText(after)} before and after`;
  const texts = [sizeText(before), sizeText(after)];
  // A small change can disappear in the rounding.
  return (texts[0] === texts[1] ? [exact(before), exact(after)] : texts).join(" → ");
}
