-- 0009: the member row and the sealed keys are held as sign-in writes them (Story 4.2; AD-9,
-- AD-10, AD-17). 0002 made both tables with their keys alone and left their vocabulary to
-- the first writer.
--
-- An identifier, a pseudonym and a key's identifier are 128 random bits in lowercase base32.
-- A login identifier is one email address as the application keeps it: printable ASCII with
-- no space, in lower case, at most 254 characters. It is NULL for a member who comes through
-- a host platform and gives none. The member's age and place columns keep no bound here:
-- the stories that first write them bring theirs.
--
-- An applied migration is never edited. This file names no role and no schema.

ALTER TABLE member ADD CONSTRAINT member_member_id_bound
	CHECK (member_id ~ '^[a-z2-7]{26}$');
ALTER TABLE member ADD CONSTRAINT member_pseudonym_bound
	CHECK (pseudonym ~ '^[a-z2-7]{26}$');
ALTER TABLE member ADD CONSTRAINT member_login_identifier_bound
	CHECK (login_identifier ~ '^[!-~]{1,254}$' AND login_identifier = lower(login_identifier));
ALTER TABLE sealed_key ADD CONSTRAINT sealed_key_key_id_bound
	CHECK (key_id ~ '^[a-z2-7]{26}$');
ALTER TABLE sealed_key ADD CONSTRAINT sealed_key_purpose_bound
	CHECK (purpose IN ('sign_in_token', 'id_token', 'operator_statement'));
