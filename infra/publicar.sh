#!/usr/bin/env bash
# Publishes this module on Google Cloud: Cloud Run for the server, one Cloud SQL instance (PostgreSQL 18)
# shared by all your modules, each with its own database and user, and Secret Manager for passwords.
# The same file works in every module: it takes the name from the id in sale.module.json.
#   infra/publicar.sh           build, migrate and deploy; the first run creates what is missing
#   infra/publicar.sh secreto   store the secret SALE answered to make registro, and restart
#   infra/publicar.sh llave     store the Anthropic API key the module answers with, and restart
# Needs gcloud (signed in with `gcloud auth login`), Docker and infra/produccion.env.
set -euo pipefail
# Git Bash on Windows rewrites /server into a Windows path before gcloud sees it; gcloud itself still needs the rewriting.
export MSYS2_ARG_CONV_EXCL="/server"
cd "$(dirname "$0")/.."

[ -f infra/produccion.env ] || { echo "Falta infra/produccion.env: copia infra/produccion.env.example y llénalo." >&2; exit 1; }
# shellcheck source=/dev/null
. infra/produccion.env
: "${PROYECTO:?en infra/produccion.env}" "${SALE_CORE_URL:?}" "${SALE_ORIGIN:?}" "${SALE_COBROS_ORIGIN:?}" "${SALE_NEGOCIO_ORIGIN:?}"
region=${REGION:-us-central1}
instance=${INSTANCIA:-modulos}
name=$(sed -n 's/^ *"id": *"\([a-z]*\)".*/\1/p' sale.module.json | head -1)
[ -n "$name" ] || { echo "No encontré el id en sale.module.json." >&2; exit 1; }
account="$name-run@$PROYECTO.iam.gserviceaccount.com"
g() { gcloud "$@" --project "$PROYECTO" --quiet; }
exists() { g "$@" >/dev/null 2>&1; }

if [ "${1:-}" = secreto ]; then
  # Read hidden so the secret never lands in the terminal history or on screen.
  read -rsp "Secreto que te contestó make registro para $name: " secret && echo
  [[ $secret == whsec_* ]] || { echo "El secreto empieza con whsec_." >&2; exit 1; }
  printf %s "$secret" | g secrets versions add "$name-sale-secret" --data-file=- >/dev/null
  # A new revision reads the latest version of the secret.
  g run services update "$name" --region "$region" --update-env-vars "SECRETO_CAMBIADO=$(date +%s)" >/dev/null
  echo "Listo: $name ya usa el secreto de SALE."
  exit 0
fi

if [ "${1:-}" = llave ]; then
  exists iam service-accounts describe "$account" || { echo "Corre make publicar primero." >&2; exit 1; }
  read -rsp "Llave de la API de Anthropic para $name: " key && echo
  [[ $key == sk-ant-* ]] || { echo "La llave empieza con sk-ant-." >&2; exit 1; }
  if exists secrets describe "$name-anthropic-key"; then
    printf %s "$key" | g secrets versions add "$name-anthropic-key" --data-file=- >/dev/null
  else
    printf %s "$key" | g secrets create "$name-anthropic-key" --data-file=- >/dev/null
  fi
  g secrets add-iam-policy-binding "$name-anthropic-key" --member "serviceAccount:$account" \
    --role roles/secretmanager.secretAccessor >/dev/null
  g run services update "$name" --region "$region" \
    --update-secrets "ANTHROPIC_API_KEY=$name-anthropic-key:latest" >/dev/null
  echo "Listo: $name ya contesta preguntas con tu llave."
  exit 0
fi

echo "1/6 Servicios de Google Cloud"
g services enable run.googleapis.com sqladmin.googleapis.com artifactregistry.googleapis.com \
  secretmanager.googleapis.com iam.googleapis.com >/dev/null

echo "2/6 Base compartida '$instance' (solo la primera vez: tarda unos 10 minutos)"
if ! exists sql instances describe "$instance"; then
  # 1.7 GB of memory: room for the connections of about 20 modules. Daily backups, kept 7 days.
  g sql instances create "$instance" --database-version POSTGRES_18 --edition enterprise --tier "${NIVEL:-db-g1-small}" \
    --region "$region" --storage-size 10 --storage-auto-increase --backup-start-time 09:00 \
    --retained-backups-count 7 --deletion-protection --ssl-mode ENCRYPTED_ONLY >/dev/null
fi
connection=$(g sql instances describe "$instance" --format 'value(connectionName)')
# The postgres user creates each module's user; only the access job below can read its password.
admin="$instance-admin@$PROYECTO.iam.gserviceaccount.com"
if ! exists secrets describe "$instance-admin-password"; then
  password=$(openssl rand -hex 24)
  g sql users set-password postgres --instance "$instance" --password "$password" >/dev/null
  printf %s "$password" | g secrets create "$instance-admin-password" --data-file=- >/dev/null
fi
if ! exists iam service-accounts describe "$admin"; then
  g iam service-accounts create "$instance-admin" --display-name "Usuarios de la base $instance" >/dev/null
fi
g projects add-iam-policy-binding "$PROYECTO" --member "serviceAccount:$admin" \
  --role roles/cloudsql.client --condition None >/dev/null
g secrets add-iam-policy-binding "$instance-admin-password" --member "serviceAccount:$admin" \
  --role roles/secretmanager.secretAccessor >/dev/null

echo "3/6 Base, usuario y secretos de $name"
if ! exists sql databases describe "$name" --instance "$instance"; then
  g sql databases create "$name" --instance "$instance" >/dev/null
fi
if ! exists secrets describe "$name-database-url"; then
  password=$(openssl rand -hex 24)
  printf %s "$password" | g secrets create "$name-database-password" --data-file=- >/dev/null
  # Few connections per server, so the shared instance never runs out of them.
  printf %s "postgres://$name:$password@/$name?host=/cloudsql/$connection&pool_max_conns=3" |
    g secrets create "$name-database-url" --data-file=- >/dev/null
fi
g secrets add-iam-policy-binding "$name-database-password" --member "serviceAccount:$admin" \
  --role roles/secretmanager.secretAccessor >/dev/null
# Users made by Google share an admin role that reaches every database; this one is made with SQL,
# owns only its tables and can connect only to its own database. Safe to run again.
access='psql "host=/cloudsql/$CONNECTION dbname=postgres user=postgres" -v ON_ERROR_STOP=1 -q -v name="$NAME" -v pw="$MODULE_PASSWORD" <<SQL
SELECT format('"'"'CREATE ROLE %I LOGIN'"'"', :'"'"'name'"'"') WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'"'"'name'"'"') \\gexec
ALTER ROLE :"name" WITH LOGIN NOCREATEDB NOCREATEROLE PASSWORD :'"'"'pw'"'"';
REVOKE ALL ON DATABASE :"name" FROM PUBLIC;
GRANT CONNECT, TEMPORARY ON DATABASE :"name" TO :"name";
\\c :"name"
GRANT USAGE, CREATE ON SCHEMA public TO :"name";
SQL'
g run jobs deploy "$name-acceso" --region "$region" --image docker.io/library/postgres:18-alpine \
  --service-account "$admin" --set-cloudsql-instances "$connection" --command sh --args "^@^-c@$access" \
  --set-env-vars "CONNECTION=$connection,NAME=$name" \
  --set-secrets "PGPASSWORD=$instance-admin-password:latest,MODULE_PASSWORD=$name-database-password:latest" >/dev/null
g run jobs execute "$name-acceso" --region "$region" --wait >/dev/null
if ! exists secrets describe "$name-sale-secret"; then
  # Provisional until make registro answers the real one: never the public one in dev/env.sh.
  printf %s "whsec_$(openssl rand -base64 32)" | g secrets create "$name-sale-secret" --data-file=- >/dev/null
fi
if ! exists iam service-accounts describe "$account"; then
  g iam service-accounts create "$name-run" --display-name "$name en Cloud Run" >/dev/null
fi
g projects add-iam-policy-binding "$PROYECTO" --member "serviceAccount:$account" \
  --role roles/cloudsql.client --condition None >/dev/null
# Each module reads only its own secrets.
for secret in "$name-database-url" "$name-sale-secret"; do
  g secrets add-iam-policy-binding "$secret" --member "serviceAccount:$account" \
    --role roles/secretmanager.secretAccessor >/dev/null
done

echo "4/6 Imagen"
images="$region-docker.pkg.dev/$PROYECTO/modulos"
if ! exists artifacts repositories describe modulos --location "$region"; then
  g artifacts repositories create modulos --repository-format docker --location "$region" >/dev/null
fi
tag=$(git rev-parse --short HEAD)
[ -z "$(git status --porcelain)" ] || tag="$tag-$(date +%H%M%S)"
image="$images/$name:$tag"
gcloud auth configure-docker "$region-docker.pkg.dev" --quiet >/dev/null 2>&1
docker buildx build --platform linux/amd64 --provenance=false --push -t "$image" .

echo "5/6 Migraciones"
# The tables change before the code that uses them arrives.
g run jobs deploy "$name-migrate" --region "$region" --image "$image" --command /server --args migrate \
  --service-account "$account" --set-cloudsql-instances "$connection" \
  --set-secrets "MODULE_DATABASE_URL=$name-database-url:latest" >/dev/null
g run jobs execute "$name-migrate" --region "$region" --wait >/dev/null

echo "6/6 Servidor"
secrets="MODULE_DATABASE_URL=$name-database-url:latest,SALE_MODULE_SECRET=$name-sale-secret:latest"
# Without the key the module runs, and its screen says it cannot answer yet: make llave adds it.
if exists secrets describe "$name-anthropic-key"; then
  secrets="$secrets,ANTHROPIC_API_KEY=$name-anthropic-key:latest"
fi
# It sleeps when nobody uses it and wakes in a second or two. One copy: the model works on the
# copy that took the question, and only gets CPU while the screen waits on that same copy.
g run deploy "$name" --region "$region" --image "$image" --service-account "$account" \
  --allow-unauthenticated --set-cloudsql-instances "$connection" --min-instances 0 --max-instances 1 \
  --set-env-vars "SALE_CORE_URL=$SALE_CORE_URL,SALE_ORIGIN=$SALE_ORIGIN,SALE_COBROS_ORIGIN=$SALE_COBROS_ORIGIN,SALE_NEGOCIO_ORIGIN=$SALE_NEGOCIO_ORIGIN" \
  --set-secrets "$secrets" >/dev/null

url=$(g run services describe "$name" --region "$region" --format 'value(status.url)')
echo
echo "$name está en $url"
curl -fsS "$url/ready" >/dev/null && echo "Contesta bien."
echo "Si es la primera vez: make registro SALE=$SALE_CORE_URL DIRECCION=$url, luego make secreto y make llave."
