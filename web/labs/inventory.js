import { archive } from "./archive.js";
const $ = (selector) => document.querySelector(selector);
const fields = ["Host alias", "IP address or DNS name", "Data center", "Role"];
let files = {},
  variables = new Map();
const quote = JSON.stringify;
const identifier = /^[a-zA-Z][a-zA-Z0-9_]{0,49}$/;
const reserved =
  /^(all|ungrouped|true|false|yes|no|null|on|off|con|prn|aux|nul|com[0-9]|lpt[0-9])$/i;
function validName(value) {
  return identifier.test(value) && !reserved.test(value);
}
function validAddress(value) {
  if (value.includes(":")) {
    if (!/^[a-f0-9:.]+$/i.test(value)) return false;
    try {
      new URL("http://[" + value + "]/");
      return true;
    } catch {
      return false;
    }
  }
  if (/^[.0-9]+$/.test(value)) {
    const parts = value.split(".");
    return (
      parts.length === 4 &&
      parts.every((p) => /^(0|[1-9]\d{0,2})$/.test(p) && +p <= 255)
    );
  }
  return (
    value.length <= 253 &&
    value
      .split(".")
      .every((p) => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/i.test(p))
  );
}
function add(values) {
  const card = document.createElement("article");
  card.innerHTML =
    '<div class="row"><b></b><button>Remove</button></div><div class="pair">' +
    fields
      .map(
        (f) =>
          "<label>" + f + '<input maxlength="253" autocomplete="off"></label>',
      )
      .join("") +
    '</div><label>Host variables • JSON<textarea maxlength="10000" rows="2"></textarea></label>';
  card
    .querySelectorAll("input,textarea")
    .forEach((el, i) => (el.value = values[i]));
  card.querySelector("button").onclick = () => {
    card.remove();
    refresh();
  };
  $("#hosts").append(card);
}
function vars(raw, label) {
  let obj;
  try {
    obj = JSON.parse(raw || "{}");
  } catch {
    throw Error("Invalid JSON for " + label + ".");
  }
  if (!obj || Array.isArray(obj) || typeof obj !== "object")
    throw Error("Use a JSON object for " + label + ".");
  return Object.entries(obj)
    .map(([key, value]) => {
      if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(key) || key === "ansible_host")
        throw Error(
          "Invalid or reserved variable in " +
            label +
            ". Use the address field for ansible_host.",
        );
      return quote(key) + ": " + quote(value) + "\n";
    })
    .join("");
}
function generate() {
  const env = $("#env").value.trim();
  if (!validName(env)) throw Error("Choose a valid environment name.");
  const root = "inventory/" + env + "/";
  const groups = new Map(),
    aliases = new Set(),
    result = {};
  for (const [i, card] of Array.from(
    document.querySelectorAll("article"),
  ).entries()) {
    const [alias, address, dc, role, raw] = Array.from(
      card.querySelectorAll("input,textarea"),
      (el) => el.value.trim(),
    );
    const label = "Host " + (i + 1);
    if (alias.length > 200 || !validAddress(alias) || !/^[a-z]/i.test(alias) || reserved.test(alias))
      throw Error(label + " needs a DNS-style alias starting with a letter.");
    if (aliases.has(alias.toLowerCase()))
      throw Error("Duplicate alias • " + alias);
    aliases.add(alias.toLowerCase());
    if (!validAddress(address))
      throw Error(label + " needs an IPv4, IPv6 or DNS address.");
    if (!validName(dc) || !validName(role))
      throw Error(label + " needs valid data center and role names.");
    for (const group of ["dc_" + dc, "role_" + role]) {
      if (!groups.has(group)) groups.set(group, []);
      groups.get(group).push(alias);
    }
    result[root + "host_vars/" + alias + ".yml"] =
      "ansible_host: " + quote(address) + "\n" + vars(raw, alias);
  }
  if (!aliases.size) throw Error("Add a host to generate an inventory.");
  const names = ["all", ...groups.keys()];
  if (new Set(names.map((n) => n.toLowerCase())).size !== names.length)
    throw Error("Group names must differ by more than capitalization.");
  if (names.some((n) => aliases.has(n.toLowerCase())))
    throw Error("A host alias matches a group name.");
  if (names.join(" ") !== $("#groups").dataset.names) {
    $("#groups").replaceChildren();
    $("#groups").dataset.names = names.join(" ");
    for (const name of names) {
      const label = document.createElement("label"),
        input = document.createElement("textarea");
      label.textContent = name;
      input.rows = 2;
      input.maxLength = 10000;
      input.value = variables.get(name) || "{}";
      input.oninput = () => variables.set(name, input.value);
      label.append(input);
      $("#groups").append(label);
    }
  }
  let yaml = "all:\n  children:\n";
  for (const [group, hosts] of groups) {
    yaml +=
      "    " +
      group +
      ":\n      hosts:\n" +
      hosts.map((h) => "        " + quote(h) + ": {}\n").join("");
  }
  for (const name of names)
    result[root + "group_vars/" + name + ".yml"] =
      vars(variables.get(name), name) || "{}\n";
  $("#summary").textContent =
    aliases.size +
    " hosts · " +
    groups.size +
    " groups · " +
    (Object.keys(result).length + 1) +
    " files";
  $("#check").textContent =
    "ansible-inventory -i " + root + "hosts.yml --graph";
  return { [root + "hosts.yml"]: yaml, ...result };
}
function preview() {
  $("#yaml").textContent = files[$("#files").value] || "";
  $("#notice").textContent = "";
}
function refresh() {
  const previous = $("#files").value;
  document
    .querySelectorAll("article b")
    .forEach((b, i) => (b.textContent = "Host " + (i + 1)));
  $("#summary").className = "";
  try {
    files = generate();
  } catch (error) {
    files = {};
    $("#summary").className = "error";
    $("#summary").textContent = error.message;
    $("#check").textContent = "";
  }
  $("#files").replaceChildren(
    ...Object.keys(files).map((path) => new Option(path, path)),
  );
  if (Object.hasOwn(files, previous)) $("#files").value = previous;
  for (const id of ["copy", "download", "files"])
    $("#" + id).disabled = !Object.keys(files).length;
  preview();
}
function initialize(sample) {
  $("#hosts").replaceChildren();
  $("#groups").replaceChildren();
  $("#groups").dataset.names = "";
  $("#env").value = "production";
  variables.clear();
  if (sample) {
    variables.set("all", '{"ansible_user":"deploy"}');
    variables.set("role_edge", '{"http_port":8080}');
    add(["edge-01", "192.0.2.10", "denver", "edge", '{"weight":2}']);
    add(["edge-02", "2001:db8::11", "chicago", "edge", "{}"]);
    add(["origin-01", "192.0.2.20", "denver", "origin", "{}"]);
  } else add(["", "", "", "", "{}"]);
  refresh();
}
$("section").addEventListener("input", refresh);
$("#files").onchange = preview;
$("#add").onclick = () => {
  add(["", "", "", "", "{}"]);
  refresh();
  $("#hosts article:last-child input").focus();
};
for (const id of ["sample", "blank"])
  $("#" + id).onclick = () => {
    if (confirm("Replace all current entries?")) initialize(id === "sample");
  };
$("#copy").onclick = async () => {
  try {
    await navigator.clipboard.writeText($("#yaml").textContent);
    $("#notice").textContent = "Copied";
  } catch {
    $("#notice").textContent = "Select the preview text and copy manually.";
  }
};
$("#download").onclick = () => {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(archive(files));
  link.download = $("#env").value.trim() + "-inventory.zip";
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 30000);
};
initialize(true);
