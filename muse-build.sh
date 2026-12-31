#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=go1.27.3 LC_ALL=C
[[ $(go env GOVERSION) == go1.27.3 ]]
sha=$(git rev-parse HEAD)
dir=tailscale_1.104.5_amd64
mkdir "$dir"
cp LICENSE PATENTS licenses/tailscale.md MUSE.md "$dir/"
flags="-s -w -X tailscale.com/tailcfg.museProbeMode=tok-ord"
flags+=" -X tailscale.com/version.shortStamp=1.104.5 -X tailscale.com/version.longStamp=1.104.5-t${sha:0:9}-muse -X tailscale.com/version.gitCommitStamp=$sha"
tags=ts_omit_captiveportal
go test -mod=readonly -tags "$tags" -ldflags "$flags" ./net/dnsfallback ./net/tsdial ./control/musecontrol -run '^TestMuse'
deps=$(go list -mod=readonly -tags "$tags" -deps ./cmd/tailscaled)
if grep -Eq '^tailscale.com/(feature/captiveportal|net/captivedetection)(/|$)' <<<"$deps"; then
  echo 'unexpected captive portal dependency' >&2
  exit 1
fi
go build -tags "$tags" -mod=readonly -trimpath -buildvcs=false -ldflags "$flags" -o "$dir/" ./cmd/tailscale ./cmd/tailscaled
"$dir/tailscale" version
"$dir/tailscaled" --version
tar --format=gnu --sort=name --owner=0 --group=0 --numeric-owner --mtime=@0 --mode='u+rwX,go+rX,go-w' -cf - "$dir" | gzip -n > tailscale-muse-linux-amd64.tgz
sha256sum tailscale-muse-linux-amd64.tgz "$dir"/tailscale{,d} > SHA256SUMS
cat SHA256SUMS
