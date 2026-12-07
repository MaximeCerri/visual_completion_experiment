#!/usr/bin/env bash
# Aperçu local de la page des résultats, telle que GitHub Pages la publiera
# (README.md + figures/, thème Cayman). Il faut Docker Desktop démarré.
#
#   ./apercu_resultats.sh
#
# puis ouvrir http://localhost:8765/visual_completion_experiment/resultats/
# Relancer le script après chaque modification du README (Ctrl+C pour arrêter).
# La configuration Jekyll ci-dessous reprend celle de .github/workflows/pages.yml.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=ghcr.io/actions/jekyll-build-pages:v1.0.13
BASE=/visual_completion_experiment/resultats
PORT=8765

rm -rf _apercu
mkdir -p _apercu/src
cp README.md _apercu/src/
cp -r figures _apercu/src/
cat > _apercu/src/_config.yml <<EOF
theme: jekyll-theme-cayman
title: "Complétion visuelle : bords et surfaces"
description: "Expérience en ligne : plan, résultats et code"
baseurl: "$BASE"
EOF

# Chemin du dossier pour Docker (forme Windows sous Git Bash).
ICI=$(pwd -W 2>/dev/null || pwd)
MSYS_NO_PATHCONV=1 docker run --rm -v "$ICI/_apercu:/apercu" --entrypoint bash \
  -e JEKYLL_ENV=production \
  -e PAGES_REPO_NWO=MaximeCerri/visual_completion_experiment \
  -e PAGES_API_URL=https://api.github.com \
  "$IMAGE" -c "cd \$BUNDLE_APP_CONFIG && bin/github-pages build --source /apercu/src --destination /apercu/site$BASE"

echo
echo "Aperçu : http://localhost:$PORT$BASE/"
cd _apercu/site
python -m http.server "$PORT" --bind 127.0.0.1
