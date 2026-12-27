# SALAYTA NETX Local Agent (Preview)

This optional Go agent runs only on the user's computer and serves the dashboard at
http://127.0.0.1:8765. It is intended for networks and routers the user owns or is
authorized to administer.

## Current scope

- Binds to IPv4 loopback only (127.0.0.1).
- Generates a one-time random API token at startup.
- Rejects unexpected Host and Origin headers.
- Requires an IP literal in RFC1918 private IPv4 ranges; no DNS names or public targets.
- Supports OpenWrt ubus JSON-RPC login and read-only calls to system.board,
  network.wireless.status, and network.interface.dump.
- Does not persist credentials, session IDs, or router data.
- Does not change configuration, execute shell commands, scan ports, or enumerate
  unrelated devices.

## Run

Install Go 1.22 or newer, then from the repository root:

```sh
cd agent
go test ./...
go run .
```

Open http://127.0.0.1:8765. The agent prints a random local API token in the terminal.
Keep it private. The browser integration UI is not enabled yet; this preview exposes
the API for controlled local testing.

## OpenWrt prerequisites

The router must expose the ubus HTTP endpoint (commonly `/ubus`) and have a dedicated
account with a restricted rpcd ACL. Do not use the root account for routine integration.
Create a read-only role limited to the exact methods required by the adapter:
`session.login`, `system.board`, `network.wireless.status`, and
`network.interface.dump`. Exact ACL object/method names may vary by OpenWrt release
and installed packages. If ubus HTTP is disabled, the agent reports that inspection
is unavailable; it does not attempt to enable it.

## Security notes

The first preview uses HTTP to the router because OpenWrt ubus deployments commonly
expose HTTP locally. Use it only on a trusted LAN. Do not use this preview over
untrusted Wi-Fi. Credentials are sent directly from the agent to the selected private
router and are held only for the request; use HTTPS with certificate validation before
any broader deployment. The local API token is required on inspection requests.

This is read-only preview software, not a production router management tool.
