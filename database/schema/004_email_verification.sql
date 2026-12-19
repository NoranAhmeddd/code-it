-- =============================================================================
-- Migration 004: Email Verification (Up)
-- Target: Microsoft SQL Server 2016+ / Azure SQL Database (T-SQL)
-- =============================================================================

SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET NOCOUNT ON;
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    IF COL_LENGTH(N'dbo.users', N'is_email_verified') IS NULL
    BEGIN
        ALTER TABLE dbo.users
            ADD is_email_verified BIT NOT NULL
                CONSTRAINT df_users_is_email_verified DEFAULT (0);
    END

    IF OBJECT_ID(N'dbo.email_verification_tokens', N'U') IS NULL
    BEGIN
        CREATE TABLE dbo.email_verification_tokens (
            token_id   BIGINT IDENTITY(1,1)
                CONSTRAINT pk_email_verification_tokens PRIMARY KEY,
            user_id    BIGINT NOT NULL
                CONSTRAINT fk_email_verification_tokens_user
                FOREIGN KEY REFERENCES dbo.users(user_id) ON DELETE CASCADE,
            token_hash NVARCHAR(64) NOT NULL
                CONSTRAINT uq_email_verification_tokens_token_hash UNIQUE,
            expires_at DATETIME2 NOT NULL,
            used_at    DATETIME2 NULL,
            created_at DATETIME2 NOT NULL
                CONSTRAINT df_email_verification_tokens_created_at DEFAULT SYSUTCDATETIME(),
            CONSTRAINT chk_email_verification_tokens_expiry
                CHECK (expires_at > created_at),
            CONSTRAINT chk_email_verification_tokens_used
                CHECK (used_at IS NULL OR used_at >= created_at)
        );

        CREATE INDEX idx_email_verification_tokens_user_active
            ON dbo.email_verification_tokens (user_id, expires_at DESC)
            WHERE used_at IS NULL;

        CREATE INDEX idx_email_verification_tokens_expires_at
            ON dbo.email_verification_tokens (expires_at);
    END

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
