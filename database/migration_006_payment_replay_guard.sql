-- ============================================================================
-- Migration 006: Payment replay guard
-- Enforce provider+transaction_ref uniqueness across all schools.
-- ============================================================================

USE KoboTC;
GO

IF NOT EXISTS (
    SELECT 1
    FROM sys.indexes
    WHERE name = 'uq_payments_provider_transaction_ref'
      AND object_id = OBJECT_ID('payments')
)
BEGIN
    IF EXISTS (
        SELECT provider, transaction_ref
        FROM payments
        GROUP BY provider, transaction_ref
        HAVING COUNT(*) > 1
    )
    BEGIN
        RAISERROR('Cannot create uq_payments_provider_transaction_ref: duplicate provider+transaction_ref rows exist.', 16, 1);
        RETURN;
    END

    CREATE UNIQUE INDEX uq_payments_provider_transaction_ref
        ON payments(provider, transaction_ref);

    PRINT 'Created uq_payments_provider_transaction_ref';
END
GO

PRINT 'Migration 006 complete';
GO

