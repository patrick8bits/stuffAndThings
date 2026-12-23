# Light Labs | Koch Snowflake

Extract at the root of stuffAndThings. Python 3.9+ uses the standard library. No pip, new container, or NGINX changes are needed.

## Install and preview in Ubuntu WSL

Run from the repository root. Check for existing local work before installing.

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
git status --short --branch
python3 koch/build.py --install
python3 -B -m unittest discover -s koch -v
git diff -- web/index.html
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Open http://127.0.0.1:8080/ and click Koch Snowflake. Stop the preview with Ctrl+C. Use an HTTP server so the browser can fetch the vertex table. Other backend demos require their usual services.

## PowerShell alternative

```powershell
Set-Location C:\Users\patri\Projects\stuffAndThings
py -3 koch/build.py --install
py -3 -B -m unittest discover -s koch -v
git diff -- web/index.html
py -3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

## Contents and integration

- koch/build.py computes the geometry and optionally updates the homepage.
- koch/test_koch.py and koch/README.md contain tests and instructions.
- web/koch.html, web/koch/style.css and web/koch/app.js provide the page, controls, animation, source viewer and downloads.
- web/koch/edges.bin, web/koch/mark.svg and web/koch/python.txt are generated assets. Commit them with the page. Run python3 koch/build.py to refresh them after editing the generator.
- Only --install edits an existing project file, web/index.html. It inserts a link after QR Generator and a card after the inventory card on the public main layout. Rerunning on that layout skips existing links. If the layout differs and the script stops, insert the CARD contents from build.py inside the projects section and add a navigation link to /koch.html manually. The page works directly without homepage changes.

The divisor d leaves outer lengths of 1/d and replaces the remaining interval with two sides of an equilateral triangle. Only d = 3 gives the classic equal-length generator. For iteration n there are 3 × 4^n segments and perimeter is (2 − 2/d)^n times the starting perimeter. The displayed values describe the ideal geometry. The 1,638,400-byte table rounds coordinates to 1/32000 of a side, so very short segments can coincide near 2.01. The renderer reads one side at a time and rotates it for all three sides. Keep the table format and JavaScript constants in sync.

## Git and deployment in Ubuntu WSL

Review the staged files before committing. Avoid including unrelated staged work.

```bash
git add -- koch/build.py koch/test_koch.py koch/README.md web/koch.html web/koch web/index.html
git diff --cached --stat
git status --short
git commit -m "Add interactive Python-generated Koch snowflake and image exports"
git push
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
curl -fsS https://lightlabs.online/ | grep -F 'href="/koch.html"'
curl -fsS https://lightlabs.online/koch.html | grep -F 'Koch Snowflake'
curl -fsS https://lightlabs.online/koch/edges.bin | wc -c
```

Expect two homepage links and 1638400 bytes. Hard-refresh with Ctrl+Shift+R if Chrome shows an older homepage. Check 3.00 at iteration 1 for a six-pointed star, then try 2.50 at iteration 4. Verify animation and both download buttons.
