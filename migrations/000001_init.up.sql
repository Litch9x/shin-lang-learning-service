CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS vocabularies (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    language    VARCHAR(8) NOT NULL,
    word        TEXT NOT NULL,
    reading     TEXT,
    category    VARCHAR(64),
    meaning_vi  TEXT,
    meaning_en  TEXT,
    meaning_ja  TEXT,
    meaning_zh  TEXT,
    example     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vocab_language ON vocabularies(language);
CREATE INDEX IF NOT EXISTS idx_vocab_category ON vocabularies(category);

CREATE TABLE IF NOT EXISTS grammars (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    language    VARCHAR(8) NOT NULL,
    pattern     TEXT NOT NULL,
    level       VARCHAR(16),
    title_vi    TEXT,
    title_en    TEXT,
    title_ja    TEXT,
    title_zh    TEXT,
    explain_vi  TEXT,
    explain_en  TEXT,
    explain_ja  TEXT,
    explain_zh  TEXT,
    example     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_grammar_language ON grammars(language);

CREATE TABLE IF NOT EXISTS kanjis (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    character   VARCHAR(8) NOT NULL,
    onyomi      TEXT,
    kunyomi     TEXT,
    jlpt_level  VARCHAR(8),
    strokes     INT,
    meaning_vi  TEXT,
    meaning_en  TEXT,
    meaning_ja  TEXT,
    meaning_zh  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_kanji_character ON kanjis(character);
CREATE INDEX IF NOT EXISTS idx_kanji_jlpt ON kanjis(jlpt_level);
