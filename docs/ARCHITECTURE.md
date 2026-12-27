# SALAYTA NETX Architecture

## Deployment modes

1. **Hosted Web** (GitHub Pages): browser-based measurements and recommendations only.
2. **Local Agent Preview**: optional Go process on the user's computer, bound to
   127.0.0.1:8765, serving the dashboard and exposing a read-only OpenWrt adapter.
3. **Router adapters**: OpenWrt first. Other vendors are added only when a documented,
   supported management API exists.

## Adapter contract (planned)

Each adapter will implement:

- detect: identify a supported router endpoint without broad network scanning
- read: retrieve approved diagnostic facts
- plan: produce a proposed change with evidence, risk, and expected impact
- apply: apply only an explicitly approved allow-listed change
- verify: re-run the relevant checks
- rollback: restore the exact prior configuration if verification fails

The current OpenWrt preview implements only authenticated read operations. Apply,
verify, and rollback are deliberately not implemented yet.

## Security invariants

- No router credentials in the hosted website, telemetry, logs, or persistent storage.
- Local agent listens on loopback only.
- Explicit private IPv4 literal required; no arbitrary URL or DNS target.
- Strict Host/Origin checks and a random local API token.
- No shell execution and no user-supplied ubus method names.
- No router writes until backup, explicit per-change consent, and rollback tests exist.
