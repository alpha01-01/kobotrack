-- ============================================================================
-- Migration 001: Multi-School Support - Add schools table and school_id columns
-- Run this on an EXISTING database. For new installs, schema.sql includes schools.
-- ============================================================================

USE KoboTC;
GO

-- ============================================================================
-- 1. Create schools table if not exists
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'schools')
BEGIN
    CREATE TABLE schools (
        id INT IDENTITY(1,1) PRIMARY KEY,
        school_id VARCHAR(50) NOT NULL UNIQUE,
        name NVARCHAR(255) NOT NULL,
        short_name NVARCHAR(100) NULL,
        address NVARCHAR(500) NULL,
        phone VARCHAR(20) NULL,
        is_active BIT NOT NULL DEFAULT 1,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        updated_at DATETIME2 NOT NULL DEFAULT GETDATE()
    );
    CREATE INDEX idx_schools_school_id ON schools(school_id);
    CREATE INDEX idx_schools_active ON schools(is_active);
    PRINT 'Created schools table';
END
GO

-- ============================================================================
-- 2. Insert default school if no schools exist
-- ============================================================================
IF NOT EXISTS (SELECT 1 FROM schools)
BEGIN
    SET IDENTITY_INSERT schools ON;
    INSERT INTO schools (id, school_id, name, short_name, is_active)
    VALUES (1, 'SCHdefault', N'Default School', N'Default', 1);
    SET IDENTITY_INSERT schools OFF;
    PRINT 'Inserted default school';
END
GO

-- ============================================================================
-- 3. Add school_id to users (if column missing)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('users') AND name = 'school_id')
BEGIN
    ALTER TABLE users ADD school_id INT NULL;
    PRINT 'Added school_id to users';
END
GO
-- Backfill and enforce (separate batch so school_id is known to the parser)
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('users') AND name = 'school_id')
BEGIN
    UPDATE users SET school_id = (SELECT TOP 1 id FROM schools ORDER BY id) WHERE school_id IS NULL;
    ALTER TABLE users ALTER COLUMN school_id INT NOT NULL;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_users_school')
        ALTER TABLE users ADD CONSTRAINT fk_users_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE;
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_users_school' AND object_id = OBJECT_ID('users'))
        CREATE INDEX idx_users_school ON users(school_id);
END
GO

-- ============================================================================
-- 4. Add school_id to students (if column missing)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('students') AND name = 'school_id')
BEGIN
    ALTER TABLE students ADD school_id INT NULL;
    PRINT 'Added school_id to students';
END
GO
-- Backfill and enforce (separate batch so school_id is known to the parser)
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('students') AND name = 'school_id')
BEGIN
    UPDATE students SET school_id = (SELECT TOP 1 id FROM schools ORDER BY id) WHERE school_id IS NULL;
    ALTER TABLE students ALTER COLUMN school_id INT NOT NULL;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_students_school')
        ALTER TABLE students ADD CONSTRAINT fk_students_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE;
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_students_school' AND object_id = OBJECT_ID('students'))
        CREATE INDEX idx_students_school ON students(school_id);
END
GO

-- ============================================================================
-- 5. Add school_id to payments (if column missing)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('payments') AND name = 'school_id')
BEGIN
    ALTER TABLE payments ADD school_id INT NULL;
    PRINT 'Added school_id to payments';
END
GO
-- Backfill and enforce (separate batch so school_id is known to the parser)
IF EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('payments') AND name = 'school_id')
BEGIN
    UPDATE payments SET school_id = (SELECT TOP 1 id FROM schools ORDER BY id) WHERE school_id IS NULL;
    ALTER TABLE payments ALTER COLUMN school_id INT NOT NULL;
    IF NOT EXISTS (SELECT * FROM sys.foreign_keys WHERE name = 'fk_payments_school')
        ALTER TABLE payments ADD CONSTRAINT fk_payments_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE;
    IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_payments_school' AND object_id = OBJECT_ID('payments'))
        CREATE INDEX idx_payments_school ON payments(school_id);
END
GO

-- ============================================================================
-- 6. Recreate views to include school_id where applicable
-- ============================================================================
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_student_balances')
BEGIN
    DROP VIEW vw_student_balances;
END
GO
CREATE VIEW vw_student_balances AS
SELECT 
    s.id,
    s.school_id,
    s.student_id,
    s.first_name,
    s.last_name,
    s.phone_number,
    s.parent_phone,
    s.class_name,
    ISNULL(SUM(l.debit), 0) AS total_charges,
    ISNULL(SUM(l.credit), 0) AS total_payments,
    ISNULL(SUM(l.debit) - SUM(l.credit), 0) AS balance,
    s.created_at,
    s.updated_at
FROM students s
LEFT JOIN ledger l ON s.id = l.account_id
GROUP BY s.id, s.school_id, s.student_id, s.first_name, s.last_name, s.phone_number, 
         s.parent_phone, s.class_name, s.created_at, s.updated_at;
GO

-- vw_payment_details: add school_id
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_payment_details')
BEGIN
    DROP VIEW vw_payment_details;
END
GO
CREATE VIEW vw_payment_details AS
SELECT 
    p.id,
    p.school_id,
    p.payment_id,
    p.transaction_ref,
    p.amount AS payment_amount,
    p.sender_name,
    p.sender_phone,
    p.reference,
    p.provider,
    p.payment_date,
    p.status,
    ISNULL(SUM(a.amount), 0) AS allocated_amount,
    p.amount - ISNULL(SUM(a.amount), 0) AS remaining,
    p.created_at,
    p.import_batch
FROM payments p
LEFT JOIN allocations a ON p.id = a.payment_id
GROUP BY p.id, p.school_id, p.payment_id, p.transaction_ref, p.amount, p.sender_name, 
         p.sender_phone, p.reference, p.provider, p.payment_date, p.status, 
         p.created_at, p.import_batch;
GO

PRINT 'Migration 001 (schools) completed.';
GO
