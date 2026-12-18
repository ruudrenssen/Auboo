# Running Auboo on TrueNAS Community Edition

For TrueNAS Community Edition 25.04 ("Fangtooth") and later, where apps run on Docker. Auboo is installed as a custom app from one YAML file, [`deploy/truenas/auboo.yaml`](../deploy/truenas/auboo.yaml). It runs the same three containers as `docker-compose.yml` (the service, the Web Player and metube for YouTube Import), with two differences that suit TrueNAS:

- Images are pulled from GHCR, because TrueNAS can't build them from this repository.
- Everything runs as TrueNAS's built-in **apps** user (uid 568) instead of 1000, so the usual "Apps" dataset permissions are all Auboo needs.

## 1. Let TrueNAS pull the images

While this repository is private, its images on GHCR are private too. Pick one:

- **Sign TrueNAS in to GHCR (keeps the images private).** On GitHub, create a classic personal access token with only the `read:packages` scope (Settings → Developer settings → Personal access tokens → Tokens (classic)). In TrueNAS go to **Apps → Installed → Configuration → Sign-in to a Docker registry → Add Registry**, choose **Other Registry**, and fill in URI `https://ghcr.io`, any name, your GitHub user name and the token as the password.
- **Make the two images public.** On GitHub open your profile's **Packages**, then `auboo-service` and `auboo-web` → **Package settings → Change visibility → Public**. The code stays private; only the built images become downloadable.

metube's image is public and needs neither.

## 2. Create the datasets

In **Datasets**, create two datasets (or reuse one you already have for the books):

| Dataset (example) | Holds | Mounted as |
|---|---|---|
| `tank/audiobooks` | your Library Folders, one top-level folder per Library | `/library` |
| `tank/apps/auboo` | Auboo's database: Listeners, positions, the index | `/data` |

When you create them, set **Dataset Preset** to **Apps**: that gives the apps user write access. For a dataset that already exists (for example one shared over SMB), open **Edit Permissions** and add an ACL entry for the user **apps** with **Modify**, tick **Apply permissions recursively**, and save. The service only reads books and creates the empty folder of a Library an Admin adds; metube needs write access to save YouTube imports.

Lay the books out as in the README: each top-level folder of `tank/audiobooks` is a Library, such as `Fiction/` or `Kids/`, with Audiobooks inside. Loose files at the top are ignored.

## 3. Install the app

1. Go to **Apps → Discover**, open the **⋮** menu and choose **Install via YAML**.
2. Name the app `auboo`.
3. Paste the contents of [`deploy/truenas/auboo.yaml`](../deploy/truenas/auboo.yaml) into **Custom Config** and change the lines marked `CHANGE` to your dataset paths, such as `/mnt/tank/audiobooks` and `/mnt/tank/apps/auboo`. Both `/library` lines must point at the same dataset.
4. If something else on your TrueNAS already uses port 8080, change `"8080:80"` to, say, `"8090:80"`.
5. Click **Save**. The first start pulls the images, which can take a minute.

Don't want YouTube Import? Delete the `metube:` block and change `AUBOO_METUBE_URL` to `""` before saving.

## 4. Open the Web Player

Go to `http://<truenas-ip>:8080`. The first visit shows **Setup**, where you create the Admin. From there everything is as described in the README: Libraries, Listeners, Pairing and Import.

## Updating

The YAML sets `pull_policy: always`, so **Stop** and then **Start** the app under **Apps → Installed** to fetch the newest images.

## Maintenance

- **Logs:** Apps → Installed → auboo → the logs icon next to a container. A line `scan finished` per Library shows how many Audiobooks were found.
- **Forgot the Admin password:** open **System → Shell** and run `sudo docker ps --format '{{.Names}}' | grep auboo` to find the service container (usually `ix-auboo-service-1`), then `sudo docker exec ix-auboo-service-1 auboo reset-password <name>`. It prints a new password.
- **Change paths or the port later:** Apps → Installed → auboo → **Edit** shows the YAML again.

## Common pitfalls

- **The app won't start and the event log mentions `denied` or `unauthorized`:** step 1 is missing, or the token lacks `read:packages`.
- **Setup fails or the app restarts over and over:** the `/data` dataset isn't writable by the apps user.
- **A Library shows no Audiobooks:** the apps user can't read the books dataset, or the files sit directly in it instead of inside a Library folder.
- **Import says "metube could not be reached" and metube's log shows `mkdir: cannot create directory '/library/.metube': Permission denied`:** the apps user can't write to the books dataset, so metube stops at start. Give **apps** Modify on it (step 2, recursively), or for a dataset with plain Unix permissions set its group to **apps** with write access. Then Stop and Start the app. Or change both `user:` lines to the uid:gid that already owns the books (`ls -ln /mnt/<pool>/<dataset>` in System → Shell).
- **YouTube imports end with permission errors:** the books dataset isn't writable by the apps user. Apply the ACL from step 2 recursively.
- **Moving from a Docker Compose install that ran as user 1000:** give the apps user Modify on the books and data folders (step 2), or change both `user:` lines in the YAML to `"1000:1000"`.
