-- 0003: the four logs are append-only and chained (AD-10, AD-11; CCR-21). Story 2.5.
--
-- Each log refuses UPDATE, DELETE and TRUNCATE by trigger, a row trigger and a statement
-- trigger, both ENABLE ALWAYS. Each carries one hash chain in insertion order, computed by
-- one owner-role SECURITY DEFINER BEFORE INSERT trigger under the log's transaction
-- advisory lock, so no inserting role reads the log. Writers append through one definer
-- function per log and hold no privilege on the log itself. verify_chain reads a log and
-- reports whether its chain is sound, never a row's content.
--
-- Every text column of a log carries one bound: a hash, an identifier, or a token until
-- its first writer narrows it to a closed list in a later migration (Ruling 1 A).
--
-- This file names no role and no schema. Grants are the migrator's, made in Go after the
-- chain. It creates no sequence, default, index, view, type, policy, comment or row.

-- The definer functions below keep the schema first and pg_temp last, so that a temporary
-- table cannot shadow a log. The setting ends with this file's transaction.
SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);

-- The bounds. A hash is 64 lowercase hex characters, an identifier 26 lowercase base32
-- characters (128 random bits, no padding), and a token at most 64 letters, digits and
-- _ . : - with no space and no @.

ALTER TABLE event_log
	ADD CONSTRAINT event_log_pseudonym_bound   CHECK (pseudonym   ~ '^[a-z2-7]{26}$'),
	ADD CONSTRAINT event_log_session_id_bound  CHECK (session_id  ~ '^[a-z2-7]{26}$'),
	ADD CONSTRAINT event_log_event_type_bound  CHECK (event_type  ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT event_log_modality_bound    CHECK (modality    ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT event_log_version_bound     CHECK (version     ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT event_log_prompt_hash_bound CHECK (prompt_hash ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT event_log_pack_hash_bound   CHECK (pack_hash   ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT event_log_prev_hash_bound   CHECK (prev_hash   ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT event_log_chain_hash_bound  CHECK (chain_hash  ~ '^[0-9a-f]{64}$');

ALTER TABLE safety_log
	ADD CONSTRAINT safety_log_pseudonym_bound        CHECK (pseudonym        ~ '^[a-z2-7]{26}$'),
	ADD CONSTRAINT safety_log_event_type_bound       CHECK (event_type       ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT safety_log_classifier_route_bound CHECK (classifier_route ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT safety_log_statement_id_bound     CHECK (statement_id     ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT safety_log_served_country_bound   CHECK (served_country   ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT safety_log_served_region_bound    CHECK (served_region    ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT safety_log_prev_hash_bound        CHECK (prev_hash        ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT safety_log_chain_hash_bound       CHECK (chain_hash       ~ '^[0-9a-f]{64}$');

ALTER TABLE suppression_log
	ADD CONSTRAINT suppression_log_pseudonym_bound      CHECK (pseudonym      ~ '^[a-z2-7]{26}$'),
	ADD CONSTRAINT suppression_log_filter_rule_id_bound CHECK (filter_rule_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT suppression_log_prev_hash_bound      CHECK (prev_hash      ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT suppression_log_chain_hash_bound     CHECK (chain_hash     ~ '^[0-9a-f]{64}$');

ALTER TABLE consent_record
	ADD CONSTRAINT consent_record_consent_pseudonym_bound CHECK (consent_pseudonym ~ '^[a-z2-7]{26}$'),
	ADD CONSTRAINT consent_record_consent_kind_bound      CHECK (consent_kind      ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT consent_record_version_bound           CHECK (version           ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'),
	ADD CONSTRAINT consent_record_prev_hash_bound         CHECK (prev_hash         ~ '^[0-9a-f]{64}$'),
	ADD CONSTRAINT consent_record_chain_hash_bound        CHECK (chain_hash        ~ '^[0-9a-f]{64}$');

-- A row's hash: the SHA-256 hex of the table's name, a newline, and the row's jsonb
-- without chain_hash and without NULL keys. The row holds chain_seq, prev_hash and
-- recorded_at, so the hash binds the row's place and its link to the row before. A jsonb
-- time renders in the session's TimeZone; the two callers below pin it to UTC, and any
-- other caller must set it first.
CREATE FUNCTION log_row_hash(p_table text, p_row jsonb) RETURNS text
LANGUAGE sql STABLE
RETURN encode(sha256(convert_to(p_table || E'\n' || jsonb_strip_nulls(p_row - 'chain_hash')::text, 'UTF8')), 'hex');

-- The chain trigger. Its one argument is the log's lock key, declared in
-- server/storage/lifetime/lifetime.go. It overwrites whatever the caller gave for the four
-- columns it sets.
CREATE FUNCTION log_chain() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT SET TimeZone = 'UTC'
AS $$
DECLARE
	last_seq  bigint;
	last_hash text;
BEGIN
	-- A snapshot older than the lock misses the row before; only READ COMMITTED takes a
	-- new one for the read below.
	IF current_setting('transaction_isolation') <> 'read committed' THEN
		RAISE EXCEPTION 'a log is appended to only under READ COMMITTED'
			USING ERRCODE = '25000';
	END IF;

	PERFORM pg_advisory_xact_lock(TG_ARGV[0]::bigint);

	EXECUTE format('SELECT chain_seq, chain_hash FROM %I.%I ORDER BY chain_seq DESC LIMIT 1',
		TG_TABLE_SCHEMA, TG_TABLE_NAME)
		INTO last_seq, last_hash;

	NEW.chain_seq   := coalesce(last_seq, 0) + 1;
	NEW.prev_hash   := coalesce(last_hash, repeat('0', 64));
	NEW.recorded_at := clock_timestamp();
	NEW.chain_hash  := log_row_hash(TG_TABLE_NAME, to_jsonb(NEW));
	RETURN NEW;
END
$$;

-- The refusal: a log is never changed or emptied.
CREATE FUNCTION log_refuse() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END
$$;

CREATE TRIGGER chain BEFORE INSERT ON event_log
	FOR EACH ROW EXECUTE FUNCTION log_chain('7163082312784377460');
CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON event_log
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON event_log
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE event_log ENABLE ALWAYS TRIGGER chain;
ALTER TABLE event_log ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE event_log ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER chain BEFORE INSERT ON safety_log
	FOR EACH ROW EXECUTE FUNCTION log_chain('7163082312785289574');
CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON safety_log
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON safety_log
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE safety_log ENABLE ALWAYS TRIGGER chain;
ALTER TABLE safety_log ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE safety_log ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER chain BEFORE INSERT ON suppression_log
	FOR EACH ROW EXECUTE FUNCTION log_chain('7163082312785294704');
CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON suppression_log
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON suppression_log
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE suppression_log ENABLE ALWAYS TRIGGER chain;
ALTER TABLE suppression_log ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE suppression_log ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER chain BEFORE INSERT ON consent_record
	FOR EACH ROW EXECUTE FUNCTION log_chain('7163082312784244590');
CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON consent_record
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON consent_record
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE consent_record ENABLE ALWAYS TRIGGER chain;
ALTER TABLE consent_record ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE consent_record ENABLE ALWAYS TRIGGER refuse_statement;

-- The append functions, one per log. Each takes the log's writable columns in the table's
-- order and returns nothing, so the caller learns neither the sequence number nor the
-- log's length. A bound or NOT NULL violation is raised again without its detail, which
-- would show the row, prev_hash included. A unique violation is not caught: under the lock
-- it cannot happen, and if it does the chain is broken and must say so.

CREATE FUNCTION append_event_log(
	p_pseudonym text, p_session_id text, p_event_type text, p_modality text,
	p_version text, p_prompt_hash text, p_pack_hash text
) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT
AS $$
BEGIN
	INSERT INTO event_log (pseudonym, session_id, event_type, modality, version, prompt_hash, pack_hash)
	VALUES (p_pseudonym, p_session_id, p_event_type, p_modality, p_version, p_prompt_hash, p_pack_hash);
EXCEPTION WHEN check_violation OR not_null_violation THEN
	RAISE EXCEPTION 'append_event_log: a value is out of bounds' USING ERRCODE = '23514';
END
$$;

CREATE FUNCTION append_safety_log(
	p_pseudonym text, p_event_type text, p_classifier_route text, p_statement_id text,
	p_served_country text, p_served_region text
) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT
AS $$
BEGIN
	INSERT INTO safety_log (pseudonym, event_type, classifier_route, statement_id, served_country, served_region)
	VALUES (p_pseudonym, p_event_type, p_classifier_route, p_statement_id, p_served_country, p_served_region);
EXCEPTION WHEN check_violation OR not_null_violation THEN
	RAISE EXCEPTION 'append_safety_log: a value is out of bounds' USING ERRCODE = '23514';
END
$$;

CREATE FUNCTION append_suppression_log(p_pseudonym text, p_filter_rule_id text) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT
AS $$
BEGIN
	INSERT INTO suppression_log (pseudonym, filter_rule_id)
	VALUES (p_pseudonym, p_filter_rule_id);
EXCEPTION WHEN check_violation OR not_null_violation THEN
	RAISE EXCEPTION 'append_suppression_log: a value is out of bounds' USING ERRCODE = '23514';
END
$$;

CREATE FUNCTION append_consent_record(p_consent_pseudonym text, p_consent_kind text, p_version text) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT
AS $$
BEGIN
	INSERT INTO consent_record (consent_pseudonym, consent_kind, version)
	VALUES (p_consent_pseudonym, p_consent_kind, p_version);
EXCEPTION WHEN check_violation OR not_null_violation THEN
	RAISE EXCEPTION 'append_consent_record: a value is out of bounds' USING ERRCODE = '23514';
END
$$;

-- The verifier. For row n, in chain_seq order: its sequence is n, its prev_hash is the
-- row before's chain_hash (64 zeros first), and its hash recomputes. At the first failure
-- it reports the rows read before it and that row's sequence. A removed last row leaves a
-- sound chain; the start-up check that sees it is Stories 8.4 and 8.5's.
CREATE FUNCTION verify_chain(p_table text, OUT ok boolean, OUT rows_checked bigint, OUT first_bad_seq bigint)
LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT SET TimeZone = 'UTC'
AS $$
DECLARE
	r    record;
	n    bigint := 0;
	prev text   := repeat('0', 64);
BEGIN
	IF p_table IS NULL OR p_table NOT IN ('event_log', 'safety_log', 'suppression_log', 'consent_record') THEN
		RAISE EXCEPTION 'verify_chain: not a log' USING ERRCODE = '22023';
	END IF;

	ok := true;
	rows_checked := 0;
	first_bad_seq := NULL;
	FOR r IN EXECUTE format('SELECT * FROM %I ORDER BY chain_seq', p_table) LOOP
		n := n + 1;
		IF r.chain_seq <> n THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		IF r.prev_hash <> prev THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		IF log_row_hash(p_table, to_jsonb(r)) <> r.chain_hash THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		rows_checked := n;
		prev := r.chain_hash;
	END LOOP;
END
$$;

-- A new function is executable by PUBLIC. None of these is; the migrator grants EXECUTE
-- where AD-10 says, and revokes again on every run.
REVOKE ALL ON FUNCTION
	log_row_hash(text, jsonb),
	log_chain(),
	log_refuse(),
	append_event_log(text, text, text, text, text, text, text),
	append_safety_log(text, text, text, text, text, text),
	append_suppression_log(text, text),
	append_consent_record(text, text, text),
	verify_chain(text)
FROM PUBLIC;
