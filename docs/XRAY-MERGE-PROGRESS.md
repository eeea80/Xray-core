# XRAY-MERGE-PROGRESS (checkpoint)

> Task: merge PattNG support (`finalmask` type `merge`) into OUR Xray fork and validate.
> This file is committed after every step so a restart can resume from it.

## Facts
- Upstream: `XTLS/Xray-core`. Fork: `eeea80/Xray-core` (origin).
- Final base: **v26.11.9 tag** (`676eaf6`, the exact release running on the router) because main removed the legacy socks outbound format (`servers`) that the live engine config still uses (commit `5780f0d`, "Config: Remove legacy nested format in every proxy outbound").
- First attempt on main `57134e7` + merge passed `run -test` but PANICKED at runtime on the live config (`Destination.NetAddr` nil). Branch `merge-finalmask` (local) is kept only as history.
- Reference port source: `patterniha/Xray-core` v26.12.1, commit `15494e0`.
- `gh` token scopes: gist, read:org, repo -> NO `workflow` scope; armv7 CI workflow lives in the AWG package (`awgchainsetup/docs/xray/build-armv7.yml`), not in this branch.
- Local Go: 1.27.4 (`F:\awg\build\go`).

## Branch
- `merge-26.11.9` = `v26.11.9` + one commit `a1cbcfb`:
  - `transport/internet/finalmask/merge/{config.proto,config.pb.go,config.go,conn.go,conn_test.go}` (patterniha v26.12.1 logic)
  - `infra/conf/transport_finalmask.go`: register `"merge"` -> `MergeMask{Times,DelayMs,MaxBytes}`
  - `core/core.go`: version marker 26.12.1 (feature marker; base is still v26.11.9)

## Validated (checkpoint 2, 2026-12-08)
- [x] `go test ./transport/internet/finalmask/merge/...` -> ok
- [x] arm build: `xray-linux-armv7-merge26119`, 30,736,508 bytes, md5 `5a9ccd2f9a81c965f85be3e8f25ae217`, `Xray 26.12.1 ... a1cbcfb (go1.27.4 linux/arm)`
- [x] Router `run -test`: Serverless/PattNG profile -> Configuration OK
- [x] Router `run -test`: live engine config `/tmp/awg-engine/config.json` -> Configuration OK
- [x] Router `run -test`: SIM config `/root/sim/root/tmp/awg-engine/config.json` -> Configuration OK
- [x] Runtime: live-config clone on shifted ports (+1000) -> socks 204 / http 204 / egress 104.28.226.224 (same as production)
- [x] Runtime: merge mask smoke on isolated port -> http 204, https egress IP
- [x] Swapped `/usr/bin/xray-official` (atomic mv) after local backup; running chain untouched: 10808/10809 = 204, egress 104.28.226.224

## Backups
- Old `/usr/bin/xray-official` (official 26.11.9, md5 `d12d5e8f6e6238e2ed5a96e7350d419b`) is kept only locally (the router backup copy failed):
  `F:\awg\BU\pre-xraymg-20261208-1432\xray-official.26.11.9` (md5 verified). Restore with scp + atomic mv if ever needed.

## Remaining
- [x] Swap `/usr/bin/xray-official` (done, see above)
- [ ] Core version audit (xray-official, sing-box-lx, OpenVPN, Tor, dnscrypt-proxy, ...) -> recorded in the AWG package STATE.md Addendum 27
- [ ] IPv6 clarification audit -> recorded in the AWG package STATE.md Addendum 27
- [x] Register in BUGS/CHANGES/BACKUPS/STATE (AWG package), rebuild `F:\awg\awgchainsetup.zip`

## Notes
- The running xray process still uses the old in-memory binary; the merge build activates on the next engine restart.
- Router /tmp is tmpfs (241M); clean old test binaries before copying 30M+ files.
