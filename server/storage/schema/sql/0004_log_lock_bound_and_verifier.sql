-- 0004: two corrections to the logs' functions, from Story 2.5's code review. 0003 is
-- applied and is not edited.
--
-- Any role may take an advisory lock, and the logs' keys are public, so a session could
-- hold a log's key and leave every append to that log waiting without end. The chain
-- trigger now bounds its wait: an append behind a lock held for five seconds fails with a
-- lock timeout, and does not hang.
--
-- verify_chain compared with <>, which is not true of a NULL, so a row whose hash or link
-- had been set to NULL passed. It now compares with IS DISTINCT FROM. CREATE OR REPLACE
-- keeps the function's owner and its privileges.
--
-- This file names no role and no schema.

SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);

ALTER FUNCTION log_chain() SET lock_timeout = '5s';

CREATE OR REPLACE FUNCTION verify_chain(p_table text, OUT ok boolean, OUT rows_checked bigint, OUT first_bad_seq bigint)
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
		IF r.chain_seq IS DISTINCT FROM n THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		IF r.prev_hash IS DISTINCT FROM prev THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		IF log_row_hash(p_table, to_jsonb(r)) IS DISTINCT FROM r.chain_hash THEN
			ok := false; first_bad_seq := r.chain_seq; RETURN;
		END IF;
		rows_checked := n;
		prev := r.chain_hash;
	END LOOP;
END
$$;
