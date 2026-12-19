-- Fresh D1 schema. Source migrations 00001-00009.



CREATE TABLE users (

    id TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id)

);



CREATE TABLE user_identities (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    provider TEXT NOT NULL,

    provider_subject TEXT NOT NULL,

    display_name TEXT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_user_identities_provider_subject UNIQUE (provider, provider_subject),

    CONSTRAINT uq_user_identities_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_user_identities_user FOREIGN KEY (user_id) REFERENCES users(id)

);



CREATE INDEX ix_user_identities_user ON user_identities (user_id);



CREATE TABLE web_sessions (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    token_digest BLOB NOT NULL CHECK (length(token_digest) = 32),

    expires_at TEXT NOT NULL,

    revoked_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    last_seen_at TEXT NULL,

    PRIMARY KEY (id),

    CONSTRAINT uq_web_sessions_token_digest UNIQUE (token_digest),

    CONSTRAINT fk_web_sessions_user FOREIGN KEY (user_id) REFERENCES users(id)

);



CREATE INDEX ix_web_sessions_user ON web_sessions (user_id);



CREATE TABLE subscriptions (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    status TEXT NOT NULL,

    provider TEXT NULL,

    provider_reference TEXT NULL,

    starts_at TEXT NOT NULL,

    ends_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_subscriptions_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_subscriptions_user FOREIGN KEY (user_id) REFERENCES users(id)

);



CREATE INDEX ix_subscriptions_user ON subscriptions (user_id);



CREATE TABLE licenses (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    roblox_identity_id TEXT NULL,

    subscription_id TEXT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    device_slots INTEGER NOT NULL DEFAULT 1 CHECK (device_slots >= 0),

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_licenses_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_licenses_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_licenses_identity_owner FOREIGN KEY (roblox_identity_id, user_id) REFERENCES user_identities(id, user_id),

    CONSTRAINT fk_licenses_subscription_owner FOREIGN KEY (subscription_id, user_id) REFERENCES subscriptions(id, user_id)

);



CREATE INDEX ix_licenses_user ON licenses (user_id);



CREATE INDEX ix_licenses_identity ON licenses (roblox_identity_id);



CREATE TABLE trial_entitlements (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    started_at TEXT NOT NULL,

    ends_at TEXT NOT NULL,

    extension_reason TEXT NULL,

    extended_by TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_trial_entitlements_user UNIQUE (user_id),

    CONSTRAINT uq_trial_entitlements_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_trial_entitlements_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_trial_entitlements_extended_by FOREIGN KEY (extended_by) REFERENCES users(id)

);



CREATE TABLE trial_entitlement_identities (

    id TEXT NOT NULL,

    trial_entitlement_id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    provider TEXT NOT NULL,

    provider_subject TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_trial_identity_provider_subject UNIQUE (provider, provider_subject),

    CONSTRAINT uq_trial_identity_id_entitlement UNIQUE (id, trial_entitlement_id),

    CONSTRAINT fk_trial_identity_entitlement_owner FOREIGN KEY (trial_entitlement_id, user_id) REFERENCES trial_entitlements(id, user_id)

);



CREATE INDEX ix_trial_identity_entitlement ON trial_entitlement_identities (trial_entitlement_id);



CREATE TABLE devices (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    name TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_devices_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_devices_user FOREIGN KEY (user_id) REFERENCES users(id)

);



CREATE INDEX ix_devices_user ON devices (user_id);



CREATE TABLE device_enrollment_codes (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    device_id TEXT NULL,

    code_digest BLOB NOT NULL CHECK (length(code_digest) = 32),

    expires_at TEXT NOT NULL,

    consumed_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_enrollment_code_digest UNIQUE (code_digest),

    CONSTRAINT fk_enrollment_codes_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_enrollment_codes_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id)

);



CREATE TABLE device_credentials (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    device_id TEXT NOT NULL,

    credential_digest BLOB NOT NULL CHECK (length(credential_digest) = 32),

    expires_at TEXT NULL,

    revoked_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_device_credentials_digest UNIQUE (credential_digest),

    CONSTRAINT fk_device_credentials_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id)

);



CREATE TABLE license_device_bindings (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    license_id TEXT NOT NULL,

    device_id TEXT NOT NULL,

    slot_ordinal INTEGER NOT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    replaced_by TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    revoked_at TEXT NULL,

    PRIMARY KEY (id),

    CONSTRAINT uq_binding_id_user UNIQUE (id, user_id),

    CONSTRAINT uq_binding_license_device UNIQUE (license_id, device_id),

    CONSTRAINT uq_binding_license_slot UNIQUE (license_id, slot_ordinal),

    CONSTRAINT fk_binding_license_owner FOREIGN KEY (license_id, user_id) REFERENCES licenses(id, user_id),

    CONSTRAINT fk_binding_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id),

    CONSTRAINT fk_binding_replacement_owner FOREIGN KEY (replaced_by, user_id) REFERENCES license_device_bindings(id, user_id),

    CONSTRAINT chk_binding_slot_positive CHECK (slot_ordinal > 0)

);



CREATE INDEX ix_binding_device ON license_device_bindings (device_id);



CREATE TABLE bridge_connections (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    device_id TEXT NOT NULL,

    connected_at TEXT NOT NULL,

    disconnected_at TEXT NULL,

    disconnect_reason TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT fk_bridge_connections_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id)

);



CREATE INDEX ix_bridge_connections_device ON bridge_connections (device_id);



CREATE TABLE studio_sessions (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    device_id TEXT NOT NULL,

    studio_id TEXT NOT NULL,

    status TEXT NOT NULL,

    started_at TEXT NOT NULL,

    ended_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_studio_sessions_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_studio_sessions_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id)

);



CREATE INDEX ix_studio_sessions_device ON studio_sessions (device_id);



CREATE TABLE license_transfer_requests (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    license_id TEXT NOT NULL,

    old_device_id TEXT NOT NULL,

    new_device_id TEXT NOT NULL,

    status TEXT NOT NULL,

    reason TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    resolved_at TEXT NULL,

    PRIMARY KEY (id),

    CONSTRAINT fk_transfer_license_owner FOREIGN KEY (license_id, user_id) REFERENCES licenses(id, user_id),

    CONSTRAINT fk_transfer_old_device_owner FOREIGN KEY (old_device_id, user_id) REFERENCES devices(id, user_id),

    CONSTRAINT fk_transfer_new_device_owner FOREIGN KEY (new_device_id, user_id) REFERENCES devices(id, user_id)

);



CREATE TABLE account_recovery_cases (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    status TEXT NOT NULL,

    reason TEXT NOT NULL,

    evidence_ref TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    resolved_at TEXT NULL,

    PRIMARY KEY (id),

    CONSTRAINT fk_recovery_user FOREIGN KEY (user_id) REFERENCES users(id)

);



CREATE TABLE oauth_clients (

    id TEXT NOT NULL,

    client_id TEXT NOT NULL,

    client_name TEXT NOT NULL,

    redirect_uris TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_oauth_clients_client_id UNIQUE (client_id)

);



CREATE TABLE oauth_authorization_codes (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    code_digest BLOB NOT NULL CHECK (length(code_digest) = 32),

    client_id TEXT NOT NULL,

    redirect_uri TEXT NOT NULL,

    code_challenge TEXT NOT NULL,

    scopes TEXT NOT NULL,

    device_id TEXT NULL,

    studio_session_id TEXT NULL,

    resource TEXT NOT NULL,

    expires_at TEXT NOT NULL,

    consumed_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_oauth_codes_id_user UNIQUE (id, user_id),

    CONSTRAINT uq_oauth_codes_digest UNIQUE (code_digest),

    CONSTRAINT fk_oauth_codes_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_oauth_codes_client FOREIGN KEY (client_id) REFERENCES oauth_clients(id),

    CONSTRAINT fk_oauth_codes_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id),

    CONSTRAINT fk_oauth_codes_studio_owner FOREIGN KEY (studio_session_id, user_id) REFERENCES studio_sessions(id, user_id)

);



CREATE TABLE oauth_grants (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    client_id TEXT NOT NULL,

    device_id TEXT NULL,

    studio_session_id TEXT NULL,

    scopes TEXT NOT NULL,

    resource TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    revoked_at TEXT NULL,

    PRIMARY KEY (id),

    CONSTRAINT uq_oauth_grants_id_user UNIQUE (id, user_id),

    CONSTRAINT uq_oauth_grant_user_client_device UNIQUE (user_id, client_id, device_id),

    CONSTRAINT fk_oauth_grants_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_oauth_grants_client FOREIGN KEY (client_id) REFERENCES oauth_clients(id),

    CONSTRAINT fk_oauth_grants_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id),

    CONSTRAINT fk_oauth_grants_studio_owner FOREIGN KEY (studio_session_id, user_id) REFERENCES studio_sessions(id, user_id)

);



CREATE TABLE oauth_access_tokens (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    grant_id TEXT NOT NULL,

    token_digest BLOB NOT NULL CHECK (length(token_digest) = 32),

    expires_at TEXT NOT NULL,

    revoked_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_oauth_access_digest UNIQUE (token_digest),

    CONSTRAINT fk_oauth_access_grant_owner FOREIGN KEY (grant_id, user_id) REFERENCES oauth_grants(id, user_id)

);



CREATE TABLE oauth_refresh_tokens (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    grant_id TEXT NOT NULL,

    family_id TEXT NOT NULL,

    parent_id TEXT NULL,

    token_digest BLOB NOT NULL CHECK (length(token_digest) = 32),

    expires_at TEXT NOT NULL,

    used_at TEXT NULL,

    revoked_at TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_oauth_refresh_id_user UNIQUE (id, user_id),

    CONSTRAINT uq_oauth_refresh_digest UNIQUE (token_digest),

    CONSTRAINT fk_oauth_refresh_grant_owner FOREIGN KEY (grant_id, user_id) REFERENCES oauth_grants(id, user_id),

    CONSTRAINT fk_oauth_refresh_parent_owner FOREIGN KEY (parent_id, user_id) REFERENCES oauth_refresh_tokens(id, user_id)

);



CREATE INDEX ix_oauth_refresh_family ON oauth_refresh_tokens (family_id);



CREATE TABLE admin_actions (

    id TEXT NOT NULL,

    actor_user_id TEXT NULL,

    action TEXT NOT NULL,

    correlation_id TEXT NOT NULL,

    reason TEXT NULL,

    target_type TEXT NULL,

    target_id TEXT NULL,

    before_state TEXT NULL,

    after_state TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT fk_admin_actions_actor FOREIGN KEY (actor_user_id) REFERENCES users(id)

);



CREATE INDEX ix_admin_actions_actor ON admin_actions (actor_user_id);



CREATE INDEX ix_admin_actions_correlation ON admin_actions (correlation_id);



CREATE TABLE audit_logs (

    id TEXT NOT NULL,

    user_id TEXT NULL,

    actor_user_id TEXT NULL,

    action TEXT NOT NULL,

    correlation_id TEXT NOT NULL,

    reason TEXT NULL,

    target_type TEXT NULL,

    target_id TEXT NULL,

    metadata TEXT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT fk_audit_logs_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_audit_logs_actor FOREIGN KEY (actor_user_id) REFERENCES users(id)

);



CREATE INDEX ix_audit_logs_user_created ON audit_logs (user_id, created_at);



CREATE INDEX ix_audit_logs_correlation ON audit_logs (correlation_id);



CREATE TABLE usage_records (

    id TEXT NOT NULL,

    user_id TEXT NOT NULL,

    device_id TEXT NULL,

    studio_session_id TEXT NULL,

    operation TEXT NOT NULL,

    outcome TEXT NOT NULL,

    units INTEGER NOT NULL DEFAULT 1 CHECK (units >= 0),

    request_id TEXT NULL,

    metadata TEXT NULL,

    occurred_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (id),

    CONSTRAINT uq_usage_id_user UNIQUE (id, user_id),

    CONSTRAINT fk_usage_user FOREIGN KEY (user_id) REFERENCES users(id),

    CONSTRAINT fk_usage_device_owner FOREIGN KEY (device_id, user_id) REFERENCES devices(id, user_id),

    CONSTRAINT fk_usage_studio_owner FOREIGN KEY (studio_session_id, user_id) REFERENCES studio_sessions(id, user_id)

);



CREATE INDEX ix_usage_user_occurred ON usage_records (user_id, occurred_at);



CREATE INDEX ix_usage_device ON usage_records (device_id);



CREATE TABLE oauth_session_consents (

    web_session_id TEXT NOT NULL,

    client_id TEXT NOT NULL,

    grant_id TEXT NOT NULL,

    requested_scopes TEXT NOT NULL,

    resource TEXT NOT NULL,

    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z'),

    PRIMARY KEY (web_session_id, client_id),

    CONSTRAINT fk_oauth_session_consents_session FOREIGN KEY (web_session_id) REFERENCES web_sessions(id) ON DELETE CASCADE,

    CONSTRAINT fk_oauth_session_consents_client FOREIGN KEY (client_id) REFERENCES oauth_clients(id) ON DELETE CASCADE,

    CONSTRAINT fk_oauth_session_consents_grant FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE

);



CREATE INDEX ix_oauth_session_consents_client ON oauth_session_consents (client_id);



CREATE INDEX ix_oauth_session_consents_grant ON oauth_session_consents (grant_id);



CREATE TABLE dashboard_credentials (

    user_id TEXT NOT NULL,

    password_hash BLOB NOT NULL,

    PRIMARY KEY (user_id),

    CONSTRAINT fk_dashboard_credentials_user FOREIGN KEY (user_id) REFERENCES users(id)

);



ALTER TABLE devices ADD COLUMN hostname TEXT;



ALTER TABLE devices ADD COLUMN platform TEXT;



ALTER TABLE devices ADD COLUMN bridge_version TEXT;



ALTER TABLE devices ADD COLUMN last_heartbeat_at TEXT;



ALTER TABLE devices ADD COLUMN official_mcp_state TEXT;



ALTER TABLE devices ADD COLUMN reconnect_count INTEGER NOT NULL DEFAULT 0 CHECK (reconnect_count >= 0);



ALTER TABLE devices ADD COLUMN last_error TEXT;



ALTER TABLE devices ADD COLUMN fingerprint_hash BLOB CHECK (fingerprint_hash IS NULL OR length(fingerprint_hash) = 32);



CREATE UNIQUE INDEX uq_devices_fingerprint ON devices(fingerprint_hash);



CREATE TRIGGER trial_entitlements_no_update BEFORE UPDATE ON trial_entitlements

WHEN NEW.id IS NOT OLD.id OR NEW.user_id IS NOT OLD.user_id OR NEW.started_at IS NOT OLD.started_at

 OR NEW.created_at IS NOT OLD.created_at OR NEW.updated_at IS NOT OLD.updated_at OR NOT (NEW.ends_at > OLD.ends_at)

BEGIN SELECT RAISE(ABORT, 'trial entitlement updates require a later expiry and preserve immutable fields'); END;



CREATE TRIGGER trial_entitlements_no_delete BEFORE DELETE ON trial_entitlements BEGIN SELECT RAISE(ABORT, 'trial_entitlements is append-only'); END;



CREATE TRIGGER trial_entitlement_identities_no_update BEFORE UPDATE ON trial_entitlement_identities BEGIN SELECT RAISE(ABORT, 'trial_entitlement_identities is append-only'); END;



CREATE TRIGGER trial_entitlement_identities_no_delete BEFORE DELETE ON trial_entitlement_identities BEGIN SELECT RAISE(ABORT, 'trial_entitlement_identities is append-only'); END;



CREATE TRIGGER audit_logs_no_update BEFORE UPDATE ON audit_logs BEGIN SELECT RAISE(ABORT, 'audit_logs is append-only'); END;



CREATE TRIGGER audit_logs_no_delete BEFORE DELETE ON audit_logs BEGIN SELECT RAISE(ABORT, 'audit_logs is append-only'); END;



CREATE TRIGGER usage_records_no_update BEFORE UPDATE ON usage_records BEGIN SELECT RAISE(ABORT, 'usage_records is append-only'); END;



CREATE TRIGGER usage_records_no_delete BEFORE DELETE ON usage_records BEGIN SELECT RAISE(ABORT, 'usage_records is append-only'); END;



CREATE TRIGGER admin_actions_no_update BEFORE UPDATE ON admin_actions BEGIN SELECT RAISE(ABORT, 'admin_actions is append-only'); END;



CREATE TRIGGER admin_actions_no_delete BEFORE DELETE ON admin_actions BEGIN SELECT RAISE(ABORT, 'admin_actions is append-only'); END;

CREATE TABLE d1_operation_guards (

    id TEXT NOT NULL PRIMARY KEY

);


CREATE TRIGGER users_touch_updated_at AFTER UPDATE OF status ON users
BEGIN UPDATE users SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE id=NEW.id; END;

CREATE TRIGGER user_identities_touch_updated_at AFTER UPDATE OF user_id,provider,provider_subject,display_name,status ON user_identities
BEGIN UPDATE user_identities SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE id=NEW.id; END;

CREATE TRIGGER subscriptions_touch_updated_at AFTER UPDATE OF user_id,status,provider,provider_reference,starts_at,ends_at ON subscriptions
BEGIN UPDATE subscriptions SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE id=NEW.id; END;

CREATE TRIGGER licenses_touch_updated_at AFTER UPDATE OF user_id,roblox_identity_id,subscription_id,status,device_slots ON licenses
BEGIN UPDATE licenses SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE id=NEW.id; END;

CREATE TRIGGER devices_touch_updated_at AFTER UPDATE OF user_id,name,status,hostname,platform,bridge_version,last_heartbeat_at,official_mcp_state,reconnect_count,last_error,fingerprint_hash ON devices
BEGIN UPDATE devices SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE id=NEW.id; END;

CREATE TRIGGER oauth_session_consents_touch_updated_at AFTER UPDATE OF requested_scopes,resource ON oauth_session_consents
BEGIN UPDATE oauth_session_consents SET updated_at=strftime('%Y-%m-%dT%H:%M:%f','now') || '000000Z' WHERE web_session_id=NEW.web_session_id AND client_id=NEW.client_id; END;
