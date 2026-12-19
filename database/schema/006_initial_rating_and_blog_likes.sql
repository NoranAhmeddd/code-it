-- =============================================================================
-- Migration 006: Initial Rating Default (0) & Blog / Comment Likes (Up)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    -- 1. Ensure new profiles default to rating = 0 and max_rating = 0 (Unrated)
    DECLARE @ratingDefault sysname;
    SELECT @ratingDefault = dc.name
    FROM sys.default_constraints dc
    INNER JOIN sys.columns c
        ON c.object_id = dc.parent_object_id AND c.column_id = dc.parent_column_id
    WHERE dc.parent_object_id = OBJECT_ID(N'dbo.users')
      AND c.name = N'rating';

    IF @ratingDefault IS NOT NULL
        EXEC(N'ALTER TABLE dbo.users DROP CONSTRAINT [' + @ratingDefault + N']');

    ALTER TABLE dbo.users
        ADD CONSTRAINT df_users_rating DEFAULT (0) FOR rating;

    DECLARE @maxRatingDefault sysname;
    SELECT @maxRatingDefault = dc.name
    FROM sys.default_constraints dc
    INNER JOIN sys.columns c
        ON c.object_id = dc.parent_object_id AND c.column_id = dc.parent_column_id
    WHERE dc.parent_object_id = OBJECT_ID(N'dbo.users')
      AND c.name = N'max_rating';

    IF @maxRatingDefault IS NOT NULL
        EXEC(N'ALTER TABLE dbo.users DROP CONSTRAINT [' + @maxRatingDefault + N']');

    ALTER TABLE dbo.users
        ADD CONSTRAINT df_users_max_rating DEFAULT (0) FOR max_rating;

    -- 2. Blog likes table (prevents duplicate likes per user per blog)
    IF OBJECT_ID(N'dbo.blog_likes', N'U') IS NULL
    BEGIN
        CREATE TABLE dbo.blog_likes (
            blog_id    BIGINT NOT NULL
                CONSTRAINT fk_blog_likes_blog
                FOREIGN KEY REFERENCES dbo.blogs(blog_id) ON DELETE CASCADE,
            user_id    BIGINT NOT NULL
                CONSTRAINT fk_blog_likes_user
                FOREIGN KEY REFERENCES dbo.users(user_id) ON DELETE NO ACTION,
            created_at DATETIMEOFFSET NOT NULL
                CONSTRAINT df_blog_likes_created_at DEFAULT SYSDATETIMEOFFSET(),
            CONSTRAINT pk_blog_likes PRIMARY KEY (blog_id, user_id)
        );

        CREATE INDEX idx_blog_likes_user ON dbo.blog_likes (user_id, blog_id);
    END

    -- 3. Blog comment likes table (prevents duplicate likes per user per comment)
    IF OBJECT_ID(N'dbo.blog_comment_likes', N'U') IS NULL
    BEGIN
        CREATE TABLE dbo.blog_comment_likes (
            comment_id BIGINT NOT NULL
                CONSTRAINT fk_blog_comment_likes_comment
                FOREIGN KEY REFERENCES dbo.blog_comments(comment_id) ON DELETE CASCADE,
            user_id    BIGINT NOT NULL
                CONSTRAINT fk_blog_comment_likes_user
                FOREIGN KEY REFERENCES dbo.users(user_id) ON DELETE NO ACTION,
            created_at DATETIMEOFFSET NOT NULL
                CONSTRAINT df_blog_comment_likes_created_at DEFAULT SYSDATETIMEOFFSET(),
            CONSTRAINT pk_blog_comment_likes PRIMARY KEY (comment_id, user_id)
        );

        CREATE INDEX idx_blog_comment_likes_user ON dbo.blog_comment_likes (user_id, comment_id);
    END

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
