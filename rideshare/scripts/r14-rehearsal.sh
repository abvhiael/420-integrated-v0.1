#!/usr/bin/env bash
set -euo pipefail
: "${PG_SERVICE:?isolated PostgreSQL container required}"
: "${EXPECTED_SHA:?candidate required}"
: "${R14_BASELINE:?qualified previous release required}"
[[ "$EXPECTED_SHA" =~ ^[a-f0-9]{40}$ && "$R14_BASELINE" =~ ^[a-f0-9]{40}$ ]]
test "$(git rev-parse HEAD)" = "$EXPECTED_SHA"
root="$PWD"
evidence="$root/liftd-r14-evidence"
mkdir -p "$evidence"
tmp="$(mktemp -d)"
name="liftd-r14-$PPID"
candidate="liftd-r14-candidate:$PPID"
previous="liftd-r14-previous:$PPID"
cleanup(){
 docker rm -f "$name" >/dev/null 2>&1 || true
 docker start "$PG_SERVICE" >/dev/null 2>&1 || true
 sudo rm -f /run/secrets/liftd-migrator-config /run/secrets/liftd-db-ca
 sudo rm -rf "$tmp"
}
trap cleanup EXIT
printf '%s\n' "$EXPECTED_SHA" > "$evidence/commit.txt"
printf '%s\n' "$R14_BASELINE" > "$evidence/previous-commit.txt"
# All credentials below are freshly generated, disposable CI-only values.
runtime_pw="$(openssl rand -hex 24)"
migrator_pw="$(openssl rand -hex 24)"
export runtime_pw migrator_pw
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -keyout "$tmp/server.key" -out "$tmp/server.crt" -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost,DNS:postgres' >/dev/null 2>&1
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -keyout "$tmp/bad.key" -out "$tmp/bad.crt" -subj '/CN=untrusted' >/dev/null 2>&1
docker cp "$tmp/server.key" "$PG_SERVICE:/var/lib/postgresql/data/server.key"
docker cp "$tmp/server.crt" "$PG_SERVICE:/var/lib/postgresql/data/server.crt"
docker exec -u root "$PG_SERVICE" chown postgres:postgres /var/lib/postgresql/data/server.key /var/lib/postgresql/data/server.crt
docker exec -u root "$PG_SERVICE" chmod 600 /var/lib/postgresql/data/server.key
admin(){ docker exec -i "$PG_SERVICE" psql -X -U postgres -v ON_ERROR_STOP=1 "$@"; }
admin -d postgres -c "ALTER SYSTEM SET ssl = 'on'"
docker exec -u root "$PG_SERVICE" sh -c 'printf "local all all trust\nhostssl all all all scram-sha-256\nhostnossl all all all reject\n" > "$PGDATA/pg_hba.conf"'
docker restart "$PG_SERVICE" >/dev/null
waitdb(){ for _ in $(seq 1 40);do if docker exec "$PG_SERVICE" pg_isready -U postgres -d postgres >/dev/null 2>&1;then return;fi;sleep 1;done;return 1; }
waitdb
admin -d postgres -v runtime="$runtime_pw" -v migrator="$migrator_pw" <<'SQL'
CREATE ROLE liftd_runtime LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'runtime';
CREATE ROLE liftd_migrator LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'migrator';
CREATE DATABASE liftd_qualification OWNER liftd_migrator;
REVOKE ALL ON DATABASE liftd_qualification FROM PUBLIC;
GRANT CONNECT ON DATABASE liftd_qualification TO liftd_runtime;
SQL
printf '127.0.0.1 wronghost.liftd.invalid\n' | sudo tee -a /etc/hosts >/dev/null
sudo install -d -m 0755 /run/secrets
sudo install -m 0400 -o "$(id -u)" -g "$(id -g)" "$tmp/server.crt" /run/secrets/liftd-db-ca
export LIFTD_DB_CA_SHA256="$(sha256sum "$tmp/server.crt"|cut -d' ' -f1)"
export LIFTD_RELEASE_SHA="$EXPECTED_SHA"
export LIFTD_MIGRATOR_CONFIG_FILE=/run/secrets/liftd-migrator-config
export R14_FIXTURE_CA="$tmp/server.crt" R14_FIXTURE_BAD_CA="$tmp/bad.crt"
export R14_FIXTURE_RUNTIME_URL="postgres://liftd_runtime:$runtime_pw@localhost:5432/liftd_qualification?sslmode=verify-full"
export R14_FIXTURE_MIGRATOR_URL="postgres://liftd_migrator:$migrator_pw@localhost:5432/liftd_qualification?sslmode=verify-full"
provision(){
 local db="$1"
 DB="$db" python3 - <<'PY' > "$tmp/migrator.json"
import json,os
db=os.environ['DB']
print(json.dumps(dict(environment='testnet',database=db,releaseSha=os.environ['EXPECTED_SHA'],databaseUrl='postgres://liftd_migrator:'+os.environ['migrator_pw']+'@localhost:5432/'+db+'?sslmode=verify-full')))
PY
 sudo install -m 0400 -o "$(id -u)" -g "$(id -g)" "$tmp/migrator.json" /run/secrets/liftd-migrator-config
 export LIFTD_MIGRATOR_SHA256="$(sha256sum "$tmp/migrator.json"|cut -d' ' -f1)"
 node rideshare/scripts/r14-provision.mjs
}
provision liftd_qualification | tee "$evidence/provisioning.txt"
node --test rideshare/test/r14-managed-config.test.mjs rideshare/test/postgres/r14-deployment-policy.test.mjs | tee "$evidence/affected-tests.tap"
# Reuse the actual dispatch scheduler qualification without running the entire R02 suite.
node --test --test-name-pattern='dispatch expiry scheduling' rideshare/test/application-runtime.test.mjs | tee "$evidence/scheduler.tap"
# Reproducible source packages, independent of working directory bytes.
python3 rideshare/scripts/r14-package.py package "$EXPECTED_SHA" "$evidence/packages"
python3 rideshare/scripts/r14-package.py package "$EXPECTED_SHA" "$tmp/repeat"
cmp "$evidence/packages/backend.tar.gz" "$tmp/repeat/backend.tar.gz"
cmp "$evidence/packages/web.tar.gz" "$tmp/repeat/web.tar.gz"
cmp "$evidence/packages/release.json" "$tmp/repeat/release.json"
mkdir "$tmp/backend" "$tmp/previous"
tar -xzf "$evidence/packages/backend.tar.gz" -C "$tmp/backend"
git archive "$R14_BASELINE" rideshare/Dockerfile rideshare/Dockerfile.dockerignore rideshare/package.json rideshare/package-lock.json rideshare/src rideshare/migrations rideshare/scripts/start-admitted-runtime.mjs rideshare/scripts/probe-admitted-runtime.mjs wallet/web/package.json wallet/web/core/keccak.js | tar -x -C "$tmp/previous"
docker pull node:22-bookworm-slim >/dev/null
base="$(docker image inspect node:22-bookworm-slim --format '{{index .RepoDigests 0}}')"
[[ "$base" =~ @sha256:[a-f0-9]{64}$ ]]
printf '%s\n' "$base" > "$evidence/node-base.txt"
docker build --build-arg NODE_IMAGE="$base" -f "$tmp/backend/rideshare/Dockerfile.r14" -t "$candidate" "$tmp/backend"
# Preserve previous source bytes; normalize only its previously mutable base
# reference for the isolated rollback rehearsal, using the identical base.
sed -i "s|FROM node:22-bookworm-slim|FROM $base|g" "$tmp/previous/rideshare/Dockerfile"
docker build -f "$tmp/previous/rideshare/Dockerfile" -t "$previous" "$tmp/previous"
cid="$(docker image inspect "$candidate" --format '{{.Id}}')"
pid="$(docker image inspect "$previous" --format '{{.Id}}')"
[[ "$cid" =~ ^sha256:[a-f0-9]{64}$ && "$pid" =~ ^sha256:[a-f0-9]{64}$ && "$cid" != "$pid" ]]
printf 'candidate %s\nprevious %s\n' "$cid" "$pid" > "$evidence/image-identities.txt"
test "$(docker inspect "$cid" --format '{{.Config.User}}')" = node
if docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges "$cid" >"$evidence/unadmitted.txt" 2>&1;then exit 1;fi
grep -q R14_STARTUP_DENIED "$evidence/unadmitted.txt"
network="$(docker inspect "$PG_SERVICE" --format '{{range $name,$v := .NetworkSettings.Networks}}{{$name}}{{end}}')"
test -n "$network"
makeconfig(){
 RELEASE="$1" DB="$2" python3 - <<'PY' > "$tmp/config.json"
import json,os
print(json.dumps(dict(environment='testnet',publicOrigin='https://liftd.invalid/',databaseUrl='postgres://liftd_runtime:'+os.environ['runtime_pw']+'@postgres:5432/'+os.environ['DB']+'?sslmode=verify-full',databaseRole='liftd_runtime',tlsMode='trusted-terminator',secretProvider='managed',identityKeyDigest='a'*64,sessionKeyDigest='b'*64,locationKeyDigest='c'*64,releaseSha=os.environ['RELEASE'],enableDispatch=False,enablePayments=False,enablePassengerTraffic=False,limits=dict(requestBytes=1024,timeoutMs=3000))))
PY
 sudo install -m 0400 -o 1000 -g 1000 "$tmp/config.json" "$tmp/container-config"
 sudo install -m 0400 -o 1000 -g 1000 "$tmp/server.crt" "$tmp/container-ca"
 config_digest="$(sha256sum "$tmp/config.json"|cut -d' ' -f1)"
}
run_candidate(){
 local pin="$1"
 docker run -d --name "$name" --network "$network" --read-only --cap-drop ALL --security-opt no-new-privileges --pids-limit 128 --memory 512m \
  --mount "type=bind,src=$tmp/container-config,dst=/run/secrets/liftd-runtime-config,readonly" \
  --mount "type=bind,src=$tmp/container-ca,dst=/run/secrets/liftd-db-ca,readonly" \
  -e LIFTD_DEPLOY_CONFIG_FILE=/run/secrets/liftd-runtime-config -e LIFTD_RELEASE_SHA="$EXPECTED_SHA" \
  -e LIFTD_CONFIG_SHA256="$pin" -e LIFTD_DB_CA_SHA256="$LIFTD_DB_CA_SHA256" "$cid" node rideshare/scripts/r14-entrypoint.mjs --readiness-only >/dev/null
}
run_previous(){
 docker run -d --name "$name" --network "$network" --read-only --cap-drop ALL --security-opt no-new-privileges --pids-limit 128 --memory 512m \
  --mount "type=bind,src=$tmp/container-config,dst=/run/secrets/liftd-runtime-config,readonly" \
  --mount "type=bind,src=$tmp/container-ca,dst=/run/secrets/liftd-db-ca,readonly" \
  -e LIFTD_RUNTIME_CONFIG_FILE=/run/secrets/liftd-runtime-config -e NODE_EXTRA_CA_CERTS=/run/secrets/liftd-db-ca \
  "$pid" node rideshare/scripts/start-admitted-runtime.mjs >/dev/null
}
ready(){
 local release="$1"
 for _ in $(seq 1 30);do
  if docker exec "$name" node --input-type=module -e 'import assert from "node:assert/strict";const r=await fetch("http://127.0.0.1:8080/internal/ready",{signal:AbortSignal.timeout(5000)});assert.equal(r.status,200);assert.deepEqual(await r.json(),{ready:true,releaseSha:process.argv[1]});assert.equal((await fetch("http://127.0.0.1:8080/v1/rideshare/trips")).status,404);assert.equal((await fetch("http://127.0.0.1:8080/internal/live")).status,200)' "$release" >/dev/null 2>&1;then return;fi
  if [[ "$(docker inspect "$name" --format '{{.State.Running}}')" != true ]];then docker logs "$name";return 1;fi
  sleep 1
 done
 return 1
}
makeconfig "$EXPECTED_SHA" liftd_qualification
printf '%s\n' "$config_digest" > "$evidence/fixture-config-sha256.txt"
run_candidate "$config_digest"
ready "$EXPECTED_SHA"
# Database outage: process liveness remains, readiness fails closed.
docker stop "$PG_SERVICE" >/dev/null
docker exec "$name" node --input-type=module -e 'import assert from "node:assert/strict";assert.equal((await fetch("http://127.0.0.1:8080/internal/live")).status,200);const r=await fetch("http://127.0.0.1:8080/internal/ready",{signal:AbortSignal.timeout(12000)});assert.equal(r.status,503);assert.deepEqual(await r.json(),{ready:false})'
docker start "$PG_SERVICE" >/dev/null
waitdb
ready "$EXPECTED_SHA"
docker restart "$name" >/dev/null
ready "$EXPECTED_SHA"
docker rm -f "$name" >/dev/null
printf 'REAL_DATABASE_OUTAGE_AND_RESTART_PASS\n' > "$evidence/readiness-restart.txt"
# Actual backup and restore into a different database with fresh grants.
docker exec "$PG_SERVICE" pg_dump -U postgres -Fc --no-owner --no-acl -d liftd_qualification > "$tmp/backup.dump"
test -s "$tmp/backup.dump"
sha256sum "$tmp/backup.dump" | cut -d' ' -f1 > "$evidence/fixture-backup-sha256.txt"
admin -d postgres <<'SQL'
CREATE DATABASE liftd_restore_qualification OWNER liftd_migrator;
REVOKE ALL ON DATABASE liftd_restore_qualification FROM PUBLIC;
GRANT CONNECT ON DATABASE liftd_restore_qualification TO liftd_runtime;
SQL
docker exec -i "$PG_SERVICE" pg_restore -U postgres --role=liftd_migrator --no-owner --no-acl --exit-on-error -d liftd_restore_qualification < "$tmp/backup.dump"
provision liftd_restore_qualification | tee "$evidence/restored-provisioning.txt"
R14_RESTORE_URL="postgres://liftd_runtime:$runtime_pw@localhost:5432/liftd_restore_qualification?sslmode=verify-full" node --input-type=module <<'JS'
import assert from 'node:assert/strict';import {readFileSync} from 'node:fs';
import {createDatabasePool} from './rideshare/src/postgres-store.mjs';
import {strictDatabaseOptions} from './rideshare/src/r14-managed-config.mjs';
import {verifyRuntimePolicy} from './rideshare/src/r14-database-policy.mjs';
const p=createDatabasePool(strictDatabaseOptions(process.env.R14_RESTORE_URL,'liftd_runtime',readFileSync(process.env.R14_FIXTURE_CA,'utf8')));
try{
 assert.equal((await verifyRuntimePolicy(p,'liftd_restore_qualification')).appliedMigrations,22);
 assert.equal((await p.query("SELECT subject_id FROM liftd.recovery_jobs WHERE job_id='r14_backup'")).rows[0].subject_id,'r14_driver');
 const row=(await p.query("SELECT online,revision FROM liftd.driver_availability WHERE driver_id='r14_driver'")).rows[0];
 assert.equal(row.online,false);assert.equal(Number(row.revision),2);
}finally{await p.end()}
JS
makeconfig "$EXPECTED_SHA" liftd_restore_qualification
run_candidate "$config_digest";ready "$EXPECTED_SHA";docker rm -f "$name" >/dev/null
printf 'REAL_BACKUP_RESTORE_MIGRATIONS_GRANTS_AND_READINESS_PASS\n' > "$evidence/backup-restore.txt"
# An independently wrong config digest must fail before application admission.
makeconfig "$EXPECTED_SHA" liftd_qualification
run_candidate "$(printf 'f%.0s' {1..64})"
for _ in $(seq 1 20);do [[ "$(docker inspect "$name" --format '{{.State.Running}}')" == false ]] && break;sleep 1;done
test "$(docker inspect "$name" --format '{{.State.ExitCode}}')" = 1
docker logs "$name" 2>&1 | grep -q R14_STARTUP_DENIED
docker rm "$name" >/dev/null
# Roll back to the actual prior R13 backend image, never reverse migrations.
makeconfig "$R14_BASELINE" liftd_qualification
run_previous;ready "$R14_BASELINE";docker rm -f "$name" >/dev/null
makeconfig "$EXPECTED_SHA" liftd_qualification
run_candidate "$config_digest";ready "$EXPECTED_SHA";docker rm -f "$name" >/dev/null
printf 'REAL_PRIOR_BACKEND_ROLLBACK_AND_CANDIDATE_RESTART_PASS\n' > "$evidence/rollback.txt"
docker save "$candidate" | gzip -n > "$root/liftd-r14-image.tar.gz"
sha256sum "$root/liftd-r14-image.tar.gz" | cut -d' ' -f1 > "$evidence/image-archive-sha256.txt"
printf 'R14_LOCAL_REHEARSAL_PASS; NO_EXTERNAL_ADMISSION\n' > "$evidence/result.txt"
(cd "$evidence"; find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS;sha256sum -c SHA256SUMS)
