-- Fix goose_db_version to reflect actual database state
-- Run this to sync migration history with existing schema

INSERT INTO goose_db_version (version_id, is_applied, tstamp) VALUES
(2, true, '2026-12-08 10:33:01'),
(3, true, '2026-12-08 10:33:02'),
(4, true, '2026-12-08 10:33:03'),
(5, true, '2026-12-08 10:33:04'),
(6, true, '2026-12-08 10:33:05'),
(7, true, '2026-12-08 10:33:06'),
(8, true, '2026-12-08 10:33:07'),
(9, true, '2026-12-08 10:33:08'),
(10, true, '2026-12-08 10:33:09');
