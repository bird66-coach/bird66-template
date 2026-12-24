-- 0005: a revision and its files are held as the application writes them (Story 3.2;
-- AD-10, AD-13). Every column stood bare since 0002: this brings the vocabulary of the two
-- tables that now have a writer, the keys that make a history one line, and the triggers
-- that let nothing about a revision change but its status.
--
-- A revision's identifier is the hash of its manifest, and the manifest lists its files:
-- so a file row is as immutable as the row that names it, whichever of the four file
-- tables holds it.
--
-- An applied migration is never edited. A path with a character outside the alphabet
-- below, or a sixth transition, is a migration of its own.
--
-- This file names no role and no schema.

-- The vocabulary. checks, commit_sha and body have no bound here: their shapes are the
-- application's.
ALTER TABLE revision ADD CONSTRAINT revision_revision_id_bound
	CHECK (revision_id ~ '^[0-9a-f]{64}$');
ALTER TABLE revision ADD CONSTRAINT revision_parent_id_bound
	CHECK (parent_id IS NULL OR (parent_id ~ '^[0-9a-f]{64}$' AND parent_id <> revision_id));
ALTER TABLE revision ADD CONSTRAINT revision_author_bound
	CHECK (author ~ '^(operator|setup_agent):[a-z2-7]{26}$');
ALTER TABLE revision ADD CONSTRAINT revision_change_kind_bound
	CHECK (change_kind IN ('content', 'configuration', 'overlay', 'processor_terms'));
ALTER TABLE revision ADD CONSTRAINT revision_content_hash_bound
	CHECK (content_hash ~ '^[0-9a-f]{64}$');
ALTER TABLE revision ADD CONSTRAINT revision_status_bound
	CHECK (status IN ('draft', 'publishing', 'passed', 'failed'));

ALTER TABLE content_file ADD CONSTRAINT content_file_path_bound
	CHECK (path ~ '^[a-z0-9._-]+(/[a-z0-9._-]+)*$' AND path !~ '(^|/)\.\.?(/|$)' AND char_length(path) <= 200);
ALTER TABLE content_file ADD CONSTRAINT content_file_sha256_bound
	CHECK (sha256 ~ '^[0-9a-f]{64}$');

-- The keys. A history is one line: one first revision, and at most one child of each. Two
-- saves on one parent cannot both land, at any isolation level.
ALTER TABLE revision ADD UNIQUE NULLS NOT DISTINCT (parent_id);
ALTER TABLE revision ADD FOREIGN KEY (parent_id) REFERENCES revision (revision_id);
ALTER TABLE content_file ADD FOREIGN KEY (revision_id) REFERENCES revision (revision_id);
ALTER TABLE configuration_file ADD FOREIGN KEY (revision_id) REFERENCES revision (revision_id);
ALTER TABLE processor_terms_file ADD FOREIGN KEY (revision_id) REFERENCES revision (revision_id);
ALTER TABLE overlay_file ADD FOREIGN KEY (revision_id) REFERENCES revision (revision_id);

-- The guard. A row is born a draft; after that its status moves along five arrows and
-- nothing else about it moves at all. The rest of the row is compared whole, so a column a
-- later migration adds is held without this function being replaced. One exception: a stored
-- generated column has no value yet in the new row a BEFORE trigger sees, so a migration
-- that adds one replaces this function to leave it out.
CREATE FUNCTION revision_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
	IF TG_OP = 'INSERT' THEN
		IF NEW.status IS DISTINCT FROM 'draft' THEN
			RAISE EXCEPTION 'revision is born draft';
		END IF;
		RETURN NEW;
	END IF;

	IF to_jsonb(NEW) - 'status' IS DISTINCT FROM to_jsonb(OLD) - 'status' THEN
		RAISE EXCEPTION 'revision is immutable except status';
	END IF;
	IF (OLD.status, NEW.status) IN (
		('draft', 'publishing'),
		('publishing', 'passed'),
		('publishing', 'failed'),
		('publishing', 'draft'),
		('failed', 'publishing')
	) THEN
		RETURN NEW;
	END IF;
	RAISE EXCEPTION 'revision status transition refused';
END
$$;

REVOKE ALL ON FUNCTION revision_guard() FROM PUBLIC;

-- No column list and no WHEN clause: a trigger for an UPDATE OF status would not fire on an
-- update of the author.
CREATE TRIGGER guard BEFORE INSERT OR UPDATE ON revision
	FOR EACH ROW EXECUTE FUNCTION revision_guard();
CREATE TRIGGER refuse_row BEFORE DELETE ON revision
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE TRUNCATE ON revision
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE revision ENABLE ALWAYS TRIGGER guard;
ALTER TABLE revision ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE revision ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON content_file
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON content_file
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE content_file ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE content_file ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON configuration_file
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON configuration_file
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE configuration_file ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE configuration_file ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON processor_terms_file
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON processor_terms_file
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE processor_terms_file ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE processor_terms_file ENABLE ALWAYS TRIGGER refuse_statement;

CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON overlay_file
	FOR EACH ROW EXECUTE FUNCTION log_refuse();
CREATE TRIGGER refuse_statement BEFORE UPDATE OR DELETE OR TRUNCATE ON overlay_file
	FOR EACH STATEMENT EXECUTE FUNCTION log_refuse();
ALTER TABLE overlay_file ENABLE ALWAYS TRIGGER refuse_row;
ALTER TABLE overlay_file ENABLE ALWAYS TRIGGER refuse_statement;
