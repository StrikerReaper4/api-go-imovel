#!/usr/bin/env bash
# Atualiza o site de imóveis com o que está na main do GitHub (rodar como root).
# Fica em /empresa/infraestrutura/scripts/deploy-imobiliaria.sh
#
# Se algo falhar no meio, o que já estava no ar continua no ar: a API nova só
# substitui a antiga depois de compilar, e o site só é trocado depois do build.
set -euo pipefail

PROJ=/empresa/projetos/imobiliaria
API=$PROJ/api-go-imovel
FRONT=$PROJ/frontend-imovel-bretas
SITE=$PROJ/site

passo() { echo; echo "==> $*"; }

passo "Baixando o código mais novo"
git -C "$API" pull --ff-only
git -C "$FRONT" pull --ff-only

passo "API: compilando e reiniciando"
docker compose -f "$API/deploy/compose.yaml" up -d --build
docker image prune -f >/dev/null

passo "Site: gerando o build (Node no Docker, sem instalar nada no servidor)"
# O build sai em $PROJ/build, FORA do repositório: a pasta dist/ está no Git e,
# se fosse alterada aqui, o próximo git pull reclamaria.
BUILD=$PROJ/build
rm -rf "$BUILD" && mkdir -p "$BUILD"
docker run --rm -v "$FRONT":/app -v "$BUILD":/out -w /app node:20-alpine \
  sh -c "npm ci --no-audit --no-fund --loglevel=error && npx vite build --outDir /out --emptyOutDir"

passo "Site: publicando"
mkdir -p "$SITE"
rsync -a --delete "$BUILD/" "$SITE/"

passo "Conferindo"
sleep 2
curl -fsS -o /dev/null http://127.0.0.1:8080/ && echo "    API respondendo" || echo "    ATENÇÃO: API não respondeu — veja: docker logs imobiliaria-api"
echo "    Site publicado em $SITE ($(find "$SITE" -type f | wc -l) arquivos)"
