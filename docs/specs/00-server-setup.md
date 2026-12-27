# 00 · Server setup (stage 0)

**Goal:** a safe, always-on server reachable only over Tailscale. All tasks are `[you]`.

## Steps
1. **Back up everything on the laptop.** Installing erases it.
2. Check the hardware: battery not swollen; `smartctl -a` shows a healthy disk; note free space.
3. Install Ubuntu Server LTS. Create a non-root user. Choose disk encryption only if you can
   type a passphrase at every boot.
4. Ignore the lid: set `HandleLidSwitch=ignore` (and the external power variant) in
   `/etc/systemd/logind.conf`, then restart. Use a wired network if possible.
5. Turn on automatic security updates.
6. SSH: add your key, then set `PasswordAuthentication no` and `PermitRootLogin no`.
   Keep the current session open while testing a second one.
7. Install Tailscale, join your tailnet, enable MagicDNS and HTTPS certificates.
   Turn off key expiry for this machine.
8. Firewall: deny incoming, allow outgoing, allow incoming on `tailscale0`.
9. Install Docker Engine and the Compose plugin from Docker's own repository.
10. Attach a second drive for backups.

## Failure cases
| Problem | Response |
|---|---|
| Locked out of SSH | Use the laptop keyboard; that is why the open session matters |
| Power cut | Set the BIOS to start on power if supported; services use `restart: unless-stopped` |
| Overheating | Raise the laptop for airflow; alert on temperature later |

## Done when
- [ ] `ssh` works over the Tailscale name from another device
- [ ] A port scan of the laptop's home-network address shows nothing open
- [ ] It stays up with the lid closed, and comes back after a reboot
- [ ] `docker run hello-world` works
- [ ] Steps recorded in `docs/runbooks/server.md`, without real host names or addresses
