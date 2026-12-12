#!/usr/bin/env bash
# Builds the web demo into _site/: the static page plus the compiled
# session kit in _site/kit/. Serve it with any static server, e.g.
#   ./scripts/build-demo.sh && npx serve _site
set -euo pipefail
cd "$(dirname "$0")/.."
(cd ts/session-kit && { [ -d node_modules ] || npm ci --no-audit --no-fund; } && npm run build --silent)
rm -rf _site && mkdir -p _site/kit
cp app/web-demo/index.html app/web-demo/app.js _site/
cp ts/session-kit/dist/*.js _site/kit/
mkdir -p _site/registry && cp registry/*.json _site/registry/   # descriptors the page decodes with
echo "built _site/"
