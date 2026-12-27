# Muse netcheck build (unofficial)

Based on Tailscale v1.104.5, commit 73a48057aaf5f60e4f770b398e9b7af576b01dbe.
With Go 1.27.3 on Linux amd64, run `bash muse-build.sh` in a clean checkout.
The build restricts netcheck and captive portal DERP probes to Tokyo (7)
and Chicago (12). Ordinary builds keep upstream behavior. The control plane,
authentication, TLS verification and relay routing are unchanged. Other
destinations can still be contacted for connectivity, DNS and actual traffic.
See LICENSE, PATENTS and the third-party notices in licenses/tailscale.md.
