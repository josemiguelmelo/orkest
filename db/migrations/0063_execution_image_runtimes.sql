-- +goose Up
ALTER TABLE execution_profiles ADD COLUMN execution_runtimes text[] NOT NULL DEFAULT '{}';
ALTER TABLE execution_profile_builds ADD COLUMN execution_runtimes text[] NOT NULL DEFAULT '{}';

UPDATE execution_profiles SET execution_runtimes = ARRAY[runtime]
WHERE execution_image <> '' AND runtime <> '';
UPDATE execution_profile_builds SET execution_runtimes = ARRAY[runtime]
WHERE execution_image <> '' AND runtime <> '';

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM execution_profiles WHERE prebuilt_image <> '' AND runtime = '')
        OR EXISTS (SELECT 1 FROM execution_profile_builds WHERE prebuilt_image <> '' AND runtime = '') THEN
        RAISE EXCEPTION 'Prebuilt image runtime discovery data must be removed before rollback';
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE execution_profile_builds DROP COLUMN execution_runtimes;
ALTER TABLE execution_profiles DROP COLUMN execution_runtimes;
