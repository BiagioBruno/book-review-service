-- Data stored before every load test, as if the service had been running for
-- a while: 2000 books (OL1W to OL2000W) and 100,000 completed reviews of them.
-- Reviews of these books need no Open Library call, and the reviews are there
-- to be read and updated. Their IDs end in the number of the review, from
-- 00000000-0000-7000-8000-000000000001 to ...000000100000, and they are dated
-- 2000, so the checks after the test can tell them from the new ones.
INSERT INTO cached_books (openlibrary_work_id, title, authors, subjects, description, cover_url, enriched_at, unavailable_at, created_at)
SELECT CONCAT('OL', seq, 'W'), CONCAT('Book OL', seq, 'W'),
       '[{"name": "Load Test Author", "birth_date": "", "death_date": ""}]', '["Fiction", "Load testing"]',
       'A book made up by the load tests.', 'https://covers.openlibrary.org/b/id/6717853-M.jpg',
       UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)
FROM seq_1_to_2000;

INSERT INTO book_reviews (id, openlibrary_work_id, review_text, score, status, created_at, updated_at)
SELECT CONCAT('00000000-0000-7000-8000-', LPAD(seq, 12, '0')), CONCAT('OL', (seq - 1) % 2000 + 1, 'W'),
       'A review stored before the load test.', seq % 10 + 1, 'COMPLETED',
       '2000-01-01 00:00:00', '2000-01-01 00:00:00'
FROM seq_1_to_100000;
