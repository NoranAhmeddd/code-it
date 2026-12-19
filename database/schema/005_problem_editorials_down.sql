-- =============================================================================
-- Migration 005: Problem Editorials (Down / Rollback)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    IF OBJECT_ID(N'dbo.problem_editorials', N'U') IS NOT NULL
    BEGIN
        DROP TABLE dbo.problem_editorials;
    END

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
