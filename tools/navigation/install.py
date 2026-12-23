"""Render the shared static navigation. Run from any directory with Python 3.9+."""
import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
GROUPS = {
    "Go portfolio": {"go": "Go portfolio overview", "sorting": "Sorting visualizer",
                     "health": "CDN health monitor", "cache": "CDN cache simulator"},
    "Infrastructure": {"balancer": "Load balancer", "inventory": "Ansible inventory"},
    "Generators": {"qr": "QR code", "koch": "Koch snowflake"},
}
PAGES = {"index", "chess"}.union(*GROUPS.values())
ASSETS = ("bar.css", "bar.js")


def link(page, text, current):
    url = "/" if page == "index" else f"/{page}.html"
    active = ' aria-current="page"' if page == current else ""
    return f'<a href="{url}"{active}>{text}</a>'


def banner(page):
    items = [link("index", "Home", page)]
    for label, children in GROUPS.items():
        active = ' class="selected"' if page in children else ""
        links = "\n          ".join(link(k, v, page) for k, v in children.items())
        items.append(f"""<details{active}>
        <summary>{label}</summary>
        <div>
          {links}
        </div>
      </details>""")
    items.append(link("chess", "Python chess", page))
    items.append('<a href="https://github.com/patrick8bits/stuffAndThings" target="_blank" rel="noopener noreferrer" aria-label="GitHub (opens in new tab)">GitHub <span class="out" aria-hidden="true"></span></a>')
    menu = "\n      ".join(items)
    return f"""<header id="ll-bar">
  <a class="skip" href="#ll-content">Skip to content</a>
  <div class="inner">
    <a class="wordmark" href="/" aria-label="Light Labs home"><b aria-hidden="true">L.</b><span>LIGHT<i>LABS</i></span></a>
    <button type="button" aria-controls="ll-links" aria-expanded="false" hidden>Menu</button>
    <nav id="ll-links" aria-label="Main navigation">
      {menu}
    </nav>
  </div>
</header>"""


def patch(raw, page):
    nl = "\r\n" if "\r\n" in raw else "\n"
    text = raw.replace("\r\n", "\n")
    headers = re.findall(r'<header\b.*?</header>', text, re.S)
    if len(headers) != 1 or text.count("<main") != 1 or text.count("</main>") != 1:
        raise ValueError("Expected one header and main")
    old = headers[0]
    if 'id="ll-bar"' not in old:
        if "light" not in old.lower() or re.search(r'<(?:form|input|select)\b',old):
            raise ValueError("Unexpected banner")
        known = {f"/{p}.html" for p in PAGES} | {"/","https://github.com/patrick8bits/stuffAndThings"}
        if set(re.findall(r'href=["\x27]([^"\x27]+)', old)) - known:
            raise ValueError("Custom navigation link found. Include it in banner() first")
        # Keep the Koch viewer wired to its existing event handler.
        if page == "koch":
            button = re.search(r'<button id="source".*?</button>',old,re.S)
            if not button:
                raise ValueError("Missing Koch source button")
            text = text.replace("<small>MATHEMATICS", '<div id="ll-koch-tools"><small>MATHEMATICS',1)
            if 'id="ll-koch-tools"' not in text:
                raise ValueError("Unexpected Koch title")
            text = text.replace("</small>", "</small>"+button[0]+"</div>",1)
        elif "<button" in old:
            raise ValueError("Custom header control found")
    text = text.replace(old, banner(page),1)
    main = re.search(r'<main\b[^>]*>',text)[0]
    if 'id="ll-content"' not in main:
        if 'id=' in main or 'tabindex=' in main:
            raise ValueError("Existing main anchor needs review")
        text = text.replace(main, main[:-1]+' id="ll-content" tabindex="-1">',1)
    if '/site-nav/bar.css' not in text:
        if text.count('</head>') != 1:
            raise ValueError("Expected head")
        anchor = '  <script type="module" crossorigin' if page == 'qr' and '  <script type="module" crossorigin' in text else '</head>'
        text = text.replace(anchor, '''  <link rel="stylesheet" href="/site-nav/bar.css">
  <script defer src="/site-nav/bar.js"></script>
''' + anchor, 1)
    # Only touch the page footer after main. Koch uses footer inside its figure.
    before, tail = text.split('</main>')
    tail = re.sub(r'^\s*<footer(?: class="ll-footer"| id="ll-foot")?>.*?</footer>', '', tail, count=1, flags=re.S)
    if '<footer' in tail:
        raise ValueError("Custom footer needs review")
    back = '<a href="/go.html">Go portfolio</a>' if page in ('cache','sorting','health') else '<a href="/">All projects</a>'
    if page == 'index':
        back = '<a href="#ll-bar">Back to top</a>'
    foot = f'\n  <footer id="ll-foot"><span>© 2026 Light Labs</span>{back}</footer>'
    text = before + '</main>' + foot + tail
    if page == 'index':
        text = text.replace('class="ll-feature" style="margin-top:22px"', 'class="ll-feature"')
    if page in ('sorting','cache','health'):
        text = re.sub(r'/css/style\.css\?v=\d+', '/css/style.css?v=9', text)
    return text.replace("\n",nl)


def plan(root):
    result = {}
    files = [root / "web" / (name+".html") for name in sorted(PAGES)]
    files.append(root / "qr-widget/qr.html")
    for path in files:
        original = path.read_bytes()
        try:
            new = patch(original.decode("utf8"), path.stem).encode("utf8")
        except ValueError as exc:
            raise ValueError(f"{path}: {exc}") from exc
        if original != new:
            result[path] = new
    # Vite serves public/ in development and copies it to dist/ on rebuild.
    for name in ASSETS:
        data = (root / "web/site-nav" / name).read_bytes()
        out = root / "qr-widget/public/site-nav" / name
        if not out.exists() or out.read_bytes() != data:
            result[out] = data
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true")
    mode.add_argument("--dry-run", action="store_true")
    args = parser.parse_args()
    try:
        edits = plan(ROOT)
    except (ValueError, OSError) as error:
        raise SystemExit(f"Preflight stopped. No files written. {error}")
    for path, data in edits.items():
        print(path.relative_to(ROOT))
        if not (args.check or args.dry_run):
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
    if args.check and edits:
        raise SystemExit("Navigation needs an update.")
    print("Navigation is current." if not edits else f"{len(edits)} files " +
          ("would change." if args.dry_run else "updated."))
