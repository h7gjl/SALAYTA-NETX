# SALAYTA NETX

Arabic-first, responsive network diagnostics dashboard.

## Features
- Connectivity status and browser-provided network details.
- HTTP latency sampling and jitter estimate.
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
- Throughput values are estimates and depend on the test endpoint, browser, device, network, and cross-origin behavior.
- A website cannot directly change router settings, Wi-Fi channels, or operating-system DNS. Such changes require access to the router or device and explicit authorization.
- Use only on networks you own or are authorized to test.
- Results are not stored by a SALAYTA NETX backend. Test traffic is sent to public measurement endpoints (Cloudflare).

## Version
1.0.0
