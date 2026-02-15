-- ============================================================================
-- Migration 002 FIX: Address failed steps from migration_002_abstract_model
-- Run after migration_002 (or re-run migration_002 first if DB was restored).
-- ============================================================================

USE KoboTC;
GO

-- ============================================================================
-- 1. Add organization_type to schools (if missing)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('schools') AND name = 'organization_type')
BEGIN
    ALTER TABLE schools ADD organization_type VARCHAR(20) NOT NULL DEFAULT 'school';
    PRINT 'Added organization_type to schools';
END
GO
IF NOT EXISTS (SELECT * FROM sys.objects WHERE name = 'chk_schools_org_type' AND type = 'C')
BEGIN
    ALTER TABLE schools ADD CONSTRAINT chk_schools_org_type CHECK (organization_type IN ('school', 'business'));
    PRINT 'Added chk_schools_org_type';
END
GO
IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_schools_org_type' AND object_id = OBJECT_ID('schools'))
BEGIN
    CREATE INDEX idx_schools_org_type ON schools(organization_type);
    PRINT 'Added idx_schools_org_type';
END
GO

-- ============================================================================
-- 2. Ledger: disable ALL triggers, update account_id/obligation_id, re-enable
-- ============================================================================
DISABLE TRIGGER ALL ON ledger;
GO

IF EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_ledger_account')
BEGIN
    ALTER TABLE ledger DROP CONSTRAINT fk_ledger_account;
    PRINT 'Dropped ledger FK';
END
GO

-- Update ledger.account_id from student_id to account_id
IF EXISTS (SELECT * FROM sys.tables WHERE name = 'accounts')
BEGIN
    UPDATE l
    SET l.account_id = a.id
    FROM ledger l
    INNER JOIN accounts a ON a.legacy_student_id = l.account_id
    WHERE a.legacy_student_id IS NOT NULL;
    PRINT 'Updated ledger.account_id to accounts.id';
END
GO

IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_ledger_account')
BEGIN
    ALTER TABLE ledger ADD CONSTRAINT fk_ledger_account FOREIGN KEY (account_id) REFERENCES accounts(id);
    PRINT 'Added ledger FK to accounts';
END
GO

-- 3a. Add obligation_id to ledger (if missing) - still with triggers disabled
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('ledger') AND name = 'obligation_id')
BEGIN
    ALTER TABLE ledger ADD obligation_id INT NULL;
    PRINT 'Added obligation_id to ledger';
END
GO
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('ledger') AND name = 'obligation_id')
BEGIN
    UPDATE ledger SET obligation_id = charge_id WHERE charge_id IS NOT NULL AND obligation_id IS NULL;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_ledger_obligation')
        ALTER TABLE ledger ADD CONSTRAINT fk_ledger_obligation FOREIGN KEY (obligation_id) REFERENCES obligations(id);
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_ledger_obligation' AND object_id = OBJECT_ID('ledger'))
        CREATE INDEX idx_ledger_obligation ON ledger(obligation_id);
    PRINT 'Backfilled ledger.obligation_id';
END
GO

-- Re-enable all ledger triggers
ENABLE TRIGGER ALL ON ledger;
GO

-- ============================================================================
-- 4. Parent_sessions: add account_id if missing, backfill, drop student_id
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('parent_sessions') AND name = 'account_id')
BEGIN
    ALTER TABLE parent_sessions ADD account_id INT NULL;
    PRINT 'Added account_id to parent_sessions';
END
GO
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('parent_sessions') AND name = 'account_id')
   AND EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('parent_sessions') AND name = 'student_id')
BEGIN
    UPDATE ps SET ps.account_id = a.id
    FROM parent_sessions ps
    INNER JOIN accounts a ON a.legacy_student_id = ps.student_id;
    ALTER TABLE parent_sessions ALTER COLUMN account_id INT NOT NULL;
    DECLARE @fk NVARCHAR(128);
    SELECT @fk = name FROM sys.foreign_keys 
        WHERE parent_object_id = OBJECT_ID('parent_sessions') AND referenced_object_id = OBJECT_ID('students');
    IF @fk IS NOT NULL
        EXEC('ALTER TABLE parent_sessions DROP CONSTRAINT ' + @fk);
    IF EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_parent_sessions_student' AND object_id = OBJECT_ID('parent_sessions'))
        DROP INDEX idx_parent_sessions_student ON parent_sessions;
    ALTER TABLE parent_sessions DROP COLUMN student_id;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_parent_sessions_account')
        ALTER TABLE parent_sessions ADD CONSTRAINT fk_parent_sessions_account FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE;
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_parent_sessions_account' AND object_id = OBJECT_ID('parent_sessions'))
        CREATE INDEX idx_parent_sessions_account ON parent_sessions(account_id);
    PRINT 'Switched parent_sessions to account_id';
END
GO

-- ============================================================================
-- 5. Recreate views
-- ============================================================================
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_student_balances')
    DROP VIEW vw_student_balances;
GO
CREATE VIEW vw_student_balances AS
SELECT 
    a.id,
    a.school_id,
    a.account_code AS student_id,
    a.first_name,
    a.last_name,
    a.phone_number,
    a.contact_phone AS parent_phone,
    a.class_name,
    ISNULL(SUM(l.debit), 0) AS total_charges,
    ISNULL(SUM(l.credit), 0) AS total_payments,
    ISNULL(SUM(l.debit) - SUM(l.credit), 0) AS balance,
    a.created_at,
    a.updated_at
FROM accounts a
LEFT JOIN ledger l ON a.id = l.account_id
WHERE a.account_type = 'student'
GROUP BY a.id, a.school_id, a.account_code, a.first_name, a.last_name, a.phone_number, 
         a.contact_phone, a.class_name, a.created_at, a.updated_at;
GO

IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_charge_details')
    DROP VIEW vw_charge_details;
GO
CREATE VIEW vw_charge_details AS
SELECT 
    o.id,
    o.obligation_code AS charge_id,
    o.account_id AS student_id,
    a.first_name + ' ' + a.last_name AS student_name,
    o.amount AS charge_amount,
    o.description,
    o.term,
    o.status,
    ISNULL(SUM(al.amount), 0) AS allocated_amount,
    o.amount - ISNULL(SUM(al.amount), 0) AS balance,
    o.created_at
FROM obligations o
INNER JOIN accounts a ON o.account_id = a.id
LEFT JOIN allocations al ON o.id = al.obligation_id
GROUP BY o.id, o.obligation_code, o.account_id, a.first_name, a.last_name, 
         o.amount, o.description, o.term, o.status, o.created_at;
GO

PRINT 'Migration 002 fix completed.';
GO
