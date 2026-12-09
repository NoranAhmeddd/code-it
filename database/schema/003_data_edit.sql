
SELECT problem_id, problem_code, title, status
FROM dbo.problems
ORDER BY problem_id;


SELECT s.submission_id, u.username, p.title,
       s.verdict, s.language_id
FROM dbo.submissions s
JOIN dbo.users u ON s.user_id = u.user_id
JOIN dbo.problems p ON s.problem_id = p.problem_id;




-- Verify
SELECT
    language_id,
    language_name,
    language_version,
    is_enabled
FROM dbo.programming_languages
ORDER BY language_id;




BEGIN TRANSACTION;

-- Disable all languages
UPDATE dbo.programming_languages
SET is_enabled = 0;

-- Enable only C++, Python, and Java
UPDATE dbo.programming_languages
SET is_enabled = 1
WHERE language_name IN ('C++', 'Python', 'Java');

-- Verify
SELECT
    language_id,
    language_name,
    language_version,
    is_enabled
FROM dbo.programming_languages
ORDER BY language_id;

COMMIT TRANSACTION;


--- Count submissions for each programming language
SELECT
    pl.language_id,
    pl.language_name,
    COUNT(s.submission_id) AS submission_count
FROM dbo.programming_languages pl
LEFT JOIN dbo.submissions s
    ON pl.language_id = s.language_id
WHERE pl.language_name NOT IN ('C++', 'Python', 'Java')
GROUP BY pl.language_id, pl.language_name;


--- Delete all submissions that are not in C++, Python, or Java
BEGIN TRY
    BEGIN TRANSACTION;

    -- 1. Delete test results belonging to JavaScript submissions
    DELETE str
    FROM dbo.submission_test_results str
    INNER JOIN dbo.submissions s
        ON str.submission_id = s.submission_id
    INNER JOIN dbo.programming_languages pl
        ON s.language_id = pl.language_id
    WHERE pl.language_name = 'JavaScript';

    -- 2. Delete JavaScript submissions
    DELETE s
    FROM dbo.submissions s
    INNER JOIN dbo.programming_languages pl
        ON s.language_id = pl.language_id
    WHERE pl.language_name = 'JavaScript';

    -- 3. Delete JavaScript and C
    DELETE FROM dbo.programming_languages
    WHERE language_name IN ('JavaScript', 'C');

    COMMIT TRANSACTION;

    PRINT 'JavaScript submissions and JavaScript/C languages deleted successfully.';

END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;

    THROW;
END CATCH;



SELECT *
FROM dbo.programming_languages;

SELECT
    pl.language_name,
    COUNT(s.submission_id) AS submission_count
FROM dbo.programming_languages pl
LEFT JOIN dbo.submissions s
    ON pl.language_id = s.language_id
GROUP BY pl.language_name;