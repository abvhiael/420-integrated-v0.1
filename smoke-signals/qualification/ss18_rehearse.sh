#!/usr/bin/env bash
# Disposable local qualification only; no operational service or network.
set -euo pipefail
umask 077
test "${SS18_DISPOSABLE_DB:-}" = 1
container="${SS18_POSTGRES_CONTAINER:?}"
[[ "$container" =~ ^[0-9a-f]{12,64}$ ]]
test "$(docker inspect --format '{{.Config.Image}}' "$container")" = postgres:16
d="${SS18_PACKAGE_EVIDENCE:?}"; mkdir -p "$d"
root="$RUNNER_TEMP/ss18-release-root"
tool="$PWD/smoke-signals/qualification/release.py"
previous_source=85881247c66c9875e166657af3cb8f159a7b79ba
export PYTHONDONTWRITEBYTECODE=1
git rev-parse HEAD > "$d/source.txt"
test "$(cat "$d/source.txt")" = "$GITHUB_SHA"
candidate_source="${SS18_CANDIDATE_SOURCE:-$GITHUB_SHA}"
[[ "$candidate_source" =~ ^[0-9a-f]{40}$ ]]
if [ -n "${SS18_PREBUILT_DIR:-}" ]; then
  for name in previous.tar.gz candidate.tar.gz previous-package.json candidate-package.json package-tests.txt; do
    cp "$SS18_PREBUILT_DIR/$name" "$d/$name"
  done
else
python3 smoke-signals/qualification/test_release.py > "$d/package-tests.txt" 2>&1
# Go VCS detection requires a real .git directory (a linked worktree uses a file).
git clone --shared --no-checkout "$PWD" "$RUNNER_TEMP/ss17-source"
git -C "$RUNNER_TEMP/ss17-source" checkout --detach "$previous_source"
python3 "$tool" build --source "$RUNNER_TEMP/ss17-source" --output "$d/previous.tar.gz" > "$d/previous-package.json"
python3 "$tool" build --source "$PWD" --output "$d/candidate.tar.gz" > "$d/candidate-package.json"
fi
old=$(python3 "$tool" install --root "$root" --package "$d/previous.tar.gz" --sha256 "$(sha256sum "$d/previous.tar.gz"|cut -d' ' -f1)")
new=$(python3 "$tool" install --root "$root" --package "$d/candidate.tar.gz" --sha256 "$(sha256sum "$d/candidate.tar.gz"|cut -d' ' -f1)")
test "$old" != "$new"
test "${old%%-*}" = "$previous_source"
test "${new%%-*}" = "$candidate_source"
cp "$root/releases/$new/release.json" "$d/candidate-manifest.json"
cp "$root/releases/$old/release.json" "$d/previous-manifest.json"
# Independently verify the installed current binary's embedded source/version.
"$root/releases/$new/bin/smoke-signals" version | tee "$d/version.txt"
grep -Fx "SmokeSignals $candidate_source go1.26.12" "$d/version.txt"
test -f "$root/releases/$new/operator/runtime_grants.sql"
# Enable verified TLS on the disposable PostgreSQL service only.
openssl req -x509 -newkey rsa:2048 -nodes -keyout "$RUNNER_TEMP/ss18-pg.key" -out "$RUNNER_TEMP/ss18-pg.crt" -days 2 -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' >/dev/null 2>&1
docker cp "$RUNNER_TEMP/ss18-pg.key" "$container:/var/lib/postgresql/data/server.key"
docker cp "$RUNNER_TEMP/ss18-pg.crt" "$container:/var/lib/postgresql/data/server.crt"
docker exec --user root "$container" chown postgres:postgres /var/lib/postgresql/data/server.key /var/lib/postgresql/data/server.crt
docker exec --user root "$container" chmod 600 /var/lib/postgresql/data/server.key
pg(){ docker exec -i "$container" psql -X -v ON_ERROR_STOP=1 -U account420_test -d account420_test "$@"; }
pg -c "ALTER SYSTEM SET ssl = 'on';"
pg -c "SELECT pg_reload_conf();"
export SS_OPERATOR_DATABASE_URL="postgres://account420_test:local_test_only@localhost:5432/account420_test?sslmode=verify-full&sslrootcert=$RUNNER_TEMP/ss18-pg.crt&connect_timeout=5"
export SS_DATABASE_URL="postgres://ss18_runtime:local_runtime_only@localhost:5432/account420_test?sslmode=verify-full&sslrootcert=$RUNNER_TEMP/ss18-pg.crt&connect_timeout=5"
export SS_MODE=restricted-acceptance SS_ORIGIN=https://smokesignals.420integrated.org
export SS_CLIENT_SECRET="$(python3 -c 'import base64,secrets;print(base64.urlsafe_b64encode(secrets.token_bytes(32)).decode().rstrip("="))')"
export SS_SESSION_KEY="$(python3 -c 'import base64,secrets;print(base64.urlsafe_b64encode(secrets.token_bytes(32)).decode().rstrip("="))')"
export SS_DIST="$root/current/dist"
# The previous release migrates first. The same operator-approved, least-
# privileged role survives the additive upgrade and actual rollback.
pg -c "CREATE ROLE ss18_runtime LOGIN PASSWORD 'local_runtime_only';"
python3 "$tool" activate --root "$root" --release "$old"
"$root/current/bin/smoke-signals" migrate
pg -v runtime_role=ss18_runtime < "$root/releases/$new/operator/runtime_grants.sql"
pg <<'SQL'
BEGIN;
INSERT INTO smoke_signals.profiles(subject,handle,display_name,public) VALUES('12345678-1234-4234-8234-123456789abc','ss18_release_fixture','SS18 fixture',true);
INSERT INTO smoke_signals.publications(id,author,depth,parts,audience,state,revision,published_at)
VALUES('87654321-4321-4321-8321-abcdef123456','12345678-1234-4234-8234-123456789abc',0,ARRAY['Durable rollback fixture #ss18'],'public','published',2,clock_timestamp());
INSERT INTO smoke_signals.publication_versions(publication_id,revision,parts,audience,state)
SELECT id,v,parts,audience,CASE WHEN v=1 THEN 'draft' ELSE 'published' END FROM smoke_signals.publications CROSS JOIN generate_series(1,2) v;
INSERT INTO smoke_signals.publication_commands(author,command_id,publication_id)
SELECT author,gen_random_uuid(),id FROM smoke_signals.publications CROSS JOIN generate_series(1,2);
WITH e AS (INSERT INTO smoke_signals.publication_events(publication_id,revision,kind) SELECT id,v,CASE WHEN v=1 THEN 'draft_created' ELSE 'published' END FROM smoke_signals.publications CROSS JOIN generate_series(1,2) v RETURNING sequence,revision) INSERT INTO smoke_signals.publication_outbox(sequence) SELECT sequence FROM e WHERE revision=2;
COMMIT;
SQL
pid=""
stop_service(){
  if [ -n "$pid" ]; then
    kill -TERM "$pid" 2>/dev/null || true
    # The old executable intentionally used default SIGTERM. The new one
    # must drain and exit successfully, checked in its selected phase.
    set +e; wait "$pid"; status=$?; set -e
    pid=""
    if [ "${phase:-}" = candidate ] || [ "${phase:-}" = forward ]; then test "$status" = 0; fi
  fi
}
trap 'stop_service' EXIT
check_service(){
  phase="$1"
  "$root/current/bin/smoke-signals" > "$d/$phase-service.txt" 2>&1 & pid=$!
  for i in $(seq 1 100); do
    if curl -fsS --max-time 3 -H 'Host: smokesignals.420integrated.org' -H 'X-Forwarded-Proto: https' http://127.0.0.1:10000/api/v1/feed/latest > "$d/$phase-feed.json"; then break; fi
    kill -0 "$pid" || { cat "$d/$phase-service.txt"; return 1; }
    sleep .2
  done
  python3 - "$d/$phase-feed.json" <<'PY'
import json,sys
v=json.load(open(sys.argv[1]));assert any(x["signal"]["id"]=="87654321-4321-4321-8321-abcdef123456" for x in v["items"])
PY
  curl -fsS --max-time 5 -H 'Host: smokesignals.420integrated.org' -H 'X-Forwarded-Proto: https' -D "$d/$phase-headers.txt" http://127.0.0.1:10000/ > "$RUNNER_TEMP/ss18-served-index.html"
  cmp "$RUNNER_TEMP/ss18-served-index.html" "$root/current/dist/index.html"
  grep -qi '^Content-Security-Policy:' "$d/$phase-headers.txt"
  test "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: untrusted.invalid' -H 'X-Forwarded-Proto: https' http://127.0.0.1:10000/api/v1/feed/latest)" = 403
  stop_service
  python3 "$tool" verify --root "$root" >> "$d/activation.txt"
}
check_service previous
python3 "$tool" activate --root "$root" --release "$new"
# Exercise actual interruption after migration has reached a later locked
# relation. The earlier new feed indexes must not survive the transaction.
pg -c "SET application_name='ss18_lock'; BEGIN; LOCK TABLE smoke_signals.rich_uploads IN ACCESS EXCLUSIVE MODE; SELECT pg_sleep(60); ROLLBACK;" > "$d/migration-lock.txt" 2>&1 & lockpid=$!
cleanup_lock(){ pg -At -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE application_name='ss18_lock'" >/dev/null || true; wait "$lockpid" 2>/dev/null || true; }
trap 'stop_service; cleanup_lock' EXIT
for i in $(seq 1 50); do
  test "$(pg -At -c "SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a USING(pid) WHERE a.application_name='ss18_lock' AND l.relation='smoke_signals.rich_uploads'::regclass AND l.granted AND l.mode='AccessExclusiveLock'")" = 1 && break
  sleep .1
done
test "$(pg -At -c "SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a USING(pid) WHERE a.application_name='ss18_lock' AND l.relation='smoke_signals.rich_uploads'::regclass AND l.granted AND l.mode='AccessExclusiveLock'")" = 1
SS_OPERATOR_DATABASE_URL="$SS_OPERATOR_DATABASE_URL&application_name=ss18_migrate" "$root/current/bin/smoke-signals" migrate > "$d/interrupted-migration.txt" 2>&1 & migrationpid=$!
blocked=0
for i in $(seq 1 100); do
  if test "$(pg -At -c "SELECT count(*) FROM pg_stat_activity WHERE application_name='ss18_migrate' AND wait_event_type='Lock'")" = 1; then blocked=1; break; fi
  kill -0 "$migrationpid" || break
  sleep .1
done
test "$blocked" = 1
kill -TERM "$migrationpid"
set +e; wait "$migrationpid"; interrupted_status=$?; set -e
test "$interrupted_status" != 0
cleanup_lock
trap 'stop_service' EXIT
test "$(pg -At -c "SELECT count(*) FROM pg_indexes WHERE schemaname='smoke_signals' AND indexname IN ('ss_feed_search_trgm','ss_feed_tags_gin','ss_publication_author_created')")" = 0
printf '%s\n' 'Interrupted migration rolled back all new indexes' >> "$d/interrupted-migration.txt"
"$root/current/bin/smoke-signals" migrate
pg -v runtime_role=ss18_runtime < "$root/current/operator/runtime_grants.sql"
pg -At -c "SELECT count(*) FROM pg_indexes WHERE schemaname='smoke_signals' AND indexname IN ('ss_feed_search_trgm','ss_feed_tags_gin','ss_publication_author_created')" | grep -Fx 3
check_service candidate
python3 "$tool" rollback --root "$root"
test "$(python3 "$tool" verify --root "$root")" = "$old"
check_service rollback
python3 "$tool" activate --root "$root" --release "$new"
test "$(python3 "$tool" verify --root "$root")" = "$new"
check_service forward
python3 - "$d" "$old" "$new" <<'PY'
import json,pathlib,sys
root=pathlib.Path(sys.argv[1])
(root/"rollback.json").write_text(json.dumps({"previous":sys.argv[2],"candidate":sys.argv[3],"actual_service_processes":4,"verified_tls":True,"migration":"interrupted_transaction_rolled_back_then_additive_upgrade","rollback":True,"forward_recovery":True,"durable_publication":True,"graceful_candidate_shutdown":True},indent=2)+"\n")
PY
