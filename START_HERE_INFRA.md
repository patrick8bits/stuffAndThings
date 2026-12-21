# Light Labs infrastructure widgets

Extract at the root of stuffAndThings, beside web/ and deploy/. This adds two pages, shared assets under web/labs/ and an installer. No existing page is bundled. Both tools are plain browser JavaScript. No npm install, build, API, live server connections or extra container is needed.

## Add the homepage cards

From Windows PowerShell with Node 24, run

```powershell
Set-Location C:\Users\patri\Projects\stuffAndThings
node tools/add-infrastructure.mjs --dry-run
node tools/add-infrastructure.mjs
git diff -- web/index.html
git status --short
```

The script appends missing cards after the last ll-feature anchor. It preserves the original navigation. Both pages link to each other and to Home. If the homepage structure has changed and no cards match, the script stops before writing. In that case add links to /inventory.html and /balancer.html in your project section.

## Preview and deploy

From Ubuntu in WSL, serve the web directory over HTTP. Opening HTML files directly can block JavaScript modules.

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Visit http://localhost:8080/ and try the cards. Other projects that need backend services may require their normal server. Stop the preview with Ctrl+C. For the existing playbook that publishes the full web directory, run

```bash
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
```

Check /inventory.html and /balancer.html. Hard refresh the homepage with Ctrl+Shift+R if cached. If you use a static file allowlist, include web/labs/ and both new pages. No production deployment is performed by this package.

## Try the simulator

Pause and choose weighted round robin. Set weights to 4, 1 and 1. Reset stats and advance six requests. Expect four, one and one. Switch to IP hash with one client and take its selected server offline. Try restoring it. The simulation uses fixed latency per server, with no capacity limit. It illustrates routing concepts and does not emulate a particular NGINX release. Removing a node recalculates share among remaining nodes. Totals cover the full run. The diagram displays up to 80 in-flight dots.

## Try the inventory generator

The sample contains documentation addresses. Replace them before using the inventory. Host aliases must be unique. The environment names the output directory. Each host joins a dc_ group and a role_ group. Variables use JSON object input. Use distinct variable names across sibling groups to avoid unexpected overrides. Provide trusted values only. Do not include credentials. Exports are plaintext. Edits do not persist on refresh.

Extract the sample ZIP in a separate empty directory. From that directory run

```bash
ansible-inventory -i inventory/production/hosts.yml --graph
ansible-inventory -i inventory/production/hosts.yml --host edge-01
```

Expect dc_denver, dc_chicago, role_edge and role_origin. The edge-01 host should inherit ansible_user and http_port and include its own address and weight. These commands inspect local data without contacting hosts.
