CREATE TABLE IF NOT EXISTS accounts (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    username      VARCHAR(32)     NOT NULL,
    password_hash VARCHAR(100)    NOT NULL,
    nickname      VARCHAR(32)     NOT NULL DEFAULT '',
    avatar_url    VARCHAR(255)    NOT NULL DEFAULT '',
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS videos (
    id            BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    account_id    BIGINT UNSIGNED  NOT NULL,  -- 指向`accounts.id` ，用来查"这个人的作品"
    title         VARCHAR(128)     NOT NULL DEFAULT '', -- Feed 里那行文字
    play_url      VARCHAR(255)     NOT NULL, -- 视频文件路径，如`/storage/2026/12/abc.mp4`
    cover_url     VARCHAR(255)     NOT NULL DEFAULT '', -- 封面图路径，列表里先显示封面，点了才加载视频
    status        TINYINT UNSIGNED NOT NULL DEFAULT 0, -- 0 处理中 / 1 可播放 / 2 已删除。Feed 只查`status=1`
    like_count    BIGINT UNSIGNED  NOT NULL DEFAULT 0, -- 点赞数，冗余存着，避免每次`COUNT(*)`
    comment_count BIGINT UNSIGNED  NOT NULL DEFAULT 0,
    created_at    DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_created_at_id (created_at, id),
    KEY idx_account_id (account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS likes (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    video_id   BIGINT UNSIGNED NOT NULL,
    account_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_video_account (video_id, account_id),
    KEY idx_account_id (account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;


CREATE TABLE IF NOT EXISTS comments (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    video_id   BIGINT UNSIGNED NOT NULL,
    account_id BIGINT UNSIGNED NOT NULL,
    content    VARCHAR(500)    NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_video_id_id (video_id, id),
    KEY idx_account_id (account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;


CREATE TABLE IF NOT EXISTS follows (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    follower_id BIGINT UNSIGNED NOT NULL,
    followee_id BIGINT UNSIGNED NOT NULL,
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_follower_followee (follower_id, followee_id),
    KEY idx_followee_follower (followee_id, follower_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS outbox (
    id            BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    event_type    VARCHAR(32)      NOT NULL,
    payload       JSON             NOT NULL,
    status        TINYINT UNSIGNED NOT NULL DEFAULT 0,
    retry_count   INT UNSIGNED     NOT NULL DEFAULT 0,
    next_retry_at DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    created_at    DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_status_next_retry (status, next_retry_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS outbox (
    id            BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    event_type    VARCHAR(32)      NOT NULL,
    payload       JSON             NOT NULL,
    status        TINYINT UNSIGNED NOT NULL DEFAULT 0,
    retry_count   INT UNSIGNED     NOT NULL DEFAULT 0,
    next_retry_at DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    created_at    DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_status_next_retry (status, next_retry_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS notifications (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    receiver_id BIGINT UNSIGNED NOT NULL, -- 谁收到通知（被赞的人、视频作者）
    actor_id    BIGINT UNSIGNED NOT NULL, -- 谁触发的（点赞的人、评论的人）
    type        TINYINT UNSIGNED NOT NULL, -- 1 点赞 / 2 评论 / 3 关注
    target_id   BIGINT UNSIGNED NOT NULL DEFAULT 0, -- 指向的对象：点赞/评论时是`video_id` ，关注时是"关注者 id"
    is_read     TINYINT UNSIGNED NOT NULL DEFAULT 0,
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_receiver_id_id (receiver_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;