-- 0006: a configuration file's row is held as the application writes it (Story 3.5; AD-10,
-- AD-13). 0005 gave configuration_file its foreign key and the triggers that refuse a
-- change, and left its vocabulary to the first writer.
--
-- The path is content_file's rule and a first segment of configuration, with a file under
-- it. What may stand inside a file is the application's to hold.
--
-- An applied migration is never edited. This file names no role and no schema.

ALTER TABLE configuration_file ADD CONSTRAINT configuration_file_path_bound
	CHECK (path ~ '^configuration(/[a-z0-9._-]+)+$' AND path !~ '(^|/)\.\.?(/|$)' AND char_length(path) <= 200);
ALTER TABLE configuration_file ADD CONSTRAINT configuration_file_sha256_bound
	CHECK (sha256 ~ '^[0-9a-f]{64}$');
