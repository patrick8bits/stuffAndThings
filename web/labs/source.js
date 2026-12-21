// Read deployed files, never the live DOM or inventory form values.
const button = document.querySelector("#view-source");
const widget = button.dataset.widget;
const dialog = document.querySelector("#source-dialog");
const picker = dialog.querySelector("select");
const code = dialog.querySelector("code");
const info = dialog.querySelector("#source-info");
const copy = dialog.querySelector("#copy-source");
const save = dialog.querySelector("a");
const paths = [
  `/labs/${widget}.js`,
  ...(widget === "inventory" ? ["/labs/archive.js"] : []),
  `/${widget}.html`,
  "/labs/style.css",
  "/labs/source.css",
  "/labs/source.js",
];
for (const path of paths) picker.add(new Option(path.split("/").pop(), path));

let request;
async function showFile() {
  request?.abort();
  const current = new AbortController();
  request = current;
  const path = picker.value;
  copy.disabled = true;
  save.hidden = true;
  info.textContent = "Loading…";
  code.textContent = "";
  try {
    const response = await fetch(path, {
      cache: "no-store",
      signal: current.signal,
    });
    if (!response.ok) throw Error("HTTP " + response.status);
    const source = await response.text();
    if (current.signal.aborted) return;
    const language = { js: "javascript", html: "markup", css: "css" }[
      path.split(".").pop()
    ];
    code.textContent = source;
    if (window.Prism?.languages[language]) {
      code.innerHTML = Prism.highlight(
        source,
        Prism.languages[language],
        language,
      );
    }
    code.parentElement.scrollTo(0, 0);
    save.href = path;
    save.hidden = false;
    copy.disabled = false;
    info.textContent =
      path + "  ·  " + source.trimEnd().split("\n").length + " lines";
  } catch (error) {
    if (!current.signal.aborted)
      info.textContent = "Could not load " + path + " (" + error.message + ").";
  }
}
button.onclick = () => {
  dialog.showModal();
  showFile();
};
dialog.querySelector("#close-source").onclick = () => dialog.close();
dialog.onclose = () => request?.abort();
picker.onchange = showFile;
copy.onclick = async () => {
  try {
    await navigator.clipboard.writeText(code.textContent);
    info.textContent = "Copied " + picker.value;
  } catch {
    const range = document.createRange();
    range.selectNodeContents(code);
    window.getSelection().removeAllRanges();
    window.getSelection().addRange(range);
    info.textContent = "Source selected. Use your device’s Copy command.";
  }
};
