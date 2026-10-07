-- 0002: every table of the schedule (AD-8, AD-9). schedule.json, beside this file, is the
-- machine-readable copy of Appendix C, and the schema gate holds the migrated database
-- equal to it. A column added later is added to the schedule in the same change.
--
-- Columns, types, nullability, primary keys and unique keys, and nothing else: no CHECK,
-- foreign key, default, index, function, trigger, view, sequence, type or comment. Each
-- table's first writer brings its vocabulary.

CREATE TABLE member (
	member_id        text        NOT NULL,
	login_identifier text        UNIQUE,
	age_band         text,
	declared_country text,
	declared_region  text,
	region_agreement text,
	age_signal_kind  text,
	pseudonym        text        NOT NULL UNIQUE,
	created_at       timestamptz NOT NULL,
	PRIMARY KEY (member_id)
);

CREATE TABLE member_credential (
	credential_id   bytea   NOT NULL,
	member_id       text    NOT NULL,
	public_key      bytea   NOT NULL,
	backup_eligible boolean NOT NULL,
	PRIMARY KEY (credential_id)
);

CREATE TABLE host_link (
	host_issuer    text NOT NULL,
	host_member_id text NOT NULL,
	member_id      text NOT NULL,
	PRIMARY KEY (host_issuer, host_member_id)
);

CREATE TABLE member_turn (
	member_id  text        NOT NULL,
	session_id text        NOT NULL,
	words      text        NOT NULL,
	said_at    timestamptz NOT NULL
);

CREATE TABLE course_position (
	member_id          text        NOT NULL,
	course_id          text        NOT NULL,
	completed_unit_ids text[]      NOT NULL,
	updated_at         timestamptz NOT NULL,
	PRIMARY KEY (member_id, course_id)
);

CREATE TABLE consent_key (
	consent_pseudonym text NOT NULL,
	login_identifier  text,
	host_issuer       text,
	host_member_id    text,
	retention_date    date NOT NULL,
	PRIMARY KEY (consent_pseudonym)
);

CREATE TABLE event_log (
	chain_seq   bigint      NOT NULL,
	pseudonym   text,
	session_id  text,
	event_type  text        NOT NULL,
	modality    text,
	version     text,
	prompt_hash text,
	pack_hash   text,
	recorded_at timestamptz NOT NULL,
	prev_hash   text        NOT NULL,
	chain_hash  text        NOT NULL,
	PRIMARY KEY (chain_seq)
);

CREATE TABLE safety_log (
	chain_seq        bigint      NOT NULL,
	pseudonym        text        NOT NULL,
	event_type       text        NOT NULL,
	classifier_route text,
	statement_id     text,
	served_country   text,
	served_region    text,
	recorded_at      timestamptz NOT NULL,
	prev_hash        text        NOT NULL,
	chain_hash       text        NOT NULL,
	PRIMARY KEY (chain_seq)
);

CREATE TABLE suppression_log (
	chain_seq      bigint      NOT NULL,
	pseudonym      text        NOT NULL,
	filter_rule_id text        NOT NULL,
	recorded_at    timestamptz NOT NULL,
	prev_hash      text        NOT NULL,
	chain_hash     text        NOT NULL,
	PRIMARY KEY (chain_seq)
);

CREATE TABLE consent_record (
	chain_seq         bigint      NOT NULL,
	consent_pseudonym text        NOT NULL,
	consent_kind      text        NOT NULL,
	version           text        NOT NULL,
	recorded_at       timestamptz NOT NULL,
	prev_hash         text        NOT NULL,
	chain_hash        text        NOT NULL,
	PRIMARY KEY (chain_seq)
);

CREATE TABLE operator_user (
	operator_id      text NOT NULL,
	login_identifier text NOT NULL UNIQUE,
	role             text NOT NULL,
	PRIMARY KEY (operator_id)
);

CREATE TABLE operator_credential (
	credential_id   bytea   NOT NULL,
	operator_id     text    NOT NULL,
	public_key      bytea   NOT NULL,
	backup_eligible boolean NOT NULL,
	PRIMARY KEY (credential_id)
);

CREATE TABLE setup_agent_token (
	token_hash     text        NOT NULL,
	operator_id    text        NOT NULL,
	scope          text        NOT NULL,
	expires_at     timestamptz NOT NULL,
	revoked_at     timestamptz,
	revocation_seq bigint,
	PRIMARY KEY (token_hash)
);

CREATE TABLE revision (
	revision_id  text        NOT NULL,
	parent_id    text,
	author       text        NOT NULL,
	change_kind  text        NOT NULL,
	content_hash text        NOT NULL,
	checks       text,
	commit_sha   text,
	status       text        NOT NULL,
	created_at   timestamptz NOT NULL,
	PRIMARY KEY (revision_id)
);

CREATE TABLE content_file (
	revision_id text  NOT NULL,
	path        text  NOT NULL,
	body        bytea NOT NULL,
	sha256      text  NOT NULL,
	PRIMARY KEY (revision_id, path)
);

CREATE TABLE configuration_file (
	revision_id text  NOT NULL,
	path        text  NOT NULL,
	body        bytea NOT NULL,
	sha256      text  NOT NULL,
	PRIMARY KEY (revision_id, path)
);

CREATE TABLE processor_terms_file (
	revision_id text  NOT NULL,
	path        text  NOT NULL,
	body        bytea NOT NULL,
	sha256      text  NOT NULL,
	PRIMARY KEY (revision_id, path)
);

CREATE TABLE overlay_file (
	revision_id text  NOT NULL,
	path        text  NOT NULL,
	body        bytea NOT NULL,
	sha256      text  NOT NULL,
	PRIMARY KEY (revision_id, path)
);

CREATE TABLE deletion_tombstone (
	deleted_member_id text        NOT NULL,
	deleted_at        timestamptz NOT NULL,
	tombstone_seq     bigint      NOT NULL UNIQUE,
	PRIMARY KEY (deleted_member_id)
);

CREATE TABLE host_verification_key (
	key_id         text        NOT NULL,
	host_issuer    text        NOT NULL,
	public_key     bytea       NOT NULL,
	created_at     timestamptz NOT NULL,
	retired_at     timestamptz,
	retirement_seq bigint,
	PRIMARY KEY (key_id)
);

CREATE TABLE used_launch_token (
	host_issuer text        NOT NULL,
	token_id    text        NOT NULL,
	expires_at  timestamptz NOT NULL,
	PRIMARY KEY (host_issuer, token_id)
);

CREATE TABLE sealed_key (
	key_id             text        NOT NULL,
	purpose            text        NOT NULL,
	private_key_sealed bytea       NOT NULL,
	created_at         timestamptz NOT NULL,
	retired_at         timestamptz,
	retirement_seq     bigint,
	PRIMARY KEY (key_id)
);

CREATE TABLE statement_key_certificate (
	key_id      text  NOT NULL,
	certificate bytea NOT NULL,
	PRIMARY KEY (key_id)
);
