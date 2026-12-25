-- 0013: what the front door writes and reads (Story 4.5; FR-54, D-2, CCR-08, AD-10). 0002
-- made consent_key bare, and 0003 left a consent's kind and an event's modality open to
-- their first writer. This file is that writer's.
--
-- A consent key names one person one way: by the address they sign in with, or by the host
-- that vouches for them and the identifier it gives them. Never both, and never neither, or
-- the consent record under it could be found by nobody.
--
-- The kinds of consent are two: member_terms, which the front door writes, and
-- special_category, which Story 4.8 does. An event's type stays open: other stories bring
-- their own words.
--
-- An applied migration is never edited. This file names no role and no schema.

-- The definer function below keeps the schema first and pg_temp last, as 0003's do. The
-- setting ends with this file's transaction.
SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);

ALTER TABLE consent_key ADD CONSTRAINT consent_key_consent_pseudonym_bound
	CHECK (consent_pseudonym ~ '^[a-z2-7]{26}$');
ALTER TABLE consent_key ADD CONSTRAINT consent_key_one_identity
	CHECK ((login_identifier IS NOT NULL AND host_issuer IS NULL AND host_member_id IS NULL)
		OR (login_identifier IS NULL AND host_issuer IS NOT NULL AND host_member_id IS NOT NULL));

-- Each text column of a log carries one bound, so the old one goes in the statement that
-- brings the new.
ALTER TABLE consent_record
	DROP CONSTRAINT consent_record_consent_kind_bound,
	ADD CONSTRAINT consent_record_consent_kind_bound
		CHECK (consent_kind = ANY (ARRAY['member_terms', 'special_category']));
ALTER TABLE event_log
	DROP CONSTRAINT event_log_modality_bound,
	ADD CONSTRAINT event_log_modality_bound
		CHECK (modality = ANY (ARRAY['text', 'audio']));

-- The newest version of each of the front door's three events for one pseudonym, and no
-- other column of the log: whoever may ask cannot read the log (AD-10). The three words are
-- core's, in server/core/frontdoor.go.
CREATE FUNCTION front_door_events(p_pseudonym text) RETURNS TABLE (event_type text, version text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path FROM CURRENT
AS $$
	SELECT DISTINCT ON (e.event_type) e.event_type, e.version FROM event_log e
		WHERE e.pseudonym = p_pseudonym AND e.event_type IN ('disclosure', 'terms', 'attestation')
		ORDER BY e.event_type, e.chain_seq DESC
$$;

REVOKE ALL ON FUNCTION front_door_events(text) FROM PUBLIC;

-- So that the question does not read the whole log.
CREATE INDEX event_log_front_door ON event_log (pseudonym, event_type, chain_seq DESC)
	WHERE event_type IN ('disclosure', 'terms', 'attestation');
