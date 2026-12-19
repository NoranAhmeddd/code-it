-- =============================================================================
-- Migration 004: Email Verification (Down / Rollback)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    IF OBJECT_ID(N'dbo.email_verification_tokens', N'U') IS NOT NULL
    BEGIN
        DROP TABLE dbo.email_verification_tokens;
    END

    IF COL_LENGTH(N'dbo.users', N'is_email_verified') IS NOT NULL
    BEGIN
        DECLARE @dfName SYSNAME;
        SELECT @dfName = dc.name
        FROM sys.default_constraints dc
        INNER JOIN sys.columns c
            ON c.object_id = dc.parent_object_id
           AND c.column_id = dc.parent_column_id
        WHERE dc.parent_object_id = OBJECT_ID(N'dbo.users')
          AND c.name = N'is_email_verified';

        IF @dfName IS NOT NULL
        BEGIN
            EXEC(N'ALTER TABLE dbo.users DROP CONSTRAINT ' + QUOTENAME(@dfName) + N';');
        END

        ALTER TABLE dbo.users
            DROP COLUMN is_email_verified;
    END

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
