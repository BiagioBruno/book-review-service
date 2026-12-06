CREATE TABLE cached_books (
    openlibrary_work_id VARCHAR(20)   NOT NULL,
    title               VARCHAR(1024) NULL,
    authors             JSON          NULL,
    subjects            JSON          NULL,
    description         TEXT          NULL,
    cover_url           VARCHAR(2048) NULL,
    enriched_at         DATETIME(6)   NULL,
    unavailable_at      DATETIME(6)   NULL,
    created_at          DATETIME(6)   NOT NULL,
    CONSTRAINT pk_cached_books PRIMARY KEY (openlibrary_work_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_uca1400_ai_ci;

CREATE TABLE book_reviews (
    id                  UUID                                      NOT NULL,
    openlibrary_work_id VARCHAR(20)                               NOT NULL,
    review_text         TEXT                                      NOT NULL,
    score               TINYINT UNSIGNED                          NOT NULL,
    status              ENUM ('PROCESSING', 'COMPLETED', 'FAILED') NOT NULL,
    failure_reason      VARCHAR(255)                              NULL,
    created_at          DATETIME(6)                               NOT NULL,
    updated_at          DATETIME(6)                               NOT NULL,
    CONSTRAINT pk_book_reviews PRIMARY KEY (id),
    CONSTRAINT fk_book_reviews_cached_books FOREIGN KEY (openlibrary_work_id)
        REFERENCES cached_books (openlibrary_work_id) ON DELETE RESTRICT,
    CONSTRAINT ck_book_reviews_score CHECK (score BETWEEN 1 AND 10)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_uca1400_ai_ci;

CREATE TABLE outbox_messages (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    message_type VARCHAR(100)    NOT NULL,
    payload      JSON            NOT NULL,
    created_at   DATETIME(6)     NOT NULL,
    CONSTRAINT pk_outbox_messages PRIMARY KEY (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_uca1400_ai_ci;
