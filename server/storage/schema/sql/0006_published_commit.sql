-- 0006: a revision takes the commit it was published as, and the console role may ask
-- whether a revision was served (Story 3.4; AD-10 and AD-13 as
-- docs/decisions/CHANGESET-published-commit-2026-12-25.md amends them).
--
-- The commit is learned after the row is written: so the guard of 0005 lets it change with
-- the status and at no other time. Everything else about a row is as fixed as it was.
--
-- An applied migration is never edited: 0005 keeps the guard's first form, and this
-- replaces the function. This file names no role and no schema.

-- The definer function below keeps the schema first and pg_temp last, as 0003's do. The
-- setting ends with this file's transaction.
SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);

-- The guard, in 0005's words but for the commit. The rest of the row is still compared
-- whole, so a column a later migration adds is held without this function being replaced;
-- 0005's exception for a stored generated column stands.
--
-- On the two arrows into publishing the commit is given, and may replace an earlier one: a
-- failed revision published again names its new commit, and the old one is in git. Back to
-- draft it is taken away, since the row then names a commit that never landed. On every
-- other arrow it is what it was, so the commit a revision passed as is the one it was
-- checked as.
CREATE OR REPLACE FUNCTION revision_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF TG_OP = 'INSERT' THEN
		IF NEW.status IS DISTINCT FROM 'draft' THEN
			RAISE EXCEPTION 'revision is born draft';
		END IF;
		IF NEW.commit_sha IS NOT NULL THEN
			RAISE EXCEPTION 'revision is born with no commit';
		END IF;
		RETURN NEW;
	END IF;

	IF to_jsonb(NEW) - 'status' - 'commit_sha' IS DISTINCT FROM to_jsonb(OLD) - 'status' - 'commit_sha' THEN
		RAISE EXCEPTION 'revision is immutable except status and commit';
	END IF;
	IF ((OLD.status, NEW.status) IN (
		('draft', 'publishing'),
		('publishing', 'passed'),
		('publishing', 'failed'),
		('publishing', 'draft'),
		('failed', 'publishing')
	)) IS NOT TRUE THEN
		RAISE EXCEPTION 'revision status transition refused';
	END IF;
	IF (CASE NEW.status
		WHEN 'publishing' THEN coalesce(NEW.commit_sha ~ '^[0-9a-f]{40}$', false)
		WHEN 'draft' THEN NEW.commit_sha IS NULL
		ELSE NEW.commit_sha IS NOT DISTINCT FROM OLD.commit_sha
	END) THEN
		RETURN NEW;
	END IF;
	RAISE EXCEPTION 'revision commit refused';
END
$$;

-- The same rule as a row must read at rest: a draft names no commit, and every other row
-- names one. Every row written before this is a draft with none.
ALTER TABLE revision ADD CONSTRAINT revision_commit_sha_bound
	CHECK (CASE WHEN status = 'draft' THEN commit_sha IS NULL
		ELSE commit_sha IS NOT NULL AND commit_sha ~ '^[0-9a-f]{40}$' END);

-- Whether a revision was served under a prompt hash: yes or no, and no row of the log. The
-- prompt hash covers the build, so an instance that restarts on the same build can serve
-- again what it has already verified, with no call to anyone. The console role holds
-- EXECUTE on this and still no privilege on the log.
CREATE FUNCTION revision_was_served(p_revision_id text, p_prompt_hash text) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path FROM CURRENT
AS $$
	SELECT EXISTS (SELECT 1 FROM event_log
		WHERE event_type = 'revision_served' AND version = p_revision_id AND prompt_hash = p_prompt_hash)
$$;

REVOKE ALL ON FUNCTION revision_was_served(text, text) FROM PUBLIC;

-- So that the question does not read the whole log.
CREATE INDEX event_log_revision_served ON event_log (version, prompt_hash)
	WHERE event_type = 'revision_served';
