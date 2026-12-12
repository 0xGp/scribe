#!/usr/bin/env bash
# Builds the GitHub Pages site into _site/: the landing page (app/site) at
# the root, and the session-keys demo (app/web-demo) in _site/demo/ with the
# compiled session kit in _site/demo/kit/. Serve it with any static server, e.g.
#   ./scripts/build-demo.sh && npx serve _site
set -euo pipefail
cd "$(dirname "$0")/.."
(cd ts/session-kit && { [ -d node_modules ] || npm ci --no-audit --no-fund; } && npm run build --silent)
rm -rf _site && mkdir -p _site/demo/kit _site/demo/registry
cp app/site/index.html app/site/site.css app/site/site.js _site/
cp app/web-demo/index.html app/web-demo/app.js _site/demo/
cp ts/session-kit/dist/*.js _site/demo/kit/
cp registry/*.json _site/demo/registry/   # descriptors the demo decodes with
echo "built _site/"
