-- +goose Up
PRAGMA foreign_keys = ON;

CREATE TABLE categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    autonomy_mode TEXT NOT NULL CHECK (autonomy_mode IN ('autonomous', 'approval', 'summary_only')),
    extra_instructions TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE chats (
    id TEXT PRIMARY KEY,
    waha_chat_id TEXT NOT NULL UNIQUE,
    category_id TEXT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    autonomy_override TEXT CHECK (autonomy_override IN ('autonomous', 'approval', 'summary_only')),
    history_days INTEGER NOT NULL DEFAULT 7 CHECK (history_days >= 0 AND history_days <= 30),
    discovery_status TEXT NOT NULL DEFAULT 'idle' CHECK (discovery_status IN ('idle', 'analyzing', 'ready', 'failed')),
    discovery_proposal_json TEXT,
    custom_noise_json TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE rules (
    id TEXT PRIMARY KEY,
    category_id TEXT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    keywords_json TEXT NOT NULL DEFAULT '[]',
    regex_patterns_json TEXT NOT NULL DEFAULT '[]',
    detect_datetime INTEGER NOT NULL DEFAULT 0,
    action TEXT NOT NULL CHECK (action IN ('autonomous', 'approval', 'summary_only')),
    required_fields_json TEXT NOT NULL DEFAULT '[]',
    confidence_threshold REAL NOT NULL DEFAULT 0.75,
    extra_instructions TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages_batches (
    id TEXT PRIMARY KEY,
    chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('open', 'queued', 'processing', 'done', 'failed')),
    is_history INTEGER NOT NULL DEFAULT 0,
    is_reconnect_backlog INTEGER NOT NULL DEFAULT 0,
    char_count INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    closed_at DATETIME
);

CREATE TABLE messages (
    id TEXT PRIMARY KEY,
    waha_message_id TEXT NOT NULL UNIQUE,
    chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    batch_id TEXT REFERENCES messages_batches(id) ON DELETE SET NULL,
    sender_id TEXT NOT NULL,
    sender_name TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    has_image INTEGER NOT NULL DEFAULT 0,
    ocr_text TEXT NOT NULL DEFAULT '',
    is_from_me INTEGER NOT NULL DEFAULT 0,
    is_history INTEGER NOT NULL DEFAULT 0,
    weight REAL NOT NULL DEFAULT 0.0,
    timestamp DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE threads (
    id TEXT PRIMARY KEY,
    chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    category_id TEXT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    summary TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'summary', 'executed', 'rejected')),
    execution_badge TEXT,
    is_read INTEGER NOT NULL DEFAULT 0,
    event_date TEXT,
    event_time TEXT,
    event_location TEXT,
    calendar_event_id TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE thread_messages (
    thread_id TEXT NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
    message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    weight REAL NOT NULL DEFAULT 0.0,
    is_key_message INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (thread_id, message_id)
);

CREATE TABLE approval_requests (
    id TEXT PRIMARY KEY,
    thread_id TEXT NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
    rule_id TEXT REFERENCES rules(id) ON DELETE SET NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'undo_pending', 'approved', 'rejected', 'executed', 'failed')),
    fall_safe_reason TEXT,
    proposed_action TEXT NOT NULL,
    proposed_payload_json TEXT NOT NULL,
    confidence REAL NOT NULL DEFAULT 0.0,
    undo_job_id TEXT,
    rejection_reason TEXT CHECK (rejection_reason IN ('not_an_event', 'duplicate', 'noise')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resolved_at DATETIME
);

CREATE TABLE audit_logs (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    chat_id TEXT REFERENCES chats(id) ON DELETE SET NULL,
    batch_id TEXT REFERENCES messages_batches(id) ON DELETE SET NULL,
    rule_id TEXT REFERENCES rules(id) ON DELETE SET NULL,
    pipeline_level INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('discarded', 'executed', 'pending', 'rejected', 'error')),
    payload_json TEXT NOT NULL,
    ocr_text TEXT,
    weights_json TEXT,
    confidence REAL,
    llm_output_json TEXT,
    action_taken TEXT,
    error_message TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE correction_memory (
    id TEXT PRIMARY KEY,
    category_id TEXT REFERENCES categories(id) ON DELETE CASCADE,
    rule_id TEXT REFERENCES rules(id) ON DELETE SET NULL,
    kind TEXT NOT NULL CHECK (kind IN ('edit', 'rejection')),
    before_json TEXT NOT NULL,
    after_json TEXT,
    rejection_reason TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE app_settings (
    key TEXT PRIMARY KEY,
    value_encrypted TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE fcm_tokens (
    token TEXT PRIMARY KEY,
    platform TEXT NOT NULL CHECK (platform IN ('android', 'web')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_messages_chat_ts ON messages(chat_id, timestamp DESC);
CREATE INDEX idx_batches_chat_status ON messages_batches(chat_id, status);
CREATE INDEX idx_threads_cat_created ON threads(category_id, created_at DESC);
CREATE INDEX idx_approvals_status ON approval_requests(status, created_at DESC);
CREATE INDEX idx_audit_level_created ON audit_logs(pipeline_level, created_at DESC);
CREATE INDEX idx_audit_chat ON audit_logs(chat_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS fcm_tokens;
DROP TABLE IF EXISTS app_settings;
DROP TABLE IF EXISTS correction_memory;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS approval_requests;
DROP TABLE IF EXISTS thread_messages;
DROP TABLE IF EXISTS threads;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS messages_batches;
DROP TABLE IF EXISTS rules;
DROP TABLE IF EXISTS chats;
DROP TABLE IF EXISTS categories;
