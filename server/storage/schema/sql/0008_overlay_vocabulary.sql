-- 0008: an overlay file's row is held as the application writes it (Story 3.8; AD-13,
-- AD-14). 0005 gave overlay_file its foreign key and the triggers that refuse a change, and
-- left its vocabulary to the first writer.
--
-- The path is configuration_file's rule with a first segment of overlays, and a file under
-- it. What may stand inside a file, and what an overlay may say against the pack, are the
-- application's to hold.
--
-- An applied migration is never edited. This file names no role and no schema.

ALTER TABLE overlay_file ADD CONSTRAINT overlay_file_path_bound
	CHECK (path ~ '^overlays(/[a-z0-9._-]+)+$' AND path !~ '(^|/)\.\.?(/|$)' AND char_length(path) <= 200);
ALTER TABLE overlay_file ADD CONSTRAINT overlay_file_sha256_bound
	CHECK (sha256 ~ '^[0-9a-f]{64}$');
