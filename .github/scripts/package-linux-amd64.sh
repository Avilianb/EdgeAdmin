#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORKSPACE="$(cd "$ROOT/.." && pwd)"
EDGE_API_ROOT="$WORKSPACE/EdgeAPI"
EDGE_NODE_ROOT="$WORKSPACE/EdgeNode"

VERSION="$(sed -nE 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"([0-9.]+)".*/\1/p' "$ROOT/internal/const/const.go" | head -n 1)"
API_VERSION="$(sed -nE 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"([0-9.]+)".*/\1/p' "$EDGE_API_ROOT/internal/const/const.go" | head -n 1)"
NODE_VERSION="$(sed -nE 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"([0-9.]+)".*/\1/p' "$EDGE_NODE_ROOT/internal/const/const.go" | head -n 1)"

if [[ -z "$VERSION" || -z "$API_VERSION" || -z "$NODE_VERSION" ]]; then
  echo "could not detect edge-admin, edge-api, or edge-node version" >&2
  exit 1
fi

rm -rf "$ROOT/dist" "$EDGE_API_ROOT/dist" "$EDGE_NODE_ROOT/dist"

(
  cd "$EDGE_NODE_ROOT"
  bash .github/scripts/package-linux-amd64.sh
)

API_DIST="$ROOT/dist/edge-admin/edge-api"
mkdir -p "$API_DIST/bin" "$API_DIST/configs" "$API_DIST/logs" "$API_DIST/data" "$API_DIST/deploy" "$API_DIST/installers"
cp "$EDGE_API_ROOT/build/configs/api.template.yaml" "$API_DIST/configs/"
cp "$EDGE_API_ROOT/build/configs/db.template.yaml" "$API_DIST/configs/"
cp "$EDGE_NODE_ROOT/dist/edge-node-linux-amd64-community-v${NODE_VERSION}.zip" "$API_DIST/deploy/edge-node-linux-amd64-v${NODE_VERSION}.zip"

(
  cd "$EDGE_API_ROOT"
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
    go build -trimpath -tags community -ldflags="-s -w" \
    -o "$API_DIST/installers/edge-installer-helper-linux-amd64" \
    ./cmd/installer-helper/main.go

  GOOS=linux GOARCH=amd64 CGO_ENABLED=1 \
    go build -trimpath -tags community -ldflags="-s -w" \
    -o "$API_DIST/bin/edge-api" \
    ./cmd/edge-api/main.go
)

CGO_ENABLED=0 go run -tags community "$ROOT/cmd/edge-admin/main.go" generate
cp "$ROOT/web/public/js/components.src.js" "$ROOT/web/public/js/components.js"
cp "$ROOT/web/public/js/utils.js" "$ROOT/web/public/js/utils.min.js"

ADMIN_DIST="$ROOT/dist/edge-admin"
mkdir -p "$ADMIN_DIST/bin" "$ADMIN_DIST/configs" "$ADMIN_DIST/logs"
cp -R "$ROOT/web" "$ADMIN_DIST/"
rm -f "$ADMIN_DIST"/web/tmp/* || true
rm -rf "$ADMIN_DIST/web/public/js/components"
rm -f "$ADMIN_DIST/web/public/js/components.src.js"
cp "$ROOT/build/configs/server.template.yaml" "$ADMIN_DIST/configs/"

GOOS=linux GOARCH=amd64 CGO_ENABLED=1 \
  go build -trimpath -tags community -ldflags="-s -w" \
  -o "$ADMIN_DIST/bin/edge-admin" \
  "$ROOT/cmd/edge-admin/main.go"

find "$ADMIN_DIST" -name ".DS_Store" -delete
find "$ADMIN_DIST" -name ".gitignore" -delete
find "$ADMIN_DIST" -name "*.less" -delete

(
  cd "$ROOT/dist"
  zip -r -X -q "edge-admin-linux-amd64-community-v${VERSION}.zip" edge-admin/
  sha256sum "edge-admin-linux-amd64-community-v${VERSION}.zip" > SHA256SUMS.txt
)
