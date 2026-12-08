CREATE TABLE cached_books (
    openlibrary_work_id VARCHAR(20)   PRIMARY KEY,
    title               VARCHAR(1024),
    authors             JSON,
    subjects            JSON,
    description         TEXT,
    cover_url           VARCHAR(2048),
    enriched_at         DATETIME(6),
    unavailable_at      DATETIME(6),
    created_at          DATETIME(6)   NOT NULL,
    INDEX pending_books (enriched_at, unavailable_at)
);

CREATE TABLE book_reviews (
    id                  UUID              PRIMARY KEY,
    openlibrary_work_id VARCHAR(20)       NOT NULL,
    review_text         TEXT              NOT NULL,
    score               TINYINT UNSIGNED  NOT NULL CHECK (score BETWEEN 1 AND 10),
    status              ENUM ('PROCESSING', 'COMPLETED', 'FAILED') NOT NULL,
    failure_reason      VARCHAR(255),
    created_at          DATETIME(6)       NOT NULL,
    updated_at          DATETIME(6)       NOT NULL,
    FOREIGN KEY (openlibrary_work_id) REFERENCES cached_books (openlibrary_work_id)
);

CREATE TABLE outbox_messages (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    message_type VARCHAR(100)    NOT NULL,
    payload      JSON            NOT NULL,
    created_at   DATETIME(6)     NOT NULL
);
