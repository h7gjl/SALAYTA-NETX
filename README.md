# SALAYTA NETX

Arabic-first, responsive network diagnostics dashboard.

## Features
- Connectivity status and browser-provided network details.
- HTTP latency sampling, median/P95 response timing, and jitter estimate.
- Advanced idle-versus-loaded latency analysis to flag possible bufferbloat or congestion.
- Failed-probe ratio, heuristic findings, confidence label, and a composite quality score.
- Manual Wi-Fi / mobile-data profile labels when the browser cannot identify the active connection.
- Approximate download and upload throughput tests.
- Heuristic connection score and actionable troubleshooting tips.
- Responsive dark dashboard; no build step or backend required.

## Run
Open `index.html` in a modern browser, preferably through GitHub Pages or a local static server. Browser security and cross-origin policies may limit tests when opened as a local file.

## Enable GitHub Pages
1. Open **Settings → Pages** in this repository.
2. Select **Deploy from a branch**.
3. Choose `main` and `/ (root)`, then save.
4. Wait for the Pages deployment to complete.

A GitHub Actions workflow is included to deploy the root site on pushes to `main`.

## Measurement limitations
- Browser HTTP timing is not ICMP ping; it includes DNS, TLS, routing, server, and browser overhead.
- Jitter is estimated as the mean absolute difference between consecutive HTTP timings.
- Failed HTTP probes are not proof of IP packet loss; they can also result from browser restrictions, endpoint availability, or timeouts.
- Loaded-latency increase is only a bufferbloat/congestion indicator, not a definitive diagnosis.
- Throughput values are estimates and depend on the test endpoint, browser, device, network, and cross-origin behavior.
- A website cannot directly change router settings, Wi-Fi channels, or operating-system DNS. Such changes require access to the router or device and explicit authorization.
- Use only on networks you own or are authorized to test.
- Results are not stored by a SALAYTA NETX backend. Test traffic is sent to public measurement endpoints (Cloudflare).

## Version
1.2.0


## Local Agent preview (OpenWrt read-only)

The optional Go agent is an early, read-only integration for computers on a trusted
local network. It serves the dashboard at `http://127.0.0.1:8765` and reads selected
OpenWrt ubus diagnostics. It does not change router configuration.

See [agent setup](agent/README.md) and [architecture/security notes](docs/ARCHITECTURE.md).
GitHub Pages remains browser-diagnostics only; router access requires the local agent.
