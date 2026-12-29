import fs from "node:fs";
import path from "node:path";
import { grammars, injections } from "tm-grammars";
import { themes } from "tm-themes";

const modules = path.join(import.meta.dirname, "..", "node_modules");
const LINE = "=".repeat(80);

// These two have their license only in the README of the original repository.
const TEXTMATE = `Permission to copy, use, modify, sell and distribute this
software is granted. This software is provided "as is" without
express or implied warranty, and with no claim as to its
suitability for any purpose.`;
const inReadme = { toml: TEXTMATE, yaml: TEXTMATE };

// Its author gave no license, so it must not be distributed. C++ can have GLSL
// inside, and Shiki does not load C++ without a grammar of this name.
const GLSL = /[\\/]@shikijs[\\/]langs[\\/]dist[\\/]glsl\.mjs$/;
const noGlsl = `import c from "@shikijs/langs/c";
export default [...c, { name: "glsl", scopeName: "source.glsl", patterns: [], repository: {} }];`;

/** The parts of a NOTICE file by grammar or theme. */
function notices(pkg) {
  const text = fs.readFileSync(path.join(modules, pkg, "NOTICE"), "utf8");
  const found = new Map();
  for (const part of text.split(/\n={50,}\n(?=Files:)/).slice(1))
    for (const file of /^Files:(.*)/.exec(part)[1].split(",")) found.set(file.trim().replace(/\.json$/, ""), part.trim());
  return found;
}

function packageText(name) {
  const dir = path.join(modules, name);
  const { version, license } = JSON.parse(fs.readFileSync(path.join(dir, "package.json"), "utf8"));
  const files = fs.readdirSync(dir).filter((f) => /^(licen[sc]e|copying|notice)/i.test(f));
  if (!files.length) throw new Error(`${name} has no license file`);
  return [`${name} ${version} (${license})`, ...files.map((f) => fs.readFileSync(path.join(dir, f), "utf8").trim())].join("\n\n");
}

function dataTexts(kind, names, pkg, list) {
  const known = notices(pkg);
  const byText = new Map(); // many share one notice
  for (const name of names) {
    const { source } = list.find((x) => x.name === name) ?? {};
    const text = known.get(name)?.replace(/^Files:.*\n/, "") ?? inReadme[name];
    if (!text || !source) throw new Error(`The ${kind} "${name}" has no license in ${pkg}. Do not distribute it.`);
    byText.set(text, [...(byText.get(text) ?? []), `${name}: ${source}`]);
  }
  return [...byText].map(([text, sources]) => `Shiki ${kind}s, with their source code:\n${sources.map((s) => `  ${s}`).join("\n")}\n\n${text}`);
}

/** Writes licenses.txt for all that the built page contains. */
export default function licenses() {
  return {
    name: "licenses",
    load: (id) => (GLSL.test(id) ? noGlsl : undefined),
    generateBundle(_options, bundle) {
      const packages = new Set();
      const data = { langs: new Set(), themes: new Set() };
      for (const chunk of Object.values(bundle))
        for (const id of Object.keys(chunk.modules ?? {})) {
          const pkg = /.*[\\/]node_modules[\\/]((?:@[^\\/]+[\\/])?[^\\/]+)/.exec(id)?.[1];
          if (pkg) packages.add(pkg.replace("\\", "/"));
          const [, kind, name] = /@shikijs[\\/](langs|themes)[\\/]dist[\\/](.+)\.mjs$/.exec(id) ?? [];
          if (kind && !GLSL.test(id)) data[kind].add(name);
        }
      const texts = [
        ...[...packages].sort().map(packageText),
        ...dataTexts("grammar", [...data.langs].sort(), "tm-grammars", [...grammars, ...injections]),
        ...dataTexts("theme", [...data.themes].sort(), "tm-themes", themes),
      ];
      this.emitFile({ type: "asset", fileName: "licenses.txt", source: `${texts.join(`\n\n${LINE}\n`)}\n` });
    },
  };
}
