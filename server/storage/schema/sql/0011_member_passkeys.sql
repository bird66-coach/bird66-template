-- 0011: a member's passkeys are held as registration writes them (Story 4.3; FR-50, AD-10,
-- AD-17). 0002 made the table with its key alone and left its vocabulary to the first writer.
--
-- A credential identifier is 16 to 1,023 bytes, WebAuthn's own bounds. A public key is the
-- authenticator's COSE key; an RSA key of 4,096 bits is under 600 bytes.
--
-- A passkey belongs to a member who is there. An insert that meets that member's deletion
-- waits for it and is then refused, so no passkey outlives its member. There is no cascade:
-- whoever deletes a member deletes the passkeys first, in one transaction.
--
-- An applied migration is never edited. This file names no role and no schema.

ALTER TABLE member_credential ADD CONSTRAINT member_credential_credential_id_bound
	CHECK (octet_length(credential_id) BETWEEN 16 AND 1023);
ALTER TABLE member_credential ADD CONSTRAINT member_credential_public_key_bound
	CHECK (octet_length(public_key) BETWEEN 1 AND 1024);
ALTER TABLE member_credential ADD CONSTRAINT member_credential_member_id_fkey
	FOREIGN KEY (member_id) REFERENCES member (member_id);
