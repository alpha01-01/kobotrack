-- ============================================================================
-- Migration 002: Abstract model (accounts + obligations) for Schools + SMEs
-- Run on existing DB after migration_001_schools. New installs: see schema.sql.
-- ============================================================================

USE KoboTC;
GO

-- ============================================================================
-- 1. Add organization_type to schools (separate batches so column is visible)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('schools') AND name = 'organization_type')
BEGIN
    ALTER TABLE schools ADD organization_type VARCHAR(20) NOT NULL DEFAULT 'school';
    PRINT 'Added organization_type column to schools';
END
GO
IF NOT EXISTS (SELECT * FROM sys.objects WHERE name = 'chk_schools_org_type' AND type = 'C')
BEGIN
    ALTER TABLE schools ADD CONSTRAINT chk_schools_org_type CHECK (organization_type IN ('school', 'business'));
END
GO
IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_schools_org_type' AND object_id = OBJECT_ID('schools'))
BEGIN
    CREATE INDEX idx_schools_org_type ON schools(organization_type);
END
GO

-- ============================================================================
-- 2. Create accounts table (replaces students conceptually; students remain for now)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'accounts')
BEGIN
    CREATE TABLE accounts (
        id INT IDENTITY(1,1) PRIMARY KEY,
        school_id INT NOT NULL,
        account_type VARCHAR(20) NOT NULL DEFAULT 'student' CHECK (account_type IN ('student', 'customer')),
        account_code VARCHAR(50) NOT NULL,
        first_name NVARCHAR(100) NOT NULL,
        last_name NVARCHAR(100) NOT NULL,
        phone_number VARCHAR(20) NULL,
        contact_phone VARCHAR(20) NULL,
        class_name NVARCHAR(50) NULL,
        legacy_student_id INT NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_accounts_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE,
        CONSTRAINT uq_accounts_school_code UNIQUE (school_id, account_code)
    );
    CREATE INDEX idx_accounts_school ON accounts(school_id);
    CREATE INDEX idx_accounts_type ON accounts(account_type);
    CREATE INDEX idx_accounts_contact_phone ON accounts(contact_phone);
    CREATE INDEX idx_accounts_legacy_student ON accounts(legacy_student_id);
    PRINT 'Created accounts table';
END
GO

-- ============================================================================
-- 3. Migrate students -> accounts
-- ============================================================================
IF EXISTS (SELECT * FROM sys.tables WHERE name = 'accounts') AND EXISTS (SELECT * FROM sys.tables WHERE name = 'students')
   AND NOT EXISTS (SELECT 1 FROM accounts)
BEGIN
    SET IDENTITY_INSERT accounts OFF;
    INSERT INTO accounts (school_id, account_type, account_code, first_name, last_name, phone_number, contact_phone, class_name, legacy_student_id, created_at, updated_at)
    SELECT school_id, 'student', student_id, first_name, last_name, phone_number, parent_phone, class_name, id, created_at, updated_at
    FROM students;
    PRINT 'Migrated students to accounts';
END
GO

-- ============================================================================
-- 4. Create obligations table (replaces charges conceptually)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'obligations')
BEGIN
    CREATE TABLE obligations (
        id INT IDENTITY(1,1) PRIMARY KEY,
        account_id INT NOT NULL,
        obligation_code VARCHAR(50) NOT NULL,
        amount DECIMAL(18,2) NOT NULL CHECK (amount > 0),
        description NVARCHAR(255) NOT NULL,
        term NVARCHAR(50) NULL,
        due_date DATE NULL,
        status VARCHAR(50) NOT NULL DEFAULT 'unallocated'
            CHECK (status IN ('unallocated', 'partially_allocated', 'allocated')),
        legacy_charge_id INT NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_obligations_account FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
        CONSTRAINT uq_obligations_code UNIQUE (obligation_code)
    );
    CREATE INDEX idx_obligations_account ON obligations(account_id);
    CREATE INDEX idx_obligations_status ON obligations(status);
    CREATE INDEX idx_obligations_term ON obligations(term);
    CREATE INDEX idx_obligations_legacy_charge ON obligations(legacy_charge_id);
    PRINT 'Created obligations table';
END
GO

-- ============================================================================
-- 5. Migrate charges -> obligations (preserve id so allocations.charge_id = obligations.id)
-- ============================================================================
IF EXISTS (SELECT * FROM sys.tables WHERE name = 'obligations') AND EXISTS (SELECT * FROM sys.tables WHERE name = 'charges')
   AND NOT EXISTS (SELECT 1 FROM obligations)
BEGIN
    SET IDENTITY_INSERT obligations ON;
    INSERT INTO obligations (id, account_id, obligation_code, amount, description, term, due_date, status, legacy_charge_id, created_at)
    SELECT c.id,
           (SELECT TOP 1 a.id FROM accounts a WHERE a.legacy_student_id = c.student_id),
           c.charge_id, c.amount, c.description, c.term, NULL, c.status, c.id, c.created_at
    FROM charges c;
    SET IDENTITY_INSERT obligations OFF;
    PRINT 'Migrated charges to obligations';
END
GO

-- ============================================================================
-- 6. Add obligation_id to allocations; backfill
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('allocations') AND name = 'obligation_id')
BEGIN
    ALTER TABLE allocations ADD obligation_id INT NULL;
    PRINT 'Added obligation_id to allocations';
END
GO
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('allocations') AND name = 'obligation_id')
BEGIN
    UPDATE a SET a.obligation_id = a.charge_id FROM allocations a WHERE a.obligation_id IS NULL AND a.charge_id IS NOT NULL;
    ALTER TABLE allocations ALTER COLUMN obligation_id INT NOT NULL;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_allocations_obligation')
        ALTER TABLE allocations ADD CONSTRAINT fk_allocations_obligation FOREIGN KEY (obligation_id) REFERENCES obligations(id);
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_allocations_obligation' AND object_id = OBJECT_ID('allocations'))
        CREATE INDEX idx_allocations_obligation ON allocations(obligation_id);
    PRINT 'Backfilled allocations.obligation_id';
END
GO

-- ============================================================================
-- 7. Ledger: point account_id to accounts (disable ALL triggers for UPDATE)
-- ============================================================================
DISABLE TRIGGER ALL ON ledger;
GO
IF EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_ledger_account')
BEGIN
    ALTER TABLE ledger DROP CONSTRAINT fk_ledger_account;
    PRINT 'Dropped ledger FK to students';
END
GO
-- Update ledger.account_id from student_id to account_id (via legacy_student_id)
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

-- ============================================================================
-- 8. Add obligation_id to ledger; backfill
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('ledger') AND name = 'obligation_id')
BEGIN
    ALTER TABLE ledger ADD obligation_id INT NULL;
    PRINT 'Added obligation_id column to ledger';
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
ENABLE TRIGGER ALL ON ledger;
GO

-- ============================================================================
-- 9. Parent_sessions: switch to account_id (drop student_id FK and column)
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
    IF EXISTS (SELECT * FROM sys.foreign_keys WHERE parent_object_id = OBJECT_ID('parent_sessions') AND referenced_object_id = OBJECT_ID('students'))
        ALTER TABLE parent_sessions DROP CONSTRAINT fk_parent_sessions_student;
    ALTER TABLE parent_sessions DROP COLUMN student_id;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_parent_sessions_account')
        ALTER TABLE parent_sessions ADD CONSTRAINT fk_parent_sessions_account FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE;
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_parent_sessions_account' AND object_id = OBJECT_ID('parent_sessions'))
        CREATE INDEX idx_parent_sessions_account ON parent_sessions(account_id);
    PRINT 'Switched parent_sessions to account_id';
END
GO

-- ============================================================================
-- 10. Recreate views to use accounts and obligations (ledger now points to accounts)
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

PRINT 'Migration 002 (abstract model) completed.';
PRINT 'Views recreated to use accounts/obligations. Backend can keep using students/charges APIs (views provide compatibility).';
GO
