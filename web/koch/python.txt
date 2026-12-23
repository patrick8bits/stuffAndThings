"""Build the Light Labs Koch curves with Python 3.9+ and no dependencies."""
import argparse
from pathlib import Path
from struct import Struct
from math import sqrt

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "web" / "koch"
LEVEL = 6
POINT = Struct("<hh")
UNIT = 32000
PEAK = complex(.5, -sqrt(3) / 2)


def edge(a, b, divisor, depth):
    """Yield starts only. The next edge supplies the shared endpoint."""
    if depth == 0:
        yield a
        return
    step = (b - a) / divisor
    left, right = a + step, b - step
    # Rotate the middle interval outward 60 degrees in screen coordinates.
    tip = left + (right - left) * PEAK
    for start, end in ((a, left), (left, tip), (tip, right), (right, b)):
        yield from edge(start, end, divisor, depth - 1)


def build():
    OUT.mkdir(parents=True, exist_ok=True)
    # Each fourth vertex is the start of a parent segment. All lower
    # iterations are therefore available by striding through one table.
    with (OUT / "edges.bin").open("wb") as stream:
        for hundredths in range(201, 301):
            for p in edge(0j, 1+0j, hundredths / 100, LEVEL):
                stream.write(POINT.pack(round(p.real * UNIT), round(p.imag * UNIT)))
    (OUT / "python.txt").write_bytes(Path(__file__).read_bytes())
    # Small vector thumbnail for the project card.
    corners = [160+16j, 285+232j, 35+232j]
    points = " ".join(f"{p.real:.2f},{p.imag:.2f}" for i, a in enumerate(corners)
                      for p in edge(a, corners[(i+1) % 3], 3, 4))
    (OUT / "mark.svg").write_text(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 320">'
        f'<polygon points="{points}" fill="#15364c" stroke="#86efda" '
        'stroke-width="1.6" stroke-linejoin="round"/></svg>', encoding="utf8")


CARD = """      <a class="ll-feature" style="margin-top:22px" href="/koch.html">
        <div class="ll-feature-copy">
          <span class="ll-feature-tag"><span class="ll-tag-dot"></span> MATHEMATICS</span>
          <h3>Koch <span>Snowflake</span></h3>
          <p>Turn a triangle into a snowflake. Change the scale, watch each iteration and export your own fractal.</p>
          <div class="ll-chips"><span>Python</span><span>Recursion</span><span>SVG</span></div>
          <span class="ll-cta">Explore the fractal ↗</span>
        </div>
        <div class="ll-feature-art"><img width="310" style="max-width:90%" src="/koch/mark.svg" alt=""></div>
      </a>
"""


def integrate(html):
    """Patch known anchors only. Preserve line endings, other cards and links."""
    marker = 'href="/koch.html"'
    if html.count(marker) == 2:
        return html
    nav = '<a href="/qr.html">QR Generator</a>'
    if marker in html or html.count(nav) != 1 or html.count('href="/inventory.html"') != 1:
        raise ValueError("Unexpected homepage. Add the card and navigation manually per README.")
    nl = "\r\n" if "\r\n" in html else "\n"
    end = html.index("</section>", html.index('href="/inventory.html"'))
    pos = html.rfind("\n", 0, end) + 1
    if html[pos:end].strip():
        raise ValueError("Unexpected closing section. Check the homepage.")
    html = html[:pos] + CARD.replace("\n", nl) + html[pos:]
    return html.replace(nav, nav + nl + '      <a href="/koch.html">Koch Snowflake</a>')


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--install", action="store_true", help="Also insert homepage links")
    args = parser.parse_args()
    if args.install:
        home = ROOT / "web" / "index.html"
        original = home.read_bytes()
        updated = integrate(original.decode("utf8")).encode("utf8")
    build()
    if args.install and updated != original:
        if home.read_bytes() != original:
            raise SystemExit("Homepage changed during build. Please retry.")
        home.write_bytes(updated)
        print("Added navigation link and project card.")
    print("Built 100 Koch curves in web/koch.")
