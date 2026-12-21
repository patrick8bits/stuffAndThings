import { readFile, writeFile } from "node:fs/promises";
const file = new URL("../web/index.html", import.meta.url);
const html = await readFile(file, "utf8");
const eol = html.includes("\r\n") ? "\r\n" : "\n";
if (html.includes("/labs/panels.css")) {
  console.log("Homepage spacing is already installed.");
} else {
  if (
    !html.includes("projects-heading") ||
    !html.includes("ll-feature") ||
    !/<\/head>/i.test(html)
  ) {
    throw Error("Unexpected homepage structure. No changes made.");
  }
  const output = html.replace(
    /<\/head>/i,
    '  <link rel="stylesheet" href="/labs/panels.css?v=2">' + eol + "</head>",
  );
  await writeFile(file, output);
  console.log("Added homepage spacing stylesheet to web/index.html");
}
