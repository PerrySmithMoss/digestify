-- +goose Up
-- +goose StatementBegin

-- Extensions
CREATE EXTENSION IF NOT EXISTS "citext";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- ==========================
-- USERS
-- ==========================
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email CITEXT UNIQUE NOT NULL,
    username CITEXT UNIQUE,
    password_hash TEXT NOT NULL,
    first_name TEXT,
    last_name TEXT,
    subscription_tier TEXT NOT NULL DEFAULT 'free', -- normalised to a lookup table below
    subscription_expires_at TIMESTAMPTZ,
    usage_quota_monthly INTEGER DEFAULT 10,
    usage_current_month INTEGER DEFAULT 0,
    quota_reset_date DATE DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false
);

-- Subscription tiers lookup
CREATE TABLE subscription_tiers (
    name TEXT PRIMARY KEY,
    description TEXT,
    monthly_quota INTEGER NOT NULL
);

INSERT INTO subscription_tiers (name, description, monthly_quota)
VALUES 
('free', 'Free tier', 10),
('premium', 'Paid premium tier', 100),
('enterprise', 'Enterprise customers', 1000);

-- ==========================
-- CONTENT
-- ==========================
CREATE TABLE content_sources (
    name TEXT PRIMARY KEY
);
INSERT INTO content_sources (name) VALUES ('upload'), ('youtube'), ('url'), ('api');

CREATE TABLE content_types (
    name TEXT PRIMARY KEY
);
INSERT INTO content_types (name) VALUES ('video'), ('audio'), ('podcast');

CREATE TABLE processing_statuses (
    name TEXT PRIMARY KEY
);
INSERT INTO processing_statuses (name) VALUES ('pending'), ('processing'), ('completed'), ('failed'), ('cancelled');

CREATE TABLE content_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    title TEXT,
    description TEXT,
    source TEXT NOT NULL REFERENCES content_sources(name),
    content_type TEXT NOT NULL REFERENCES content_types(name),
    content_hash TEXT, 
    original_url TEXT,
    file_path TEXT,
    file_size BIGINT,
    duration_seconds INTEGER,
    is_public BOOLEAN DEFAULT false,
    status TEXT DEFAULT 'pending' REFERENCES processing_statuses(name),
    language_code TEXT DEFAULT 'en',
    thumbnail_url TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ==========================
-- REQUESTS / JOBS
-- ==========================
CREATE TABLE content_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    request_type TEXT NOT NULL CHECK (request_type IN ('summarise', 'transcribe')),
    input_url TEXT,
    input_hash TEXT,
    matched_content_item_id UUID REFERENCES content_items(id) ON DELETE SET NULL,
    was_cache_hit BOOLEAN DEFAULT false,
    status TEXT DEFAULT 'pending' REFERENCES processing_statuses(name),
    error_message TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ
);

CREATE TABLE processing_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    job_type TEXT NOT NULL CHECK (job_type IN ('transcription', 'summarisation', 'thumbnail_extraction')),
    status TEXT DEFAULT 'pending' REFERENCES processing_statuses(name),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    error_message TEXT,
    processing_duration_ms INTEGER,
    model_version TEXT,
    retry_count INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ==========================
-- TRANSCRIPTIONS
-- ==========================
CREATE TABLE transcriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    content_item_id UUID UNIQUE NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    raw_text TEXT NOT NULL,
    formatted_text TEXT,
    confidence_score NUMERIC(3,2),
    word_count INTEGER,
    language_detected TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ==========================
-- TAGGING
-- ==========================
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name CITEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE content_tags (
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (content_item_id, tag_id)
);

-- ==========================
-- SUMMARIES
-- ==========================
CREATE TABLE summary_types (
    name TEXT PRIMARY KEY
);
INSERT INTO summary_types (name) VALUES ('brief'), ('detailed'), ('bullet_points'), ('key_quotes'), ('custom');

CREATE TABLE summary_statuses (
    name TEXT PRIMARY KEY
);
INSERT INTO summary_statuses (name) VALUES ('generating'), ('completed'), ('failed');

CREATE TABLE summaries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    summary_type TEXT NOT NULL REFERENCES summary_types(name),
    custom_prompt TEXT,
    target_length TEXT DEFAULT 'medium',

    -- Processing results: initially null
    summary_text TEXT,
    key_points JSONB,
    timestamps JSONB,

    error_message TEXT,
    status TEXT NOT NULL DEFAULT 'generating' REFERENCES summary_statuses(name),

    word_count INTEGER,
    generation_time_ms INTEGER,
    model_version TEXT,

    -- User feedback
    user_rating INTEGER CHECK (user_rating BETWEEN 1 AND 5),
    user_feedback TEXT,

    -- Sharing / metadata
    is_favourite BOOLEAN DEFAULT false,
    is_shared BOOLEAN DEFAULT false,
    share_token UUID UNIQUE,
    required_tier TEXT DEFAULT 'free' REFERENCES subscription_tiers(name),

    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE user_summary_interactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    summary_id UUID NOT NULL REFERENCES summaries(id) ON DELETE CASCADE,
    is_favourite BOOLEAN DEFAULT false,
    user_rating INTEGER CHECK (user_rating BETWEEN 1 AND 5),
    user_feedback TEXT,
    viewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, summary_id)
);

-- ==========================
-- COLLECTIONS
-- ==========================
CREATE TABLE collections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT,
    color TEXT,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, name)
);

CREATE TABLE collection_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    collection_id UUID NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    added_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(collection_id, content_item_id)
);

-- ==========================
-- USAGE + SEARCH
-- ==========================
CREATE TABLE usage_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content_request_id UUID REFERENCES content_requests(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    duration_seconds INTEGER,
    processing_time_ms INTEGER,
    cost_credits NUMERIC(10,4),
    was_cache_hit BOOLEAN DEFAULT false,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE search_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    query TEXT NOT NULL,
    results_count INTEGER,
    clicked_result_id UUID,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ==========================
-- API KEYS
-- ==========================
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_hash TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    permissions JSONB DEFAULT '["read","write"]',
    last_used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ==========================
-- INDEXES
-- ==========================
CREATE INDEX idx_content_items_user ON content_items(user_id);
CREATE INDEX idx_content_items_status ON content_items(status);
CREATE INDEX idx_content_items_created ON content_items(created_at DESC);
CREATE INDEX idx_content_items_text_search ON content_items USING gin(to_tsvector('english', title || ' ' || COALESCE(description,'')));

CREATE INDEX idx_summaries_text_search ON summaries USING gin(to_tsvector('english', summary_text));
CREATE INDEX idx_transcriptions_text_search ON transcriptions USING gin(to_tsvector('english', formatted_text));

-- ==========================
-- TRIGGERS / FUNCTIONS
-- ==========================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_content_items_updated_at BEFORE UPDATE ON content_items FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_summaries_updated_at BEFORE UPDATE ON summaries FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_collections_updated_at BEFORE UPDATE ON collections FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Monthly usage reset
CREATE OR REPLACE FUNCTION reset_monthly_usage()
RETURNS void AS $$
BEGIN
    UPDATE users 
    SET usage_current_month = 0,
        quota_reset_date = CURRENT_DATE
    WHERE quota_reset_date < CURRENT_DATE;
END;
$$ LANGUAGE plpgsql;

-- ==========================
-- ANALYTICS VIEW
-- ==========================
CREATE VIEW user_analytics AS
SELECT 
    u.id,
    u.email,
    u.subscription_tier,
    COUNT(ci.id) as total_content_items,
    COUNT(s.id) as total_summaries,
    AVG(s.user_rating) as avg_rating,
    SUM(ci.duration_seconds) as total_content_duration,
    u.usage_current_month,
    u.usage_quota_monthly,
    u.created_at as user_since
FROM users u
LEFT JOIN content_items ci ON u.id = ci.user_id
LEFT JOIN summaries s ON u.id = s.user_id
GROUP BY u.id, u.email, u.subscription_tier, u.usage_current_month, u.usage_quota_monthly, u.created_at;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop view first
DROP VIEW IF EXISTS user_analytics;

-- Drop triggers
DROP TRIGGER IF EXISTS update_collections_updated_at ON collections;
DROP TRIGGER IF EXISTS update_summaries_updated_at ON summaries;
DROP TRIGGER IF EXISTS update_content_items_updated_at ON content_items;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Drop functions
DROP FUNCTION IF EXISTS reset_monthly_usage;
DROP FUNCTION IF EXISTS update_updated_at_column;

-- Drop indexes (unchanged, but safe to leave in)
DROP INDEX IF EXISTS idx_transcriptions_text_search;
DROP INDEX IF EXISTS idx_summaries_text_search;
DROP INDEX IF EXISTS idx_content_items_text_search;
DROP INDEX IF EXISTS idx_transcriptions_text_search;
DROP INDEX IF EXISTS idx_summaries_text_search;
DROP INDEX IF EXISTS idx_content_items_text_search;

DROP INDEX IF EXISTS idx_usage_logs_action;
DROP INDEX IF EXISTS idx_usage_logs_user_date;

DROP INDEX IF EXISTS idx_collection_items_content;
DROP INDEX IF EXISTS idx_collection_items_collection;
DROP INDEX IF EXISTS idx_collections_user;

DROP INDEX IF EXISTS idx_transcriptions_content;

DROP INDEX IF EXISTS idx_summaries_shared;
DROP INDEX IF EXISTS idx_summaries_favourite;
DROP INDEX IF EXISTS idx_summaries_created;
DROP INDEX IF EXISTS idx_summaries_user;
DROP INDEX IF EXISTS idx_summaries_content;

DROP INDEX IF EXISTS idx_content_items_source;
DROP INDEX IF EXISTS idx_content_items_created;
DROP INDEX IF EXISTS idx_content_items_status;
DROP INDEX IF EXISTS idx_content_items_user;

DROP INDEX IF EXISTS idx_users_subscription;
DROP INDEX IF EXISTS idx_users_email;

DROP INDEX IF EXISTS idx_content_requests_cache;
DROP INDEX IF EXISTS idx_content_requests_user;

DROP INDEX IF EXISTS idx_user_interactions_favourites;
DROP INDEX IF EXISTS idx_user_interactions_summary;
DROP INDEX IF EXISTS idx_user_interactions_user;

DROP INDEX IF EXISTS idx_summaries_content_type;

DROP INDEX IF EXISTS idx_content_items_public;
DROP INDEX IF EXISTS idx_content_items_url;
DROP INDEX IF EXISTS idx_content_items_hash;

DROP INDEX IF EXISTS idx_content_tags_tag;
DROP INDEX IF EXISTS idx_content_tags_content;
DROP INDEX IF EXISTS idx_tags_name;

DROP INDEX IF EXISTS idx_processing_jobs_created;
DROP INDEX IF EXISTS idx_processing_jobs_status;
DROP INDEX IF EXISTS idx_processing_jobs_content;

-- Drop tables (application-level)
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS search_history;
DROP TABLE IF EXISTS usage_logs;
DROP TABLE IF EXISTS content_requests;
DROP TABLE IF EXISTS collection_items;
DROP TABLE IF EXISTS collections;
DROP TABLE IF EXISTS user_summary_interactions;
DROP TABLE IF EXISTS summaries;
DROP TABLE IF EXISTS content_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS transcriptions;
DROP TABLE IF EXISTS processing_jobs;
DROP TABLE IF EXISTS content_items;
DROP TABLE IF EXISTS users;

-- Drop lookup tables
DROP TABLE IF EXISTS subscription_tiers;
DROP TABLE IF EXISTS content_sources;
DROP TABLE IF EXISTS content_types;
DROP TABLE IF EXISTS processing_statuses;
DROP TABLE IF EXISTS summary_types;
DROP TABLE IF EXISTS summary_statuses;

-- Drop extensions
DROP EXTENSION IF EXISTS "citext";
DROP EXTENSION IF EXISTS "pg_trgm";
DROP EXTENSION IF EXISTS "uuid-ossp";
-- +goose StatementEnd