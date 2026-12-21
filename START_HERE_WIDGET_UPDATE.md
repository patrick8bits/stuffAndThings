# Light Labs widget update

This patch requires the previously installed infrastructure widgets. Preserve any local changes to web/balancer.html, web/inventory.html and web/labs/balancer.js before extracting. These are the three original files replaced. The homepage stays in place.

Extract into the stuffAndThings project root and allow replacement of the widget files. Then run in PowerShell with Node 24.

```powershell
Set-Location C:\Users\patri\Projects\stuffAndThings
node tools/space-panels.mjs
git diff -- web/index.html
git status --short
```

The script adds one stylesheet link. Repeat runs skip the existing link. To adjust the gap later, edit web/labs/panels.css. The rule targets adjacent project cards in the existing projects section.

Preview over HTTP from WSL with the following commands.

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Visit http://localhost:8080/ and check the gap above the QR card. Open each new widget and choose View source. File contents are fetched from the same site. The inventory preview never reads form data into the source viewer. Syntax highlighting uses a bundled copy of Prism 1.30.0 with its license in web/labs. No npm installation is required.

In the simulator, try three servers with 900 ms latency. Dots, route lines and server badges share a destination color. Offline routes are dashed. Remove a server and add one to see the free color reused.

Stop the preview with Ctrl+C and deploy from the project root in WSL.

```bash
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
```

Hard refresh the homepage and both widget pages with Ctrl+Shift+R after deploying.
