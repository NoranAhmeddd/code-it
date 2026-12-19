-- =============================================================================
-- Migration 006: Initial Rating Default & Blog / Comment Likes (Down)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    IF OBJECT_ID(N'dbo.blog_comment_likes', N'U') IS NOT NULL
        DROP TABLE dbo.blog_comment_likes;

    IF OBJECT_ID(N'dbo.blog_likes', N'U') IS NOT NULL
        DROP TABLE dbo.blog_likes;

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
