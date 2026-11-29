#!/usr/bin/env bash
# Instalação INICIAL do site de imóveis na VPS (rodar uma vez, como root).
# Pode rodar de novo sem estragar nada: o que já existe é mantido.
#
# Espera os repositórios clonados em:
#   /empresa/projetos/imobiliaria/api-go-imovel
#   /empresa/projetos/imobiliaria/frontend-imovel-bretas
set -euo pipefail

INFRA=/empresa/infraestrutura
PROJ=/empresa/projetos/imobiliaria
API=$PROJ/api-go-imovel
DEPLOY=$API/deploy

passo() { echo; echo "==> $*"; }
senha() { openssl rand -hex 24; }

passo "Nginx e certbot (HTTPS gratuito)"
export DEBIAN_FRONTEND=noninteractive
apt-get install -y -q nginx certbot python3-certbot-nginx rsync >/dev/null
rm -f /etc/nginx/sites-enabled/default

passo "PostgreSQL compartilhado ($INFRA/postgres)"
cp "$DEPLOY/postgres.compose.yaml" "$INFRA/postgres/compose.yaml"
if [ ! -f "$INFRA/postgres/postgres.env" ]; then
  echo "POSTGRES_PASSWORD=$(senha)" > "$INFRA/postgres/postgres.env"
  chmod 600 "$INFRA/postgres/postgres.env"
  echo "    senha do superusuário criada em $INFRA/postgres/postgres.env"
fi
docker compose -f "$INFRA/postgres/compose.yaml" up -d --wait

passo "Senhas do projeto ($DEPLOY/.env)"
if [ ! -f "$DEPLOY/.env" ]; then
  sed -e "s/^DB_PASSWORD=.*/DB_PASSWORD=$(senha)/" \
      -e "s/^JWT_SECRET=.*/JWT_SECRET=$(senha)/" \
      "$DEPLOY/.env.example" > "$DEPLOY/.env"
  chmod 600 "$DEPLOY/.env"
  echo "    criado com senhas aleatórias"
fi
set -a; . "$DEPLOY/.env"; set +a

passo "Banco '$DB_NAME' e usuário '$DB_USER' dentro do PostgreSQL"
docker exec -i postgres psql -U postgres -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$DB_USER') THEN
    CREATE ROLE $DB_USER LOGIN PASSWORD '$DB_PASSWORD';
  ELSE
    ALTER ROLE $DB_USER LOGIN PASSWORD '$DB_PASSWORD';
  END IF;
END \$\$;
SELECT 'CREATE DATABASE $DB_NAME OWNER $DB_USER'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = '$DB_NAME') \gexec
SQL

passo "Nginx do domínio ($INFRA/nginx)"
# Só copia na primeira vez: depois o certbot acrescenta o HTTPS neste arquivo,
# e sobrescrever apagaria o certificado da configuração.
[ -f "$INFRA/nginx/imoveisbretas.conf" ] || cp "$DEPLOY/nginx-imoveisbretas.conf" "$INFRA/nginx/imoveisbretas.conf"
ln -sf "$INFRA/nginx/imoveisbretas.conf" /etc/nginx/sites-enabled/imoveisbretas.conf
mkdir -p "$PROJ/site"
nginx -t && systemctl reload nginx

cp "$DEPLOY/deploy.sh" "$INFRA/scripts/deploy-imobiliaria.sh"
chmod +x "$INFRA/scripts/deploy-imobiliaria.sh"

passo "Pronto. Próximos passos:"
echo "  1) Restaurar o banco vindo do PC (se for a primeira vez)."
echo "  2) Publicar: $INFRA/scripts/deploy-imobiliaria.sh"
echo "  3) HTTPS:    certbot --nginx -d imoveisbretas.cloud -d www.imoveisbretas.cloud -d api.imoveisbretas.cloud"
