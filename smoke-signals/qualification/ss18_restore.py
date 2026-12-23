"""Destructive recovery rehearsal ONLY in the named disposable CI container."""
import hashlib, json, os, pathlib, re, subprocess, sys, time
if os.environ.get("SS18_DISPOSABLE_DB") != "1": raise SystemExit("disposable CI database required")
container=os.environ["SS18_POSTGRES_CONTAINER"]
if not re.fullmatch(r"[0-9a-f]{12,64}",container): raise SystemExit("invalid container")
info=json.loads(subprocess.check_output(["docker","inspect",container]))[0]
if info["Config"]["Image"]!="postgres:16" or "POSTGRES_DB=account420_test" not in info["Config"]["Env"]:
    raise SystemExit("unexpected disposable container")
out=pathlib.Path(os.environ["SS18_RECOVERY_EVIDENCE"]);out.mkdir(parents=True,exist_ok=True)
def docker(*args,stdin=None):
    return subprocess.check_output(["docker","exec","-i",container,*args],input=stdin)
def sql(query,db="account420_test"):
    return docker("psql","-X","-v","ON_ERROR_STOP=1","-U","account420_test","-d",db,"-At","-c",query).decode().splitlines()
def fingerprint():
    result={}
    tables=sql("SELECT schemaname||'.'||tablename FROM pg_tables WHERE schemaname IN ('smoke_signals','app420_sso','account420') ORDER BY 1")
    assert tables and any(x=="smoke_signals.publications" for x in tables)
    for table in tables:
        assert re.fullmatch(r"[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*",table),table
        rows=sql("SELECT encode(sha256(convert_to(to_jsonb(t)::text,'UTF8')),'hex') FROM "+table+" t ORDER BY 1")
        assert all(re.fullmatch(r"[0-9a-f]{64}",h) for h in rows)
        result[table]={"rows":len(rows),"sha256":hashlib.sha256(("\n".join(rows)+"\n").encode()).hexdigest()}
    for seq in sql("SELECT schemaname||'.'||sequencename FROM pg_sequences WHERE schemaname IN ('smoke_signals','app420_sso','account420') ORDER BY 1"):
        assert re.fullmatch(r"[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*",seq)
        result[seq]={"sequence":sql("SELECT last_value||':'||is_called FROM "+seq)[0]}
    return result
def write(name,data):
    (out/name).write_text(json.dumps(data,sort_keys=True,indent=2)+"\n")
phase=sys.argv[1]
if phase=="backup":
    before=fingerprint();write("before.json",before)
    raw=docker("pg_dump","-Fc","--no-owner","-U","account420_test","-d","account420_test")
    (out/"fixture.dump").write_bytes(raw)
    write("backup.json",{"sha256":hashlib.sha256(raw).hexdigest(),"bytes":len(raw),"tables_and_sequences":len(before)})
    started=time.monotonic();subprocess.check_call(["docker","restart",container],stdout=subprocess.DEVNULL)
    for _ in range(60):
        try:
            if sql("SELECT 1")==["1"]:break
        except subprocess.CalledProcessError: pass
        time.sleep(1)
    else:raise SystemExit("database restart failed")
    assert fingerprint()==before,"cold restart altered committed state"
    write("cold-restart.json",{"verified":True,"seconds":round(time.monotonic()-started,3)})
elif phase=="restore":
    before=json.loads((out/"before.json").read_text());raw=(out/"fixture.dump").read_bytes()
    assert hashlib.sha256(raw).hexdigest()==json.loads((out/"backup.json").read_text())["sha256"]
    # Original database retained, never overwritten or deleted. Restore into
    # a new database in this isolated container; test DSN keeps its name.
    started=time.monotonic()
    sql("ALTER DATABASE account420_test RENAME TO account420_original","postgres")
    sql("CREATE DATABASE account420_test","postgres")
    docker("pg_restore","--exit-on-error","--no-owner","-U","account420_test","-d","account420_test",stdin=raw)
    after=fingerprint();write("restored.json",after)
    assert before==after,"restored data or sequence fingerprint mismatch"
    write("restore.json",{"verified":True,"seconds":round(time.monotonic()-started,3),"tables_and_sequences":len(after)})
else:raise SystemExit("expected backup or restore")
