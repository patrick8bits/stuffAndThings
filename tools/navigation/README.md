# Light Labs navigation update

Tested against the December 23, 2026 main commit f602069. Extract into the repository root. The ZIP adds tools/navigation/ and web/site-nav/. No existing HTML is shipped. The installer changes only the relevant sections of your local pages. Commit the Koch update first so the changes are easy to review separately.

## Page review and included fixes

| Pages | Finding | Update |
| --- | --- | --- |
| Home | The phone header wrapped multiple labels and omitted infrastructure links. Some cards had inline spacing as well as the shared rule. | Use the common menu and let panels.css handle card spacing. |
| Go portfolio | QR followed GitHub and the other projects were missing. | Group the overview and three demos in one disclosure. |
| Sorting, health and cache | Banners only linked to the Go overview. The same stylesheet had three cache versions. | Add all destinations, retain a footer link to Go and use one stylesheet URL. |
| Python chess | The label differed from Home and the mobile header hid GitHub. | Keep chess at the top level and GitHub last at every width. |
| QR code | The mobile banner wrapped. Generated HTML can lose manual edits on rebuild. | Update both qr-widget/qr.html and web/qr.html, with Vite public assets for development. |
| Load balancer and Ansible inventory | Navigation covered infrastructure only. | Give both pages the complete menu and a return link. |
| Koch snowflake | The header only offered projects and source. | Move View source next to the widget title, retaining its handler and the statistics footer. |

The shared banner provides a keyboard skip link, visible focus, current page and group highlights, native expandable groups, and a mobile Menu button. Escape closes the group first and then the mobile menu. Static links remain accessible without JavaScript. The footer now uses one layout across all pages. Widget algorithms, API routes, Docker, NGINX and Ansible stay unchanged.

## Install and preview in Ubuntu WSL

From the project root after extraction, expect the two new directories in git status. Review other changes before proceeding.

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
git status --short --branch
python3 tools/navigation/install.py --dry-run
python3 tools/navigation/install.py
python3 tools/navigation/install.py --check
python3 -B -m unittest discover -s tools/navigation -v
git diff --stat
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Open http://127.0.0.1:8080/ and test Menu, the three groups, Escape, and Koch View source. Stop with Ctrl+C. Static preview does not run the Go or chess APIs. No npm build is needed to install. The installer checks all inputs before editing. If a page is missing or unrecognized, inspect the reported path and compare it with the committed version.

## Commit and deploy in Ubuntu WSL

```bash
git add -- tools/navigation/install.py tools/navigation/test_navigation.py tools/navigation/README.md web/site-nav qr-widget/public/site-nav qr-widget/qr.html web/{index,go,cache,sorting,health,chess,qr,balancer,inventory,koch}.html
git diff --cached --stat
git diff --cached --check
git commit -m "Unify responsive navigation and footers across Light Labs"
git push
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
```

Check the GitHub Actions QR build. Verify all ten published headers in Ubuntu WSL.

```bash
for page in / /{go,cache,sorting,health,chess,qr,balancer,inventory,koch}.html; do
  curl -fsS "https://lightlabs.online$page" | grep -q 'id="ll-links"' && echo "OK $page" || echo "Check $page"
done
curl -fsSI https://lightlabs.online/site-nav/bar.css
curl -fsSI https://lightlabs.online/site-nav/bar.js
```

Hard-refresh the browser with Ctrl+Shift+R if necessary. To change the menu later, edit GROUPS or banner() in the installer and the master assets under web/site-nav/. Rerun the installer to synchronize the static pages and QR copies. Avoid changing the generated headers individually.

## Suggested later work

The legacy Go demos still use a different typeface and control styles. A separate visual pass could align the forms and metrics with the newer widgets. The old page stylesheets also contain unused header rules. Remove those after checking other template and script consumers. Both changes are intentionally outside this navigation release.
