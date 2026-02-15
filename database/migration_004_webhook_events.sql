-- ============================================================================
-- Migration 004: Webhook replay ledger
-- ============================================================================

USE KoboTC;
GO

IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'webhook_events')
BEGIN
    CREATE TABLE webhook_events (
        id INT IDENTITY(1,1) PRIMARY KEY,
        provider VARCHAR(50) NOT NULL,
        event_key VARCHAR(255) NOT NULL,
        status VARCHAR(20) NOT NULL
            CHECK (status IN ('processing', 'processed', 'failed')),
        attempts INT NOT NULL DEFAULT 1,
        first_seen_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        last_seen_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        processed_at DATETIME2 NULL,
        last_request_id VARCHAR(100) NULL,
        last_ip_address VARCHAR(64) NULL,
        last_payload NVARCHAR(MAX) NULL,
        error_message NVARCHAR(1000) NULL,
        CONSTRAINT uq_webhook_events_provider_event UNIQUE (provider, event_key)
    );

    CREATE INDEX idx_webhook_events_status ON webhook_events(status);
    CREATE INDEX idx_webhook_events_last_seen ON webhook_events(last_seen_at);
    PRINT 'Created webhook_events table';
END
GO

PRINT 'Migration 004 complete';
GO

