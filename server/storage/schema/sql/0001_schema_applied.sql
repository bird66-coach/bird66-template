-- 0001: the runner's own bookkeeping, and nothing else (AD-8: one new migration chain
-- from 0001 on the existing hand-rolled runner). The runner creates this table itself
-- before it reads the chain, so applying this file changes nothing; it is here so the
-- chain states the whole schema, and TestTheFirstMigrationIsTheTrackingTable holds it
-- equal to schema.go's trackingTable. The scaffold's tables are added by later
-- migrations, against Appendix C. LINEAGE.md, beside this file, records the chain that
-- stood here before.
CREATE TABLE IF NOT EXISTS schema_applied (
	filename   text        PRIMARY KEY,
	checksum   text        NOT NULL,
	applied_at timestamptz NOT NULL DEFAULT now()
)
