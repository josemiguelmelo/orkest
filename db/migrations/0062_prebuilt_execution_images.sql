-- +goose Up
ALTER TABLE execution_profiles
    ADD COLUMN IF NOT EXISTS prebuilt_image text NOT NULL DEFAULT '';
ALTER TABLE execution_profile_builds
    ADD COLUMN IF NOT EXISTS prebuilt_image text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS resolved_prebuilt text NOT NULL DEFAULT '';

-- +goose Down
-- Remove prebuilt profiles and attempts before rolling back this migration.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM execution_profiles WHERE prebuilt_image <> '')
        OR EXISTS (SELECT 1 FROM execution_profile_builds WHERE prebuilt_image <> '') THEN
        RAISE EXCEPTION 'Prebuilt execution profile data must be removed before rollback';
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE execution_profile_builds DROP COLUMN resolved_prebuilt, DROP COLUMN prebuilt_image;
ALTER TABLE execution_profiles DROP COLUMN prebuilt_image;
