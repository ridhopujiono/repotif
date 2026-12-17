CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TYPE user_role AS ENUM ('admin', 'dosen', 'mahasiswa');
CREATE TYPE library_item_type AS ENUM ('book', 'teaching_material');
CREATE TYPE journal_type AS ENUM ('internal_student', 'external');
CREATE TYPE download_category AS ENUM ('template', 'guideline', 'form', 'calendar');
CREATE TYPE catalog_resource_type AS ENUM ('library', 'journal', 'thesis', 'download');

CREATE TABLE prodi (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prodi_id UUID NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT,
    code VARCHAR(30) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    semester SMALLINT NOT NULL CHECK (semester BETWEEN 1 AND 14),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    identifier VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role user_role NOT NULL,
    prodi_id UUID NULL REFERENCES prodi(id) ON DELETE SET NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE announcements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    is_published BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE library_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_type library_item_type NOT NULL,
    title VARCHAR(300) NOT NULL,
    author_name VARCHAR(255) NOT NULL,
    publisher VARCHAR(200) NULL,
    isbn VARCHAR(30) NULL,
    prodi_id UUID NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT,
    course_id UUID NULL REFERENCES courses(id) ON DELETE SET NULL,
    year SMALLINT NOT NULL,
    semester SMALLINT NULL,
    description TEXT NOT NULL DEFAULT '',
    shelf_location VARCHAR(150) NULL,
    file_path TEXT NULL,
    original_filename VARCHAR(255) NULL,
    file_mime VARCHAR(100) NULL,
    file_size BIGINT NULL,
    view_count INTEGER NOT NULL DEFAULT 0,
    download_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(author_name, '') || ' ' || coalesce(isbn, '') || ' ' || coalesce(publisher, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(description, '')), 'C')
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE journals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journal_type journal_type NOT NULL,
    title VARCHAR(350) NOT NULL,
    authors TEXT NOT NULL,
    publisher_journal VARCHAR(255) NULL,
    prodi_id UUID NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT,
    year SMALLINT NOT NULL,
    volume_issue VARCHAR(100) NULL,
    doi VARCHAR(150) NULL,
    external_url TEXT NULL,
    abstract TEXT NOT NULL DEFAULT '',
    keywords TEXT NOT NULL DEFAULT '',
    file_path TEXT NULL,
    original_filename VARCHAR(255) NULL,
    file_mime VARCHAR(100) NULL,
    file_size BIGINT NULL,
    view_count INTEGER NOT NULL DEFAULT 0,
    download_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(authors, '') || ' ' || coalesce(doi, '') || ' ' || coalesce(publisher_journal, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(keywords, '')), 'C') ||
        setweight(to_tsvector('simple', coalesce(abstract, '')), 'D')
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE theses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(350) NOT NULL,
    author_name VARCHAR(200) NOT NULL,
    nim VARCHAR(50) NOT NULL,
    prodi_id UUID NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT,
    graduation_year SMALLINT NOT NULL,
    supervisor_1 VARCHAR(200) NOT NULL,
    supervisor_2 VARCHAR(200) NULL,
    abstract TEXT NOT NULL DEFAULT '',
    keywords TEXT NOT NULL DEFAULT '',
    is_downloadable BOOLEAN NOT NULL DEFAULT FALSE,
    file_path TEXT NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    file_mime VARCHAR(100) NOT NULL DEFAULT 'application/pdf',
    file_size BIGINT NOT NULL,
    view_count INTEGER NOT NULL DEFAULT 0,
    download_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(author_name, '') || ' ' || coalesce(nim, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(keywords, '') || ' ' || coalesce(supervisor_1, '') || ' ' || coalesce(supervisor_2, '')), 'C') ||
        setweight(to_tsvector('simple', coalesce(abstract, '')), 'D')
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE downloads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category download_category NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    version_label VARCHAR(50) NULL,
    file_path TEXT NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    file_mime VARCHAR(100) NOT NULL,
    file_size BIGINT NOT NULL,
    download_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(version_label, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(description, '')), 'C')
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE bookmarks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_type catalog_resource_type NOT NULL,
    item_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_bookmarks_user_item UNIQUE (user_id, item_type, item_id)
);

-- Full-Text Search (GIN)
CREATE INDEX idx_library_search_gin ON library_items USING GIN (search_vector);
CREATE INDEX idx_journals_search_gin ON journals USING GIN (search_vector);
CREATE INDEX idx_theses_search_gin ON theses USING GIN (search_vector);
CREATE INDEX idx_downloads_search_gin ON downloads USING GIN (search_vector);

-- Filter & Sorting Cepat (B-Tree)
CREATE INDEX idx_library_filter ON library_items (item_type, prodi_id, course_id, year DESC);
CREATE INDEX idx_journals_filter ON journals (journal_type, prodi_id, year DESC);
CREATE INDEX idx_theses_filter ON theses (prodi_id, graduation_year DESC);
CREATE INDEX idx_downloads_category ON downloads (category, created_at DESC);
CREATE INDEX idx_bookmarks_user ON bookmarks (user_id, item_type, created_at DESC);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id, expires_at);
