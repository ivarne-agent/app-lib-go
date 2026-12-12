# M4 WP S1: full localtest stack mode and level-3 smoke tokens

## What changed (scripts/ only)

- `scripts/localtest-up.sh`: new `--full` (the default 13-container stack with the real PDP and pdf3, i.e.
  `studioctl env up -r localtest-v2` without `--minimal`) and `--switch`. No argument = minimal, as before.
  - A running stack of the other mode is refused (exit 1) unless `--switch` is given; studioctl itself then stops
    and restarts it (`stopOnSwitch`, `minimal.go:134`). The check uses `stack-mode.sh`.
  - `--full` checks that `STUDIO_CA_BUNDLE` is a readable file; it defaults it to `/etc/ssl/certs/ca-certificates.crt`
    when that exists (this sandbox already exports that).
  - After start it prints `free -m` and `docker stats --no-stream` (name, memory, cpu).
- `scripts/stack-mode.sh` (new): prints `minimal`, `full` or `down` from `docker ps` (full = the
  `localtest-v2-authorization` container runs).
- `scripts/lib-token.sh` (new, sourced): `test_user_token PLATFORM USER_ID` calls
  `GetTestUserToken/{id}?authenticationLevel=3` (`AUTH_LEVEL` overrides). `smoke-m0..m3` and `smoke-m4-process` use it.
  The org token calls already asked for level 3.

## Switching

- To full: coordinate with every session using the stack, then `scripts/localtest-up.sh --full --switch`
  (interrupts all of them). Re-run `scripts/run-example.sh` afterwards: the app must be registered with the new front
  door (S2 does this).
- Back: `scripts/localtest-up.sh --switch`.
- Nothing is kept between starts in either mode.

## Expected memory and images

- Minimal about 0.64-0.97 GB; default about 1.7 GB (plan section 0.2): +0.8-1.1 GB idle, more while Chromium renders.
- To pull (plan section 0.2, not yet pulled): `localtest-register`, `-profile`, `-authentication`, `-authorization`,
  `-access-management`, `-events`, `-resource-registry`, `-notifications` (tag `sha-ed6d018`). pdf3
  (`runtime-pdf3-worker:tt02`, 425 MB) is already present.

## Verified / unverified

- Verified: `bash -n` and `shellcheck -x` on all scripts; `localtest-up.sh --full` against the running minimal stack
  refuses with exit 1 and touches nothing; `stack-mode.sh` prints `minimal` now; plain `localtest-up.sh` is a no-op
  on the running stack; smoke-m0, m1, m2, m3 PASS at level 3 against the minimal stack.
- Verified by reading studioctl help/source only: `--full` equals `env up -r localtest-v2` without `--minimal`;
  switching is stop then start.
- NOT run: `--full` or `--switch` for real, so the memory figures, the image pulls, the `docker stats` output format
  and the `stack-mode.sh` container name `localtest-v2-authorization` in full mode are unverified.
- Not run: `smoke-m4-process.sh` (restarts the app); its token change is untested.
- `docs/m0-localtest-runbook.md` (listed under S1 in the plan) was not touched, as instructed.
