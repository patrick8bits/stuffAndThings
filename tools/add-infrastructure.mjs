// Insert cards into the existing featured projects section, preserving local edits.
import { readFile, writeFile } from "node:fs/promises";
const path = new URL("../web/index.html", import.meta.url);
const raw = await readFile(path, "utf8");
const newline = raw.includes("\r\n") ? "\r\n" : "\n";
const cards = [
  [
    "balancer",
    "Load Balancer",
    "Simulator",
    "Route requests across a server pool. Compare five algorithms and watch traffic shift when a server goes offline.",
    "Traffic routing",
    "Failover",
    "Run the simulator",
    ["clients → balancer", "web-01   50%", "web-02   50%"],
  ],
  [
    "inventory",
    "Ansible Inventory",
    "Generator",
    "Organize hosts by role and data center. Preview YAML and download a ready-to-review inventory tree.",
    "Ansible",
    "YAML",
    "Build an inventory",
    ["inventory/production/", "  hosts.yml", "  group_vars/", "  host_vars/"],
  ],
];
const links = [...raw.matchAll(/<a\b[^>]*>[\s\S]*?<\/a>/gi)].filter((m) =>
  /class=["'][^"']*\bll-feature\b/.test(m[0]),
);
if (!links.length)
  throw Error(
    "Cannot locate Light Labs featured cards. Homepage left unchanged. See START_HERE_INFRA.md.",
  );
let additions = "";
for (const [slug, title, accent, desc, a, b, cta, lines] of cards) {
  if (links.some((m) => m[0].includes(slug + ".html"))) continue;
  additions += `
      <a class="ll-feature" style="margin-top:22px" href="/${slug}.html">
        <div class="ll-feature-copy">
          <span class="ll-feature-tag"><span class="ll-tag-dot" aria-hidden="true"></span> INFRASTRUCTURE</span>
          <h3>${title} <span>${accent}</span></h3>
          <p>${desc}</p>
          <div class="ll-chips"><span>JavaScript</span><span>${a}</span><span>${b}</span></div>
          <span class="ll-cta">${cta} ↗</span>
        </div>
        <div class="ll-feature-art" aria-hidden="true">
          <div class="ll-code-card">
            <div class="ll-code-dots"><i></i><i></i><i></i></div>
            ${lines.map((line) => '<div class="ll-code-line">' + line + "</div>").join("\n            ")}
          </div>
          <div class="ll-art-orb"></div>
        </div>
      </a>`;
}
const last = links.at(-1);
const end = last.index + last[0].length;
if (!additions) console.log("Both cards are already present.");
else if (process.argv.includes("--dry-run"))
  console.log("Would add missing cards to web/index.html");
else {
  await writeFile(
    path,
    raw.slice(0, end) + additions.replaceAll("\n", newline) + raw.slice(end),
  );
  console.log("Updated web/index.html");
}
