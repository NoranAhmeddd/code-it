-- =============================================================================
-- Migration 005: Problem Editorials (Up)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    IF OBJECT_ID(N'dbo.problem_editorials', N'U') IS NULL
    BEGIN
        CREATE TABLE dbo.problem_editorials (
            editorial_id     BIGINT IDENTITY(1,1)
                CONSTRAINT pk_problem_editorials PRIMARY KEY,
            problem_id       BIGINT NOT NULL
                CONSTRAINT fk_problem_editorials_problem
                FOREIGN KEY REFERENCES dbo.problems(problem_id) ON DELETE CASCADE,
            author_id        BIGINT NOT NULL
                CONSTRAINT fk_problem_editorials_author
                FOREIGN KEY REFERENCES dbo.users(user_id) ON DELETE NO ACTION,
            title            NVARCHAR(255) NOT NULL,
            content          NVARCHAR(MAX) NOT NULL,
            time_complexity  NVARCHAR(120) NULL,
            space_complexity NVARCHAR(120) NULL,
            is_published     BIT NOT NULL
                CONSTRAINT df_problem_editorials_is_published DEFAULT (1),
            created_at       DATETIMEOFFSET NOT NULL
                CONSTRAINT df_problem_editorials_created_at DEFAULT SYSDATETIMEOFFSET(),
            updated_at       DATETIMEOFFSET NOT NULL
                CONSTRAINT df_problem_editorials_updated_at DEFAULT SYSDATETIMEOFFSET(),
            CONSTRAINT uq_problem_editorials_problem UNIQUE (problem_id)
        );

        CREATE INDEX idx_problem_editorials_author
            ON dbo.problem_editorials (author_id, updated_at DESC);
    END

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
