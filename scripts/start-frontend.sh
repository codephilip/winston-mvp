#!/bin/bash
# Starts the optional Next.js web dashboard.
# Run from the repo root, or set WINSTON_DIR to the repo path.
set -e
cd "${WINSTON_DIR:-$(cd "$(dirname "$0")/.." && pwd)}/web"
exec "$(command -v node)" node_modules/next/dist/bin/next start -H 127.0.0.1 -p "${WINSTON_FRONTEND_PORT:-49711}"
