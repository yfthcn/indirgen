# Changelog

## 1.2.0 · 2026-12-31

- **License: GPL-3.0-or-later** from this release on. Releases up to and including 1.1.1 stay under the MIT license.
- **Installer in English**: the install script and the messages of `indirgen install` and `indirgen uninstall` are now in English.
- **Security**: a device signed in with the token only could make a download engine fetch İndirgen's own backup, and with it the token, the Telegram key and the cookies. The engines no longer get such pages, and links to this computer are refused from the token and from Telegram; this computer and paired devices can still use them. Update if you gave the token to a device you do not fully trust.
- **Browser extensions** can only add links; before, any installed extension could also reach other actions, such as a restore, on this computer.
- **Restoring a backup** limits the unpacked size too, not only the size of the ZIP.
- **`uninstall -purge`** deletes only İndirgen's own files. With `-data` pointing to a folder that already had other files, it used to delete those as well.
- **Faster with a long queue**: the page loads less data, the list redraws faster, and deleting many files or clearing finished downloads no longer takes seconds. The "preparing" bar no longer keeps the browser busy.
- **Skipped downloads** no longer send the full folder paths of existing files to the browser.
- **ffmpeg** is downloaded from `FFmpeg-Builds/FFmpeg-Builds`, the new address of the same project.
- **What's new** shows bold text as bold, and the icons in file lists have the right size.
- **Finished downloads** no longer show a full progress bar, and their download buttons are quieter.
- **Report a bug** on the About screen opens an English or Turkish form with the diagnostics filled in, without your folder paths.
- **Verifiable downloads**: release files carry a build provenance attestation; check one with `gh attestation verify <file> --repo yfthcn/indirgen`.

## 1.1.1 · 2026-12-05

- **`indirgen --version` and `-version`** now print the version. They failed as unknown flags; `indirgen version` kept working.
- **Browser extension 1.0.1**: the version that carries the Firefox changes of 1.1.0 (data-collection declaration, Firefox 140 or newer), so the stores accept it as a new upload.

## 1.1.0 · 2026-12-04

- **Data folder moved** to `~/.local/share/kaktusdev/indirgen` (`$XDG_DATA_HOME/kaktusdev/indirgen` when set), the shared folder of the author's apps. The first `indirgen serve` (the service) or `indirgen install` moves the old `~/.local/share/indirgen` there by itself, after writing a ZIP of everything except the engines and temporary download folders to `~/.local/share/kaktusdev/indirgen-yedek-<date>.zip`; the installed engines keep working and a service installed by 1.0 is rewritten to the new folder. `install` stops the running service for the move; while another İndirgen still runs on the old folder nothing is moved and it says to stop that one first. Other commands (`token`, `engines`, `update`, `status`, `uninstall`) use the data where it is. If the move fails, İndirgen does not start, says why, leaves the old folder whole and removes the ZIP. `uninstall -purge` deletes the ZIP too; without `-purge` it shows where it stays. `INDIRGEN_DATA`, a custom `-data` and Docker's `/data` are unchanged.
- **`indirgen pair`**: prints a one-time pairing code and the pairing links from the running İndirgen, valid for 5 minutes. It is the first sign-in for Docker, where the browser on the host does not count as this computer; add `-listen` when İndirgen listens on one address only (e.g. a VPN address).
- **Settings only from this computer or a paired device**: settings and other admin actions are open to this computer and to devices paired by QR or pairing code. Devices signed in with the token can still add downloads and see the queue and files, but no longer change settings. A connection that starts and ends on the same address of this machine counts as this computer; requests through a proxy never do.
- **Browser extension**: Firefox 140 or newer.
- **Fixes**: the Telegram bot no longer restarts in a loop on a message without a caption; file serving, the archive folder checks and proxy detection are stricter; network access listens on IPv4 only; an engine release that cannot be verified is refused.
- **Launchers**: `indirgen install` registers İndirgen in `~/.local/share/kunye/indirgen.toml`, so launchers such as Buyruk list it as installed; `uninstall` removes it. The repository has `indirgen.sh` to start, stop, restart, open or watch the installed service.
- **Building from source** needs Go 1.27 or newer.

## 1.0.1 · 2026-10-30

- **Subscribing asks how**: the Subscribe button opens a small dialog with the check interval, how many of the newest items each check looks at, and "Don't download what is there now, only what comes next". With that ticked, the first check downloads nothing and marks the newest items as seen; later checks download only what is new. The subscription says "Existing items marked; only new ones will be downloaded from now on." and does not count them as new.
- **Theme icons**: the auto, dark and light buttons in the settings header are drawn as icons, no longer as characters that some fonts showed in part.
- **Running downloads on a phone**: their speed and time left stay on one line; less important figures give way when the screen is narrow.
- **No macOS binary**: the native install is Linux only (amd64, arm64). Windows and macOS run İndirgen in Docker Desktop; the README has the steps (experimental, not tested there yet). The install script on a Mac now points there.

## 1.0.0 · 2026-10-29

First release: a self-hosted media downloader for one person, in one Go binary.

- **yt-dlp and gallery-dl behind one interface**: paste links, see what they are, pick quality or posts, download. İndirgen picks the engine and falls back to the other; "already downloaded" is recognised before downloading again.
- **Engines kept current**: yt-dlp, gallery-dl, ffmpeg and Deno install themselves, update to the latest stable release (yt-dlp nightly on request), are checksum-verified and test-run first, and can be rolled back.
- **Queue and archive**: live progress, per-site parallelism, retries, night hours, speed limit, low-disk guard; browse, search, play, ZIP and delete downloads in the browser.
- **Subscriptions and Instagram**: channels, playlists, profiles and galleries checked on a schedule; Instagram sections or hand-picked posts.
- **From anywhere**: a Telegram bot, an iPhone Shortcut, a browser extension (Chrome/Edge, Firefox), and the phone as a home-screen app, paired by QR or a short code.
- **Private by default**: listens on this computer only; other devices need the token and are listed under Connected devices, where each can be signed out. No account, no telemetry.
- **Logins**: Firefox's logins used directly, or an imported cookies.txt, one file per site.
- **Install**: a user systemd service on Linux without sudo, or Docker (amd64, arm64); self-update checked against SHA256SUMS; backup and restore in one ZIP.
