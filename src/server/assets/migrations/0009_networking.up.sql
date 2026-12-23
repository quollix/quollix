CREATE TABLE IF NOT EXISTS redirects (
    source_domain TEXT PRIMARY KEY CHECK (source_domain <> ''),
    target_domain TEXT NOT NULL CHECK (target_domain <> '')
);

CREATE TABLE IF NOT EXISTS app_domains (
    source_domain TEXT PRIMARY KEY CHECK (source_domain <> ''),
    container_name TEXT NOT NULL CHECK (container_name <> '')
);
