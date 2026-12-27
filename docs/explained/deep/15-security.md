# 15 · Security, in depth

[Overview](../15-security.md)

## STRIDE, applied
| Threat | Question for Neiro | Answer |
|---|---|---|
| **S**poofing | Can someone pretend to be a user? | hashing, sessions, rate limits |
| **T**ampering | Can data be altered in transit or storage? | TLS, constraints |
| **R**epudiation | Can someone deny an action? | logs with user and request id |
| **I**nformation disclosure | Can private data leak? | ownership checks, careful logs |
| **D**enial of service | Can it be exhausted? | body limits, timeouts, hashing slots |
| **E**levation of privilege | Can a member act as owner? | role check on the server |

## Trust boundaries
```
internet | tailnet | Caddy | api | databases
                              worker | YouTube (hostile input)
```
Check data each time it crosses a line inward.

## Injection is one mistake in many costumes
Data gets treated as instructions.
| Kind | Cure |
|---|---|
| SQL | parameters |
| Shell | argument list, no shell |
| HTML/script | escape on output |
| Path | server-made names |
| Log | structured logging (JSON escapes newlines) |

## Secrets
They live in `.env` on the server. Grown-up options: Docker secrets, HashiCorp Vault, cloud secret
managers, and short-lived credentials that expire by themselves.

## Supply chain
Your program is mostly other people's code. `go.sum` pins exact content, `govulncheck` finds known
flaws you actually call, Trivy scans the image, and base images must be rebuilt to get patches.

## Real incidents and the lesson for you
| Incident | What happened | Lesson |
|---|---|---|
| **Equifax, 2017** | A known web framework flaw left unpatched | Update dependencies |
| **Log4Shell, 2021** | A logging library ran code from logged text | Input reaches unexpected places |
| **Heartbleed, 2014** | A missing bounds check leaked server memory | Validate lengths |
| **Capital One, 2019** | SSRF reached cloud credentials | Restrict what servers may fetch |
| **xz utils, 2024** | A backdoor planted by a trusted maintainer | Know what you depend on |
| Countless leaked keys on GitHub | Bots find them within minutes | Scan before pushing; rotate |

Your repository is public, so the last row applies to you directly.

## Zero trust
Old model: inside the network is safe. Newer (Google's BeyondCorp): every request proves itself.
Neiro does both: Tailscale limits who can connect, and login is still required.

## Try it
Attack your own app: request another user's playlist id; send a huge body; log in wrong ten times;
upload a file named `../../x.mp3`.

## Questions, with answers
1. *Is a private network enough to skip login?* No: a lost phone or a friend's malware is inside it.
2. *Why is "we will add security later" costly?* Ownership checks and hashing shape tables and code.
