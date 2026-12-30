"""Bounded connection ownership; SQL is static and parameters never interpolated."""
from contextlib import contextmanager
import sqlite3
import threading
from collections import deque
from doobtube.integrations.budget import remaining

class DBError(RuntimeError): pass

class Result:
    def __init__(self, cursor):
        self.rowcount=cursor.rowcount
        self.rows=deque(cursor.fetchall() if cursor.description else [])
        cursor.close()
    def fetchone(self): return self.rows.popleft() if self.rows else None
    def fetchall(self): return list(self)
    def __iter__(self):
        while self.rows: yield self.rows.popleft()

class Database:
    def __init__(self,path,*,dsn=None,pool_size=8):
        if not 1<=pool_size<=32: raise ValueError("bounded pool required")
        self.postgres=dsn is not None
        self.dsn=dsn;self.local=threading.local();self.lock=threading.RLock()
        self.slots=threading.BoundedSemaphore(pool_size)
        self.idle=[];self.closed=False
        if not self.postgres:
            self.conn=sqlite3.connect(path,check_same_thread=False,isolation_level=None,timeout=5)
            self.conn.row_factory=sqlite3.Row
            self.conn.execute("PRAGMA foreign_keys=ON")
            self.conn.execute("PRAGMA journal_mode=WAL")
            self.conn.execute("PRAGMA busy_timeout=5000")
        else:
            import psycopg
            self.driver=psycopg

    def _new(self):
        from psycopg.rows import dict_row
        c=self.driver.connect(self.dsn,autocommit=True,row_factory=dict_row,connect_timeout=5,
            options="-c search_path=doobtube,pg_catalog -c statement_timeout=5000 -c lock_timeout=4000 -c idle_in_transaction_session_timeout=15000")
        return c

    @contextmanager
    def connection(self):
        if self.closed: raise DBError("database closed")
        if not self.postgres:
            if not self.lock.acquire(timeout=remaining(5)):raise DBError("database busy")
            try:yield self.conn
            finally:self.lock.release()
            return
        if not self.slots.acquire(timeout=remaining(5)):raise DBError("database pool exhausted")
        c=None
        try:
            with self.lock:
                while self.idle and c is None:
                    candidate=self.idle.pop()
                    if not candidate.closed:c=candidate
            if c is None:c=self._new()
            yield c
        finally:
            if c is not None:
                with self.lock:
                    if self.closed or c.closed:c.close()
                    else:self.idle.append(c)
            self.slots.release()

    def execute(self,sql,params=()):
        if self.postgres:sql=sql.replace("?","%s")
        active=getattr(self.local,"conn",None)
        try:
            if active is not None:return Result(active.execute(sql,params))
            with self.connection() as c:return Result(c.execute(sql,params))
        except Exception as exc:
            if self.postgres and isinstance(exc,(self.driver.OperationalError,self.driver.InterfaceError)):raise DBError('database connection unavailable') from None
            if not self.postgres and isinstance(exc,sqlite3.OperationalError):raise DBError('database operation unavailable') from None
            raise

    @contextmanager
    def tx(self,*,snapshot=False):
        if getattr(self.local,"conn",None) is not None:
            # Nested operations join the outer transaction; no inner commits.
            yield self
            return
        with self.connection() as c:
            self.local.conn=c
            try:
                c.execute("BEGIN ISOLATION LEVEL REPEATABLE READ" if self.postgres and snapshot else "BEGIN" if self.postgres else "BEGIN IMMEDIATE").close()
                yield self
                c.execute("COMMIT").close()
            except BaseException:
                try:c.execute("ROLLBACK").close()
                except Exception:
                    if self.postgres:c.close()
                raise
            finally:self.local.conn=None

    def commit(self):
        # Legacy callers may call commit after an autocommitted operation.
        if getattr(self.local,"conn",None) is not None:raise DBError("explicit commit inside managed transaction")

    def close(self):
        with self.lock:
            self.closed=True
            if self.postgres:
                for c in self.idle:c.close()
                self.idle.clear()
            else:self.conn.close()
