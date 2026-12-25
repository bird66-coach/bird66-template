-- 0012: a host link is held as sign-in writes it, and a sealed key is retired (Story 4.4;
-- FR-50, D-1, D-11, AD-10, AD-17, AD-20, AD-26). 0002 made host_link and the retirement
-- columns bare and left their vocabulary to the first writer.
--
-- An issuer is the address a provider or a host platform signs under: printable ASCII with no
-- space, at most 512 bytes. The identifier it gives a person is its own to choose, at most 255
-- bytes, as OpenID Connect has it. A PostgreSQL pattern repeats at most 255 times, so
-- octet_length holds the longer bound.
--
-- A link belongs to a member who is there, as a passkey does in 0011, and there is no cascade:
-- whoever deletes a member deletes the links first, in one transaction.
--
-- An applied migration is never edited. This file names no role and no schema.

-- The definer function below keeps the schema first and pg_temp last, as 0003's do. The
-- setting ends with this file's transaction.
SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);

ALTER TABLE host_link ADD CONSTRAINT host_link_host_issuer_bound
	CHECK (host_issuer ~ '^[!-~]+$' AND octet_length(host_issuer) BETWEEN 1 AND 512);
ALTER TABLE host_link ADD CONSTRAINT host_link_host_member_id_bound
	CHECK (octet_length(host_member_id) BETWEEN 1 AND 255);
ALTER TABLE host_link ADD CONSTRAINT host_link_member_id_fkey
	FOREIGN KEY (member_id) REFERENCES member (member_id);

-- A retirement is a date and a number, or neither. The date may lie ahead: until it comes the
-- key is still accepted.
ALTER TABLE sealed_key ADD CONSTRAINT sealed_key_retirement_whole
	CHECK ((retired_at IS NULL) = (retirement_seq IS NULL));

-- The next number of the one sequence every revocation takes (AD-26): one more than the
-- greatest of the four columns that hold one. It is no sequence object, which the schedule
-- does not have. The lock's key is declared in server/storage/lifetime/lifetime.go; it is
-- held until the caller's transaction ends, so the caller writes the number in the same
-- transaction and nobody else is given it. It hands back a number and no row.
CREATE FUNCTION next_revocation_seq() RETURNS bigint
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT SET lock_timeout = '5s'
AS $$
BEGIN
	-- A snapshot older than the lock misses the number before; only READ COMMITTED takes a
	-- new one for the read below.
	IF current_setting('transaction_isolation') <> 'read committed' THEN
		RAISE EXCEPTION 'a revocation is numbered only under READ COMMITTED'
			USING ERRCODE = '25000';
	END IF;

	PERFORM pg_advisory_xact_lock(8243124913753515377);

	RETURN 1 + greatest(
		(SELECT coalesce(max(tombstone_seq), 0) FROM deletion_tombstone),
		(SELECT coalesce(max(revocation_seq), 0) FROM setup_agent_token),
		(SELECT coalesce(max(retirement_seq), 0) FROM host_verification_key),
		(SELECT coalesce(max(retirement_seq), 0) FROM sealed_key));
END
$$;

REVOKE ALL ON FUNCTION next_revocation_seq() FROM PUBLIC;

-- A retirement is never undone, put later or given a lower number, and one that moves takes a
-- new number. The role that signs may write both columns, so the privilege alone would let it
-- bring back a key that has leaked. The rest of the row is not this trigger's: the migrator
-- seals it again when the instance's secret changes.
CREATE FUNCTION sealed_key_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF OLD.retired_at IS NULL THEN
		RETURN NEW;
	END IF;
	IF NEW.retired_at IS NULL OR NEW.retired_at > OLD.retired_at THEN
		RAISE EXCEPTION 'a key''s retirement is not undone or put later';
	END IF;
	IF (NEW.retired_at = OLD.retired_at AND NEW.retirement_seq = OLD.retirement_seq)
		OR NEW.retirement_seq > OLD.retirement_seq THEN
		RETURN NEW;
	END IF;
	RAISE EXCEPTION 'a key''s retirement takes a higher number';
END
$$;

CREATE TRIGGER guard BEFORE UPDATE ON sealed_key
	FOR EACH ROW EXECUTE FUNCTION sealed_key_guard();
ALTER TABLE sealed_key ENABLE ALWAYS TRIGGER guard;
