-- =============================================================================
-- CodeArena Competitive Programming Arena - Database Schema (Microsoft SQL Server / T-SQL)
-- =============================================================================
-- Target engine: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- Scope: Competitive programming arena only (education/LMS tables excluded).
-- Synchronized with: docs/SW_tables2.drawio
-- Note: Secondary foreign keys that would create multiple cascade paths in
--       SQL Server use ON DELETE NO ACTION.
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRANSACTION;

-- -----------------------------------------------------------------------------
-- 1. ROLES & USERS
-- -----------------------------------------------------------------------------

CREATE TABLE roles (
    role_id   INT IDENTITY(1,1) PRIMARY KEY,
    role_name NVARCHAR(30) NOT NULL UNIQUE
);

CREATE TABLE users (
    user_id            BIGINT IDENTITY(1,1) PRIMARY KEY,
    role_id            INT NOT NULL REFERENCES roles(role_id) ON UPDATE CASCADE ON DELETE NO ACTION,
    username           NVARCHAR(50) NOT NULL UNIQUE,
    email              NVARCHAR(255) NOT NULL UNIQUE,
    password_hash      NVARCHAR(255) NOT NULL,
    is_active          BIT NOT NULL DEFAULT 1,
    rating             INT NOT NULL DEFAULT 1500,
    max_rating         INT NOT NULL DEFAULT 1500,
    contribution_score INT NOT NULL DEFAULT 0,
    created_at         DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at         DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    last_login         DATETIMEOFFSET NULL,
    CONSTRAINT chk_users_rating_non_negative CHECK (rating >= 0 AND max_rating >= 0)
);

CREATE INDEX idx_users_rating_desc ON users (rating DESC) WHERE is_active = 1;
CREATE INDEX idx_users_role_id ON users (role_id);

CREATE TABLE user_profiles (
    user_id            BIGINT PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    display_name       NVARCHAR(100) NULL,
    avatar_url         NVARCHAR(MAX) NULL,
    country_code       VARCHAR(5) NULL,
    university         NVARCHAR(150) NULL,
    bio                NVARCHAR(MAX) NULL,
    github_url         NVARCHAR(255) NULL,
    codeforces_handle  NVARCHAR(50) NULL,
    hide_friends_added BIT NOT NULL DEFAULT 0,
    hide_who_added_me  BIT NOT NULL DEFAULT 0,
    created_at         DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at         DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET()
);

CREATE INDEX idx_user_profiles_country ON user_profiles (country_code);

CREATE TABLE friendships (
    friendship_id BIGINT IDENTITY(1,1) PRIMARY KEY,
    requester_id  BIGINT NOT NULL REFERENCES users(user_id) ON DELETE NO ACTION,
    receiver_id   BIGINT NOT NULL REFERENCES users(user_id) ON DELETE NO ACTION,
    status        VARCHAR(20) NOT NULL DEFAULT 'accepted',
    created_at    DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    accepted_at   DATETIMEOFFSET NULL,
    CONSTRAINT uq_friendships_pair UNIQUE (requester_id, receiver_id),
    CONSTRAINT chk_friendships_no_self CHECK (requester_id <> receiver_id),
    CONSTRAINT chk_friendships_status CHECK (status IN ('pending', 'accepted', 'rejected', 'blocked'))
);

CREATE INDEX idx_friendships_requester ON friendships (requester_id, status);
CREATE INDEX idx_friendships_receiver ON friendships (receiver_id, status);

-- -----------------------------------------------------------------------------
-- 2. PROBLEMS, TAGS, EXAMPLES & TEST CASES
-- -----------------------------------------------------------------------------

CREATE TABLE problems (
    problem_id        BIGINT IDENTITY(1,1) PRIMARY KEY,
    problem_code      VARCHAR(30) NOT NULL UNIQUE,
    slug              NVARCHAR(255) NOT NULL UNIQUE,
    title             NVARCHAR(255) NOT NULL,
    statement         NVARCHAR(MAX) NOT NULL,
    input_format      NVARCHAR(MAX) NULL,
    output_format     NVARCHAR(MAX) NULL,
    constraints       NVARCHAR(MAX) NULL,
    difficulty_rating INT NULL,
    target_division   NVARCHAR(30) NULL,
    time_limit_ms     INT NOT NULL DEFAULT 2000,
    memory_limit_mb   INT NOT NULL DEFAULT 256,
    created_by        BIGINT NOT NULL REFERENCES users(user_id) ON DELETE NO ACTION,
    status            VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at        DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at        DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CONSTRAINT chk_problems_difficulty CHECK (difficulty_rating IS NULL OR (difficulty_rating >= 800 AND difficulty_rating <= 3500)),
    CONSTRAINT chk_problems_limits CHECK (time_limit_ms > 0 AND memory_limit_mb > 0),
    CONSTRAINT chk_problems_status CHECK (status IN ('draft', 'pending', 'approved', 'rejected', 'archived'))
);

CREATE INDEX idx_problems_status_rating ON problems (status, difficulty_rating);
CREATE INDEX idx_problems_created_by ON problems (created_by);

CREATE TABLE tags (
    tag_id   INT IDENTITY(1,1) PRIMARY KEY,
    tag_name NVARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE problem_tags (
    problem_id BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    tag_id     INT NOT NULL REFERENCES tags(tag_id) ON DELETE CASCADE,
    PRIMARY KEY (problem_id, tag_id)
);

CREATE INDEX idx_problem_tags_tag_id ON problem_tags (tag_id, problem_id);

CREATE TABLE problem_examples (
    example_id      BIGINT IDENTITY(1,1) PRIMARY KEY,
    problem_id      BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    input_data      NVARCHAR(MAX) NOT NULL,
    expected_output NVARCHAR(MAX) NOT NULL,
    explanation     NVARCHAR(MAX) NULL,
    display_order   INT NOT NULL DEFAULT 1,
    CONSTRAINT uq_problem_examples_order UNIQUE (problem_id, display_order),
    CONSTRAINT chk_problem_examples_order CHECK (display_order > 0)
);

CREATE TABLE test_cases (
    test_case_id    BIGINT IDENTITY(1,1) PRIMARY KEY,
    problem_id      BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    input_data      NVARCHAR(MAX) NOT NULL,
    expected_output NVARCHAR(MAX) NOT NULL,
    is_sample       BIT NOT NULL DEFAULT 0,
    is_hidden       BIT NOT NULL DEFAULT 1,
    points          INT NOT NULL DEFAULT 0,
    test_group      NVARCHAR(50) NULL,
    display_order   INT NOT NULL DEFAULT 1,
    CONSTRAINT uq_test_cases_order UNIQUE (problem_id, display_order),
    CONSTRAINT chk_test_cases_points CHECK (points >= 0),
    CONSTRAINT chk_test_cases_order CHECK (display_order > 0)
);

CREATE INDEX idx_test_cases_problem_id ON test_cases (problem_id, display_order);

-- -----------------------------------------------------------------------------
-- 3. PROGRAMMING LANGUAGES
-- -----------------------------------------------------------------------------

CREATE TABLE programming_languages (
    language_id      INT IDENTITY(1,1) PRIMARY KEY,
    language_name    NVARCHAR(50) NOT NULL UNIQUE,
    language_version NVARCHAR(50) NOT NULL,
    compiler_command NVARCHAR(MAX) NULL,
    is_enabled       BIT NOT NULL DEFAULT 1
);

-- -----------------------------------------------------------------------------
-- 4. CONTESTS & PARTICIPANTS
-- -----------------------------------------------------------------------------

CREATE TABLE contests (
    contest_id       BIGINT IDENTITY(1,1) PRIMARY KEY,
    contest_code     VARCHAR(30) NOT NULL UNIQUE,
    contest_name     NVARCHAR(255) NOT NULL,
    description      NVARCHAR(MAX) NULL,
    contest_type     NVARCHAR(30) NOT NULL,
    start_time       DATETIMEOFFSET NOT NULL,
    end_time         DATETIMEOFFSET NOT NULL,
    duration_minutes INT NOT NULL,
    is_rated         BIT NOT NULL DEFAULT 1,
    scoring_type     VARCHAR(20) NOT NULL DEFAULT 'ICPC',
    created_by       BIGINT NOT NULL REFERENCES users(user_id) ON DELETE NO ACTION,
    review_status    VARCHAR(20) NOT NULL DEFAULT 'pending',
    status           VARCHAR(20) NOT NULL DEFAULT 'upcoming',
    created_at       DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CONSTRAINT chk_contests_times CHECK (end_time > start_time AND duration_minutes > 0),
    CONSTRAINT chk_contests_scoring_type CHECK (scoring_type IN ('ICPC', 'IOI', 'CODEFORCES')),
    CONSTRAINT chk_contests_review_status CHECK (review_status IN ('pending', 'approved', 'rejected')),
    CONSTRAINT chk_contests_status CHECK (status IN ('upcoming', 'active', 'past', 'cancelled'))
);

CREATE INDEX idx_contests_review_lifecycle ON contests (review_status, status, start_time DESC);
CREATE INDEX idx_contests_created_by ON contests (created_by);

CREATE TABLE contest_problems (
    contest_id    BIGINT NOT NULL REFERENCES contests(contest_id) ON DELETE CASCADE,
    problem_id    BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE NO ACTION,
    problem_label VARCHAR(5) NOT NULL,
    display_order INT NOT NULL,
    max_score     INT NULL,
    PRIMARY KEY (contest_id, problem_id),
    CONSTRAINT uq_contest_problems_label UNIQUE (contest_id, problem_label),
    CONSTRAINT uq_contest_problems_order UNIQUE (contest_id, display_order),
    CONSTRAINT chk_contest_problems_order CHECK (display_order > 0),
    CONSTRAINT chk_contest_problems_max_score CHECK (max_score IS NULL OR max_score >= 0)
);

CREATE INDEX idx_contest_problems_problem_id ON contest_problems (problem_id);

CREATE TABLE contest_participants (
    participant_id  BIGINT IDENTITY(1,1) PRIMARY KEY,
    contest_id      BIGINT NOT NULL REFERENCES contests(contest_id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    registered_at   DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    final_rank      INT NULL,
    problems_solved INT NOT NULL DEFAULT 0,
    total_score     INT NOT NULL DEFAULT 0,
    penalty         INT NOT NULL DEFAULT 0,
    CONSTRAINT uq_contest_participants_user UNIQUE (contest_id, user_id),
    CONSTRAINT chk_contest_participants_non_neg CHECK (problems_solved >= 0 AND total_score >= 0 AND penalty >= 0)
);

CREATE INDEX idx_contest_participants_standings
    ON contest_participants (contest_id, problems_solved DESC, penalty ASC, total_score DESC);
CREATE INDEX idx_contest_participants_user_id ON contest_participants (user_id);

-- -----------------------------------------------------------------------------
-- 5. SUBMISSIONS & JUDGE TEST RESULTS
-- -----------------------------------------------------------------------------

CREATE TABLE submissions (
    submission_id     BIGINT IDENTITY(1,1) PRIMARY KEY,
    user_id           BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    problem_id        BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    contest_id        BIGINT NULL REFERENCES contests(contest_id) ON DELETE SET NULL,
    language_id       INT NOT NULL REFERENCES programming_languages(language_id) ON DELETE NO ACTION,
    source_code       NVARCHAR(MAX) NOT NULL,
    verdict           VARCHAR(30) NOT NULL DEFAULT 'QUEUE',
    execution_time_ms INT NULL,
    memory_used_kb    BIGINT NULL,
    passed_test_cases INT NOT NULL DEFAULT 0,
    total_test_cases  INT NOT NULL DEFAULT 0,
    submitted_at      DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    judged_at         DATETIMEOFFSET NULL,
    CONSTRAINT chk_submissions_verdict CHECK (
        verdict IN ('PENDING', 'QUEUE', 'JUDGING', 'AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'PE', 'SK')
    ),
    CONSTRAINT chk_submissions_metrics CHECK (
        (execution_time_ms IS NULL OR execution_time_ms >= 0)
        AND (memory_used_kb IS NULL OR memory_used_kb >= 0)
        AND passed_test_cases >= 0
        AND total_test_cases >= passed_test_cases
    )
);

CREATE INDEX idx_submissions_user_time ON submissions (user_id, submitted_at DESC);
CREATE INDEX idx_submissions_problem_time ON submissions (problem_id, submitted_at DESC);
CREATE INDEX idx_submissions_contest_user_problem ON submissions (contest_id, user_id, problem_id, submitted_at DESC)
    WHERE contest_id IS NOT NULL;
CREATE INDEX idx_submissions_verdict ON submissions (verdict);

CREATE TABLE submission_test_results (
    result_id         BIGINT IDENTITY(1,1) PRIMARY KEY,
    submission_id     BIGINT NOT NULL REFERENCES submissions(submission_id) ON DELETE CASCADE,
    test_case_id      BIGINT NOT NULL REFERENCES test_cases(test_case_id) ON DELETE NO ACTION,
    verdict           VARCHAR(30) NOT NULL,
    execution_time_ms INT NULL,
    memory_used_kb    BIGINT NULL,
    error_message     NVARCHAR(MAX) NULL,
    CONSTRAINT uq_submission_test_results_pair UNIQUE (submission_id, test_case_id),
    CONSTRAINT chk_submission_test_results_verdict CHECK (
        verdict IN ('PENDING', 'QUEUE', 'JUDGING', 'AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'PE', 'SK')
    )
);

CREATE INDEX idx_submission_test_results_submission ON submission_test_results (submission_id);

-- -----------------------------------------------------------------------------
-- 6. USER PROGRESS, BOOKMARKS, RATING HISTORY & DAILY ACTIVITY
-- -----------------------------------------------------------------------------

CREATE TABLE user_problem_progress (
    user_id         BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    problem_id      BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    attempt_count   INT NOT NULL DEFAULT 0,
    is_solved       BIT NOT NULL DEFAULT 0,
    first_solved_at DATETIMEOFFSET NULL,
    last_attempt_at DATETIMEOFFSET NULL,
    PRIMARY KEY (user_id, problem_id),
    CONSTRAINT chk_user_problem_progress_attempts CHECK (attempt_count >= 0)
);

CREATE INDEX idx_user_problem_progress_solved ON user_problem_progress (user_id, is_solved);

CREATE TABLE bookmarks (
    user_id    BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    problem_id BIGINT NOT NULL REFERENCES problems(problem_id) ON DELETE CASCADE,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    PRIMARY KEY (user_id, problem_id)
);

CREATE TABLE user_rating_history (
    history_id BIGINT IDENTITY(1,1) PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    contest_id BIGINT NOT NULL REFERENCES contests(contest_id) ON DELETE CASCADE,
    old_rating INT NOT NULL,
    new_rating INT NOT NULL,
    rank       INT NOT NULL,
    rated_at   DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CONSTRAINT uq_user_rating_history_contest UNIQUE (user_id, contest_id),
    CONSTRAINT chk_user_rating_history_rank CHECK (rank > 0)
);

CREATE INDEX idx_user_rating_history_user_time ON user_rating_history (user_id, rated_at ASC);

CREATE TABLE user_daily_activity (
    activity_id      BIGINT IDENTITY(1,1) PRIMARY KEY,
    user_id          BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    activity_date    DATE NOT NULL,
    submission_count INT NOT NULL DEFAULT 0,
    accepted_count   INT NOT NULL DEFAULT 0,
    problems_solved  INT NOT NULL DEFAULT 0,
    CONSTRAINT uq_user_daily_activity_date UNIQUE (user_id, activity_date),
    CONSTRAINT chk_user_daily_activity_counts CHECK (
        submission_count >= 0 AND accepted_count >= 0 AND problems_solved >= 0
    )
);

CREATE INDEX idx_user_daily_activity_user_date ON user_daily_activity (user_id, activity_date DESC);

-- -----------------------------------------------------------------------------
-- 7. COMMUNITY BLOGS, EDITORIALS & COMMENTS
-- -----------------------------------------------------------------------------

CREATE TABLE blogs (
    blog_id      BIGINT IDENTITY(1,1) PRIMARY KEY,
    author_id    BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    contest_id   BIGINT NULL REFERENCES contests(contest_id) ON DELETE SET NULL,
    title        NVARCHAR(255) NOT NULL,
    category     VARCHAR(30) NOT NULL,
    summary      NVARCHAR(MAX) NULL,
    content      NVARCHAR(MAX) NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',
    published_at DATETIMEOFFSET NULL,
    created_at   DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at   DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CONSTRAINT chk_blogs_category CHECK (
        category IN ('Editorials', 'Announcements', 'Tutorials', 'Platform', 'Community')
    ),
    CONSTRAINT chk_blogs_status CHECK (status IN ('pending', 'approved', 'rejected'))
);

CREATE INDEX idx_blogs_status_category_published ON blogs (status, category, published_at DESC);
CREATE INDEX idx_blogs_author ON blogs (author_id, created_at DESC);

CREATE TABLE blog_tags (
    blog_id BIGINT NOT NULL REFERENCES blogs(blog_id) ON DELETE CASCADE,
    tag_id  INT NOT NULL REFERENCES tags(tag_id) ON DELETE CASCADE,
    PRIMARY KEY (blog_id, tag_id)
);

CREATE INDEX idx_blog_tags_tag_id ON blog_tags (tag_id, blog_id);

CREATE TABLE blog_comments (
    comment_id    BIGINT IDENTITY(1,1) PRIMARY KEY,
    blog_id       BIGINT NOT NULL REFERENCES blogs(blog_id) ON DELETE CASCADE,
    user_id       BIGINT NOT NULL REFERENCES users(user_id) ON DELETE NO ACTION,
    content       NVARCHAR(MAX) NOT NULL,
    upvotes_count INT NOT NULL DEFAULT 0,
    created_at    DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    updated_at    DATETIMEOFFSET NOT NULL DEFAULT SYSDATETIMEOFFSET(),
    CONSTRAINT chk_blog_comments_upvotes CHECK (upvotes_count >= 0)
);

CREATE INDEX idx_blog_comments_blog_time ON blog_comments (blog_id, created_at DESC);

COMMIT TRANSACTION;
