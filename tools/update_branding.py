"""Replace visible legacy branding on existing Go demo HTML pages.

Run once (or repeatedly; edits are idempotent) from the repository root:
    python tools/update_branding.py

This intentionally does not touch go.mod, Go import paths, Git URLs, or APIs.
"""
from pathlib import Path

root = Path(__file__).resolve().parent.parent
pages = ['sorting.html', 'health.html', 'cache.html']
replacements = [
    ('Stuff &amp; Things', 'Light Labs'),
    ('Stuff & Things', 'Light Labs'),
    ('Stuff and Things', 'Light Labs'),
    ('<a href="/">Home</a>', '<a href="/go.html">Go Portfolio</a>'),
]

for filename in pages:
    path = root / 'web' / filename
    if not path.is_file():
        print(f'SKIPPED {path}: not found')
        continue
    original = path.read_text(encoding='utf-8')
    updated = original
    for old, new in replacements:
        updated = updated.replace(old, new)
    if updated != original:
        path.write_text(updated, encoding='utf-8', newline='\n')
        print(f'UPDATED web/{filename}')
    else:
        print(f'UNCHANGED web/{filename} (already updated or different text)')
