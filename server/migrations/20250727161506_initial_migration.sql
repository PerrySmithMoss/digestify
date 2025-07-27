-- +goose Up
-- +goose StatementBegin

-- Enable UUID extension for better distributed scaling
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm"; -- For full-text search optimization

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(50) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    subscription_tier VARCHAR(20) DEFAULT 'free' CHECK (subscription_tier IN ('free', 'premium', 'enterprise')),
    subscription_expires_at TIMESTAMP WITH TIME ZONE,
    usage_quota_monthly INTEGER DEFAULT 10, -- summaries per month
    usage_current_month INTEGER DEFAULT 0,
    quota_reset_date DATE DEFAULT CURRENT_DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false
);

-- Content sources enum type
CREATE TYPE content_source AS ENUM ('upload', 'youtube', 'url', 'api');
CREATE TYPE content_type AS ENUM ('video', 'audio', 'podcast');
CREATE TYPE processing_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'cancelled');

-- Content items table (original videos/audio files)
CREATE TABLE content_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL, -- NULL for public/shared content
    title VARCHAR(500),
    description TEXT,
    source content_source NOT NULL,
    content_type content_type NOT NULL,
    
    -- Content identification (for deduplication)
    content_hash VARCHAR(64), -- SHA-256 of URL or file content
    original_url TEXT, -- YouTube URL, web URL, etc.
    file_path TEXT, -- For uploaded files
    file_size BIGINT, -- In bytes
    duration_seconds INTEGER,
    
    -- Access control
    is_public BOOLEAN DEFAULT false, -- true for YouTube/public URLs, false for private uploads
    
    -- Simplified status - detailed tracking moved to processing_jobs
    status processing_status DEFAULT 'pending',
    
    -- Metadata
    language_code VARCHAR(10) DEFAULT 'en',
    thumbnail_url TEXT,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tracks requests to summarize or transcribe external sources (e.g., URLs, APIs).
-- Enables deduplication, caching, usage tracking, and analytics.
-- Each request may result in linking to an existing content_item or creating a new one.
CREATE TABLE content_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    
    request_type VARCHAR(50) NOT NULL CHECK (request_type IN ('summarize', 'transcribe')),
    input_url TEXT,                         -- Original URL or reference provided by the user
    input_hash VARCHAR(64),                -- SHA-256 hash of input URL/content for deduplication
    matched_content_item_id UUID REFERENCES content_items(id) ON DELETE SET NULL,
    
    was_cache_hit BOOLEAN DEFAULT false,   -- True if the request reused a previous content_item
    status processing_status DEFAULT 'pending',
    error_message TEXT,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP WITH TIME ZONE
);

-- Processing jobs table for detailed workflow tracking
CREATE TABLE processing_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    job_type VARCHAR(50) NOT NULL, -- 'transcription', 'summarization', 'thumbnail_extraction'
    status processing_status DEFAULT 'pending',
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    processing_duration_ms INTEGER,
    model_version VARCHAR(50),
    retry_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Transcriptions table (one per content item)
CREATE TABLE transcriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    content_item_id UUID UNIQUE NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    raw_text TEXT NOT NULL,
    formatted_text TEXT, -- Cleaned up version with proper punctuation
    confidence_score DECIMAL(3,2), -- AI confidence in transcription accuracy
    word_count INTEGER,
    language_detected VARCHAR(10),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Normalized tags system
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Many-to-many relationship between content and tags
CREATE TABLE content_tags (
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (content_item_id, tag_id)
);

-- Summary types and styles
CREATE TYPE summary_type AS ENUM ('brief', 'detailed', 'bullet_points', 'key_quotes', 'custom');
CREATE TYPE summary_status AS ENUM ('generating', 'completed', 'failed');

-- Summaries table
CREATE TABLE summaries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Summary configuration
    summary_type summary_type NOT NULL,
    custom_prompt TEXT, -- For custom summary types
    target_length VARCHAR(20) DEFAULT 'medium', -- short, medium, long
    
    -- Generated content
    summary_text TEXT NOT NULL,
    key_points JSONB, -- Structured key points
    timestamps JSONB, -- Important moments with timestamps
    
    -- Metadata
    status summary_status DEFAULT 'generating',
    word_count INTEGER,
    generation_time_ms INTEGER,
    model_version VARCHAR(50),
    
    -- User interaction
    user_rating INTEGER CHECK (user_rating >= 1 AND user_rating <= 5),
    user_feedback TEXT,
    is_favourite BOOLEAN DEFAULT false,
    is_shared BOOLEAN DEFAULT false,
    
    -- Share token for generating secure share links
    -- This token allows link sharing but requires user authentication & permission checks in the app
    share_token UUID UNIQUE,
    
    -- Minimum subscription tier required to view this shared summary
    -- E.g., 'free', 'premium', 'enterprise'
    required_tier VARCHAR(20) DEFAULT 'free' CHECK (required_tier IN ('free', 'premium', 'enterprise')),
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_summary_interactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    summary_id UUID NOT NULL REFERENCES summaries(id) ON DELETE CASCADE,
    is_favourite BOOLEAN DEFAULT false,
    user_rating INTEGER CHECK (user_rating >= 1 AND user_rating <= 5),
    user_feedback TEXT,
    viewed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, summary_id) -- ensures one interaction per user per summary
);

-- Collections/Folders for organizing content
CREATE TABLE collections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    color VARCHAR(7), -- Hex color code
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(user_id, name)
);

-- Many-to-many relationship between content and collections
CREATE TABLE collection_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    collection_id UUID NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    content_item_id UUID NOT NULL REFERENCES content_items(id) ON DELETE CASCADE,
    added_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(collection_id, content_item_id)
);

-- Usage tracking for analytics and billing
CREATE TABLE usage_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content_request_id UUID REFERENCES content_requests(id) ON DELETE SET NULL,
    action VARCHAR(50) NOT NULL, -- 'upload', 'summarize', 'transcribe', etc.
    duration_seconds INTEGER, -- Content duration
    processing_time_ms INTEGER, -- Time taken to process
    cost_credits DECIMAL(10,4), -- Internal cost calculation
    was_cache_hit BOOLEAN DEFAULT false,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Search functionality
CREATE TABLE search_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    query TEXT NOT NULL,
    results_count INTEGER,
    clicked_result_id UUID, -- Which result was clicked
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- API keys for programmatic access
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_hash VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    permissions JSONB DEFAULT '["read", "write"]',
    last_used_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for performance
CREATE INDEX idx_processing_jobs_content ON processing_jobs(content_item_id);
CREATE INDEX idx_processing_jobs_status ON processing_jobs(status, job_type);
CREATE INDEX idx_processing_jobs_created ON processing_jobs(created_at DESC);

CREATE INDEX idx_tags_name ON tags(name);
CREATE INDEX idx_content_tags_content ON content_tags(content_item_id);
CREATE INDEX idx_content_tags_tag ON content_tags(tag_id);

CREATE INDEX idx_content_items_hash ON content_items(content_hash) WHERE content_hash IS NOT NULL;
CREATE INDEX idx_content_items_url ON content_items(original_url) WHERE original_url IS NOT NULL;
CREATE INDEX idx_content_items_public ON content_items(is_public, status);

CREATE INDEX idx_summaries_content_type ON summaries(content_item_id, summary_type);

CREATE INDEX idx_user_interactions_user ON user_summary_interactions(user_id);
CREATE INDEX idx_user_interactions_summary ON user_summary_interactions(summary_id);
CREATE INDEX idx_user_interactions_favourites ON user_summary_interactions(user_id, is_favourite) WHERE is_favourite = true;

CREATE INDEX idx_content_requests_user ON content_requests(user_id, created_at DESC);
CREATE INDEX idx_content_requests_cache ON content_requests(was_cache_hit, created_at DESC);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_subscription ON users(subscription_tier, subscription_expires_at);

CREATE INDEX idx_content_items_user ON content_items(user_id);
CREATE INDEX idx_content_items_status ON content_items(status);
CREATE INDEX idx_content_items_created ON content_items(created_at DESC);
CREATE INDEX idx_content_items_source ON content_items(source);

CREATE INDEX idx_summaries_content ON summaries(content_item_id);
CREATE INDEX idx_summaries_user ON summaries(user_id);
CREATE INDEX idx_summaries_created ON summaries(created_at DESC);
CREATE INDEX idx_summaries_favourite ON summaries(user_id, is_favourite) WHERE is_favourite = true;
CREATE INDEX idx_summaries_shared ON summaries(share_token) WHERE share_token IS NOT NULL;

CREATE INDEX idx_transcriptions_content ON transcriptions(content_item_id);

CREATE INDEX idx_collections_user ON collections(user_id);
CREATE INDEX idx_collection_items_collection ON collection_items(collection_id);
CREATE INDEX idx_collection_items_content ON collection_items(content_item_id);

CREATE INDEX idx_usage_logs_user_date ON usage_logs(user_id, created_at DESC);
CREATE INDEX idx_usage_logs_action ON usage_logs(action, created_at DESC);

-- Full-text search indexes
CREATE INDEX idx_content_items_text_search ON content_items USING gin(to_tsvector('english', title || ' ' || COALESCE(description, '')));
CREATE INDEX idx_summaries_text_search ON summaries USING gin(to_tsvector('english', summary_text));
CREATE INDEX idx_transcriptions_text_search ON transcriptions USING gin(to_tsvector('english', formatted_text));

-- Functions and triggers for updated_at timestamps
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

-- Function to reset monthly usage quotas
CREATE OR REPLACE FUNCTION reset_monthly_usage()
RETURNS void AS $$
BEGIN
    UPDATE users 
    SET usage_current_month = 0,
        quota_reset_date = CURRENT_DATE
    WHERE quota_reset_date < CURRENT_DATE;
END;
$$ LANGUAGE plpgsql;

-- View for user analytics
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

-- Drop indexes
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

-- Drop tables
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

-- Drop types
DROP TYPE IF EXISTS summary_status;
DROP TYPE IF EXISTS summary_type;
DROP TYPE IF EXISTS processing_status;
DROP TYPE IF EXISTS content_type;
DROP TYPE IF EXISTS content_source;

-- Drop extensions
DROP EXTENSION IF EXISTS pg_trgm;
DROP EXTENSION IF EXISTS "uuid-ossp";
-- +goose StatementEnd
