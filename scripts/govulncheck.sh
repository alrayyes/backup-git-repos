#!/bin/sh
# The one govulncheck pin. No bot reads it: bump it by hand.
set -eu
exec go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 "$@"
