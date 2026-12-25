# HSM-R12 local recovery runbook
Single service process per persistent SQLite database. The service and offline maintenance CLI acquire a canonical-path SQLite writer lock; raw SQLite access is reserved for controlled offline administration. Multi-instance, shared/network filesystem and live cloud backups are unqualified.

Stop Commerce before maintenance. Use a private local directory and a separately protected key store. Set COMMERCE_DB_FILE to an existing database. Commands from commerce/:
- node src/recovery-cli.mjs backup /private/new-backup.sqlite
- node src/recovery-cli.mjs restore /private/new-restored.sqlite (set COMMERCE_DB_FILE to the backup)
- node src/recovery-cli.mjs rotate-key (provide COMMERCE_DELIVERY_KEY_HEX and COMMERCE_NEW_DELIVERY_KEY_HEX through a protected environment)
- node src/recovery-cli.mjs purge

Backup/restore never overwrites existing files and validates SQLite integrity and foreign keys. Switch the service to the new restored file only after verification and explicit approval. Preserve the old database until rollback is no longer needed. Keep keys outside snapshots, retire old snapshots according to their retention obligations and purge expired data before restored service starts. Key rotation is transactional; after successful rotation install the new key before restart. Keep the old key securely available for any retained pre-rotation backup. Wrong keys fail closed while encrypted records exist. A database containing no delivery records cannot prove the identity of a prior key.

Private delivery rows and expired nonces are removed by the retention pass independently of Indexer synchronization. SQLite secure_delete is not a guarantee of deletion from prior snapshots, storage-level copies or WAL history; apply volume protection and backup retention separately. Outbox delivery is at-least-once, with a stable sink idempotency key; it is not a claim of exactly-once remote delivery.
