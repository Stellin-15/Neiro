# 15 · Security

Rules are in [security.md](../security.md). This is how to think about them.

## Threat modelling
Ask: what is valuable, who might want it, how could they get it, what stops them?

| Threat | Defence |
|---|---|
| Stranger on the internet | Nothing is exposed; Tailscale only |
| Someone on your home network | Firewall; databases not published |
| Guessing passwords | Rate limits, slow hashing, long passwords |
| Stolen database | Hashed passwords and tokens |
| Another invited user | Ownership checks on every query |
| A malicious website | SameSite cookies, CSRF token, Origin check |
| A malicious file or link | ffprobe, limits, no shell, server-made names |
| Hostile text in a title | Render as text, never HTML |
| A leaked secret in git | `.gitignore`, gitleaks, rotation |
| A vulnerable library | govulncheck and Trivy |
| Disk failure or theft | Backups; disk encryption |

## Principles
- **Defence in depth:** several layers, so one mistake is not enough.
- **Least privilege:** containers run as a normal user, read-only, with no capabilities.
- **Fail closed:** if unsure whether someone is allowed, refuse.
- **Never trust input,** including your own database and filenames.
- **Do not invent cryptography.** Use argon2, SHA-256 and the system random source.

## A trap worth knowing
Docker writes its own firewall rules and can bypass `ufw`. Publishing a port as `8080:8080` opens it
to the network; `127.0.0.1:8080:8080` does not.

## The OWASP Top 10
The standard list of common web risks. Read it once, then point to where Neiro handles each.

## If something leaks
Rotate the secret first, then clean up. Deleting from git is not enough: copies exist.

## Check yourself
1. Which single mistake would hurt most? What second layer protects it?

**Go deeper:** [security, in depth](deep/15-security.md)
