-- Apply only to the legacy MediaHub schema after backing up the database and
-- resolving duplicate rows reported by the preflight queries in README.md.
ALTER TABLE mediahub.url_map
    DROP INDEX index_short_key,
    DROP INDEX index_original_url,
    ADD UNIQUE KEY index_short_key (short_key),
    ADD UNIQUE KEY index_original_url (original_url);

ALTER TABLE mediahub.url_map_user
    DROP INDEX index_short_key,
    DROP INDEX index_original_url,
    ADD UNIQUE KEY index_user_short_key (user_id, short_key),
    ADD KEY index_short_key (short_key),
    ADD UNIQUE KEY index_user_original_url (user_id, original_url);
