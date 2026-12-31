# Security

İndirgen is meant to run for one person, on their own computer or server, reachable only locally or through a VPN.

## Reporting a vulnerability

Only the latest release gets security fixes.

Please report security problems privately through GitHub: [Report a vulnerability](https://github.com/yfthcn/indirgen/security/advisories/new). Do not open a public issue for them.

Include the version (`indirgen version`), how it is installed (native or Docker) and the steps to reproduce.

**Türkçe:** Güvenlik açığını herkese açık issue olarak yazma. [Buradan](https://github.com/yfthcn/indirgen/security/advisories/new) gizli olarak bildir. Yalnız son sürüm güvenlik düzeltmesi alır.

## What İndirgen protects

- Without network access (the default), it listens on `127.0.0.1` only.
- With network access on, every request from another device needs the access token. Each request is also checked for cross-site origins (CSRF) and for a Host name it does not know (DNS rebinding).
- File serving and deletion are confined to the archive and the temporary folder.
- Engine and self-updates are installed only after their SHA-256 checksum matches the release.

## Checking a download

The files of releases after 1.1.1 carry a signed build provenance attestation: it shows that this repository's release workflow built them. With the [GitHub CLI](https://cli.github.com):

```sh
gh attestation verify indirgen-linux-amd64 --repo yfthcn/indirgen
```

This is a check you run yourself. `install.sh` and the self-update compare the SHA-256 checksum only.

## Your data

Settings, the access token, the Telegram bot key, cookies and the download history live in the data folder (`~/.local/share/kaktusdev/indirgen` or Docker's `./data`), never in this repository. A backup ZIP contains all of them: keep it private.
