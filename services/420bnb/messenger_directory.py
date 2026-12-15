"""Resolve current 420ID application associations; never grant signing authority."""
import os
from uuid import UUID
from messenger_chain import addr
from communication_transport import need

SQL = """
SELECT s.subject_id::text, w.wallet_address, w.kind
FROM account420.app_subjects s
JOIN account420.accounts a ON a.id=s.account_id
JOIN account420.wallet_links w ON w.account_id=a.id
WHERE s.app_id=%s AND s.subject_id=ANY(%s::uuid[])
  AND a.status='active' AND w.unlinked_at IS NULL AND w.chain_id=%s
"""

def resolve(connection, subjects, chain_id):
    """Resolve all participants in one database snapshot; fail closed on ambiguity."""
    subjects = tuple(subjects)
    need(len(subjects) > 0 and len(set(subjects)) == len(subjects))
    need(all(str(UUID(s)) == s for s in subjects))
    with connection.cursor() as cursor:
        cursor.execute(SQL, ("420bnb", list(subjects), chain_id))
        rows = cursor.fetchall()
    result = {}
    for subject, address, kind in rows:
        need(subject in subjects and subject not in result and kind == "contract")
        result[subject] = addr(address)
    need(set(result) == set(subjects) and len(set(result.values())) == len(subjects))
    return result

def participants(subjects, chain_id):
    import psycopg
    with psycopg.connect(os.environ["BNB_IDENTITY_READONLY_DSN"], connect_timeout=5) as conn:
        conn.read_only = True
        return resolve(conn, subjects, chain_id)
