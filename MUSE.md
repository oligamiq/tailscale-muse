# Muse netcheck build (unofficial)

Based on Tailscale v1.104.5, commit 73a48057aaf5f60e4f770b398e9b7af576b01dbe.
With Go 1.27.3 on Linux amd64, run `bash muse-build.sh` in a clean checkout.
Set `TS_MUSE_DERP_REGIONS` to region codes or region:node names (e.g.
`tok,ord:12e`), or `all` for unrestricted probes. Default: `tok,ord`.
For control HTTPS and Noise dials the daemon first tries IPv4 addresses
verified for that hostname by Muse Bridge (`TS_MUSE_CONTROL_FILE`, a local
hook report). Missing or failed candidates leave the normal dial plan and
DNS available. The daemon re-reads the report on each new connection.

This selection limits automatic netcheck probes and bootstrap DNS fallback.
Muse Bridge passes `TS_MUSE_DERP_MAP` (base64 of the generator's JSON map of
region codes and IPv4 nodes) to the daemon. Missing or unmatched maps disable
bootstrap DNS fallback. Relay traffic can still use other regions. Physical
DERP, STUN and system dials use IPv4; tailnet IPv6 addresses are unchanged.
Muse builds omit captive portal detection with the upstream
`ts_omit_captiveportal` tag. Ordinary builds keep upstream behavior. The control plane,
authentication, TLS verification and relay routing are unchanged. Other
destinations can still be contacted for connectivity and actual traffic.
See LICENSE, PATENTS and the third-party notices in licenses/tailscale.md.
