# Light Labs Python Chess — Quick start

**This is an add-on to your existing Go portfolio repository, not a separate replacement.**

1. Save/commit the current repository, then extract this archive into:

   `C:\Users\patri\Projects\stuffAndThings`

   Keep the folder structure. `web/index.html` and `web/go.html` are updated
   from the Light Labs homepage previously created in this conversation.
   Inspect/reconcile those two files if you have since edited them.

2. Stop any running Go server/container on local port 8080, then open PowerShell
   or WSL in the project root and run:

   ```bash
   docker compose -f docker-compose.chess.yml up --build
   ```

   Open `http://localhost:8080/chess.html` and the homepage. When finished,
   press Ctrl+C. Docker Desktop must be running.

3. Run your usual Go tests, review `git diff`, and push the new files.
   The new `.github/workflows/chess.yml` adds Python CI without removing Go CI.

4. Redeploy the Go site (its container serves the new static pages):

   ```bash
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
   ```

5. Deploy Python chess behind the existing HTTPS NGINX configuration:

   ```bash
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/chess.yml
   ```

6. Verify `https://lightlabs.online/chess.html` and
   `https://lightlabs.online/api/chess/health`.

**Read `docs/CHESS_DEPLOY.md` for the complete procedure, prerequisites,
recovery steps, license note, and limitations.**

**Scope and verification:** This package was checked for Python syntax,
JavaScript syntax, and YAML parsing here. Runtime chess tests and the
production playbook still need to run in your environment (we don't have
access to your Docker daemon, VPS, or the third-party chess library here).
