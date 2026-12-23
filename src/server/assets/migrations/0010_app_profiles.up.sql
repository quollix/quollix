ALTER TABLE apps ADD COLUMN enabled_profiles TEXT[] NOT NULL DEFAULT '{}';
