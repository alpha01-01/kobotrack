-- ============================================================================
-- KOBOTC - COMPLETE DATABASE SCHEMA
-- Financial Reconciliation System for Ghanaian Schools
-- SQL Server 2019+
-- ============================================================================

USE master;
GO

-- Create database if not exists
IF NOT EXISTS (SELECT * FROM sys.databases WHERE name = 'KoboTC')
BEGIN
    CREATE DATABASE KoboTC;
END
GO

USE KoboTC;
GO

-- ============================================================================
-- TABLE: schools (multi-tenant)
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
        logo_url NVARCHAR(1000) NULL,
        primary_color VARCHAR(7) NULL,
        secondary_color VARCHAR(7) NULL,
        is_active BIT NOT NULL DEFAULT 1,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        updated_at DATETIME2 NOT NULL DEFAULT GETDATE()
    );
    CREATE INDEX idx_schools_school_id ON schools(school_id);
    CREATE INDEX idx_schools_active ON schools(is_active);
END
GO

-- Seed default school (for new installs; migration handles existing)
IF NOT EXISTS (SELECT 1 FROM schools)
BEGIN
    INSERT INTO schools (school_id, name, short_name, is_active)
    VALUES ('SCHdefault', 'Default School', 'Default', 1);
END
GO

-- ============================================================================
-- TABLE: users
-- Stores system users (admin, accountant, viewer) per school
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'users')
BEGIN
    CREATE TABLE users (
        id INT IDENTITY(1,1) PRIMARY KEY,
        school_id INT NOT NULL,
        user_id VARCHAR(50) NOT NULL,
        email VARCHAR(255) NOT NULL,
        password_hash VARCHAR(255) NOT NULL,
        full_name VARCHAR(255) NOT NULL,
        role VARCHAR(50) NOT NULL CHECK (role IN ('admin', 'accountant', 'viewer')),
        is_active BIT NOT NULL DEFAULT 1,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        last_login DATETIME2 NULL,
        CONSTRAINT fk_users_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE,
        CONSTRAINT uq_users_school_email UNIQUE (school_id, email)
    );

    CREATE INDEX idx_users_email ON users(email);
    CREATE INDEX idx_users_role ON users(role);
    CREATE INDEX idx_users_school ON users(school_id);
END
GO

-- ============================================================================
-- TABLE: sessions
-- Stores active user sessions (JWT tokens)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'sessions')
BEGIN
    CREATE TABLE sessions (
        id INT IDENTITY(1,1) PRIMARY KEY,
        session_id VARCHAR(100) NOT NULL UNIQUE,
        user_id INT NOT NULL,
        token VARCHAR(500) NOT NULL UNIQUE,
        expires_at DATETIME2 NOT NULL,
        last_activity DATETIME2 NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
    );

    CREATE INDEX idx_sessions_token ON sessions(token);
    CREATE INDEX idx_sessions_user ON sessions(user_id);
    CREATE INDEX idx_sessions_expires ON sessions(expires_at);
END
GO

-- ============================================================================
-- TABLE: parent_sessions
-- Stores parent portal sessions (token-based)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'parent_sessions')
BEGIN
    CREATE TABLE parent_sessions (
        id INT IDENTITY(1,1) PRIMARY KEY,
        session_id VARCHAR(100) NOT NULL UNIQUE,
        student_id INT NOT NULL,
        parent_phone VARCHAR(20) NOT NULL,
        token VARCHAR(500) NOT NULL UNIQUE,
        expires_at DATETIME2 NOT NULL,
        last_activity DATETIME2 NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_parent_sessions_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
    );

    CREATE INDEX idx_parent_sessions_token ON parent_sessions(token);
    CREATE INDEX idx_parent_sessions_student ON parent_sessions(student_id);
    CREATE INDEX idx_parent_sessions_expires ON parent_sessions(expires_at);
END
GO

-- ============================================================================
-- TABLE: audit_log
-- Tracks all system actions for security and compliance
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'audit_log')
BEGIN
    CREATE TABLE audit_log (
        id INT IDENTITY(1,1) PRIMARY KEY,
        user_id INT NULL,
        action VARCHAR(100) NOT NULL,
        entity_type VARCHAR(50) NULL,
        entity_id VARCHAR(50) NULL,
        details NVARCHAR(MAX) NULL,
        ip_address VARCHAR(50) NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_audit_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
    );

    CREATE INDEX idx_audit_user ON audit_log(user_id);
    CREATE INDEX idx_audit_action ON audit_log(action);
    CREATE INDEX idx_audit_created ON audit_log(created_at);
END
GO

-- ============================================================================
-- TABLE: students
-- Stores student information per school
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'students')
BEGIN
    CREATE TABLE students (
        id INT IDENTITY(1,1) PRIMARY KEY,
        school_id INT NOT NULL,
        student_id VARCHAR(50) NOT NULL,
        first_name VARCHAR(100) NOT NULL,
        last_name VARCHAR(100) NOT NULL,
        phone_number VARCHAR(20) NULL,
        parent_phone VARCHAR(20) NOT NULL,
        class_name VARCHAR(50) NOT NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        updated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_students_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE,
        CONSTRAINT uq_students_school_student_id UNIQUE (school_id, student_id)
    );

    CREATE INDEX idx_students_parent_phone ON students(parent_phone);
    CREATE INDEX idx_students_class ON students(class_name);
    CREATE INDEX idx_students_name ON students(last_name, first_name);
    CREATE INDEX idx_students_school ON students(school_id);
END
GO

-- ============================================================================
-- TABLE: charges
-- Stores financial charges (tuition, fees, etc.)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'charges')
BEGIN
    CREATE TABLE charges (
        id INT IDENTITY(1,1) PRIMARY KEY,
        charge_id VARCHAR(50) NOT NULL UNIQUE,
        student_id INT NOT NULL,
        amount DECIMAL(18,2) NOT NULL CHECK (amount > 0),
        description VARCHAR(255) NOT NULL,
        term VARCHAR(50) NOT NULL,
        status VARCHAR(50) NOT NULL DEFAULT 'unallocated' 
            CHECK (status IN ('unallocated', 'partially_allocated', 'allocated')),
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_charges_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
    );

    CREATE INDEX idx_charges_student ON charges(student_id);
    CREATE INDEX idx_charges_status ON charges(status);
    CREATE INDEX idx_charges_term ON charges(term);
    CREATE INDEX idx_charges_created ON charges(created_at);
END
GO

-- ============================================================================
-- TABLE: payments
-- Stores MoMo payments per school
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'payments')
BEGIN
    CREATE TABLE payments (
        id INT IDENTITY(1,1) PRIMARY KEY,
        school_id INT NOT NULL,
        payment_id VARCHAR(50) NOT NULL,
        transaction_ref VARCHAR(100) NOT NULL,
        amount DECIMAL(18,2) NOT NULL CHECK (amount > 0),
        sender_name VARCHAR(255) NULL,
        sender_phone VARCHAR(20) NULL,
        reference VARCHAR(255) NULL,
        provider VARCHAR(50) NOT NULL CHECK (provider IN ('MTN', 'VODAFONE', 'AIRTELTIGO')),
        payment_date DATETIME2 NOT NULL,
        status VARCHAR(50) NOT NULL DEFAULT 'unmatched' 
            CHECK (status IN ('unmatched', 'partially_allocated', 'allocated')),
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        import_batch VARCHAR(50) NULL,
        CONSTRAINT fk_payments_school FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE,
        CONSTRAINT uq_payments_school_transaction_ref UNIQUE (school_id, transaction_ref),
        CONSTRAINT uq_payments_provider_transaction_ref UNIQUE (provider, transaction_ref)
    );

    CREATE INDEX idx_payments_transaction_ref ON payments(transaction_ref);
    CREATE INDEX idx_payments_status ON payments(status);
    CREATE INDEX idx_payments_provider ON payments(provider);
    CREATE INDEX idx_payments_date ON payments(payment_date);
    CREATE INDEX idx_payments_sender_phone ON payments(sender_phone);
    CREATE INDEX idx_payments_school ON payments(school_id);
END
GO

-- ============================================================================
-- TABLE: allocations
-- Links payments to charges (many-to-many)
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'allocations')
BEGIN
    CREATE TABLE allocations (
        id INT IDENTITY(1,1) PRIMARY KEY,
        allocation_id VARCHAR(50) NOT NULL UNIQUE,
        payment_id INT NOT NULL,
        charge_id INT NOT NULL,
        amount DECIMAL(18,2) NOT NULL CHECK (amount > 0),
        allocated_by VARCHAR(255) NOT NULL,
        allocated_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_allocations_payment FOREIGN KEY (payment_id) REFERENCES payments(id),
        CONSTRAINT fk_allocations_charge FOREIGN KEY (charge_id) REFERENCES charges(id)
    );

    CREATE INDEX idx_allocations_payment ON allocations(payment_id);
    CREATE INDEX idx_allocations_charge ON allocations(charge_id);
    CREATE INDEX idx_allocations_date ON allocations(allocated_at);
END
GO

-- ============================================================================
-- TABLE: payment_credits (reserved for later: overpayment/credit balance)
-- Not yet used by application logic; table kept for future implementation.
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'payment_credits')
BEGIN
    CREATE TABLE payment_credits (
        id INT IDENTITY(1,1) PRIMARY KEY,
        payment_id INT NOT NULL,
        student_id INT NOT NULL,
        amount DECIMAL(18,2) NOT NULL CHECK (amount > 0),
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_payment_credits_payment FOREIGN KEY (payment_id) REFERENCES payments(id),
        CONSTRAINT fk_payment_credits_student FOREIGN KEY (student_id) REFERENCES students(id)
    );

    CREATE INDEX idx_payment_credits_payment ON payment_credits(payment_id);
    CREATE INDEX idx_payment_credits_student ON payment_credits(student_id);
END
GO

-- ============================================================================
-- TABLE: ledger (APPEND-ONLY, IMMUTABLE)
-- Double-entry bookkeeping ledger for all transactions
-- ============================================================================
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'ledger')
BEGIN
    CREATE TABLE ledger (
        id INT IDENTITY(1,1) PRIMARY KEY,
        entry_id VARCHAR(50) NOT NULL UNIQUE,
        entry_type VARCHAR(50) NOT NULL CHECK (entry_type IN ('charge', 'payment', 'allocation')),
        account_id INT NOT NULL, -- student_id
        charge_id INT NULL,
        payment_id INT NULL,
        allocation_id INT NULL,
        debit DECIMAL(18,2) NOT NULL DEFAULT 0 CHECK (debit >= 0),
        credit DECIMAL(18,2) NOT NULL DEFAULT 0 CHECK (credit >= 0),
        balance DECIMAL(18,2) NOT NULL,
        description VARCHAR(500) NOT NULL,
        created_at DATETIME2 NOT NULL DEFAULT GETDATE(),
        CONSTRAINT fk_ledger_account FOREIGN KEY (account_id) REFERENCES students(id),
        CONSTRAINT fk_ledger_charge FOREIGN KEY (charge_id) REFERENCES charges(id),
        CONSTRAINT fk_ledger_payment FOREIGN KEY (payment_id) REFERENCES payments(id),
        CONSTRAINT fk_ledger_allocation FOREIGN KEY (allocation_id) REFERENCES allocations(id),
        CONSTRAINT chk_ledger_debit_or_credit CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))
    );

    CREATE INDEX idx_ledger_account ON ledger(account_id);
    CREATE INDEX idx_ledger_created ON ledger(created_at);
    CREATE INDEX idx_ledger_type ON ledger(entry_type);
END
GO

-- ============================================================================
-- TRIGGER: Prevent ledger modifications (immutability)
-- ============================================================================
IF EXISTS (SELECT * FROM sys.triggers WHERE name = 'trg_ledger_immutable')
    DROP TRIGGER trg_ledger_immutable;
GO

CREATE TRIGGER trg_ledger_immutable
ON ledger
INSTEAD OF UPDATE, DELETE
AS
BEGIN
    RAISERROR ('Ledger entries are immutable. Updates and deletes are not allowed.', 16, 1);
    ROLLBACK TRANSACTION;
END
GO

-- ============================================================================
-- VIEW: vw_student_balances
-- Calculated student balances from ledger
-- ============================================================================
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_student_balances')
    DROP VIEW vw_student_balances;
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

-- ============================================================================
-- VIEW: vw_charge_details
-- Charges with allocated amounts
-- ============================================================================
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_charge_details')
    DROP VIEW vw_charge_details;
GO

CREATE VIEW vw_charge_details AS
SELECT 
    c.id,
    c.charge_id,
    c.student_id,
    s.first_name + ' ' + s.last_name AS student_name,
    c.amount AS charge_amount,
    c.description,
    c.term,
    c.status,
    ISNULL(SUM(a.amount), 0) AS allocated_amount,
    c.amount - ISNULL(SUM(a.amount), 0) AS balance,
    c.created_at
FROM charges c
INNER JOIN students s ON c.student_id = s.id
LEFT JOIN allocations a ON c.id = a.charge_id
GROUP BY c.id, c.charge_id, c.student_id, s.first_name, s.last_name, 
         c.amount, c.description, c.term, c.status, c.created_at;
GO

-- ============================================================================
-- VIEW: vw_payment_details
-- Payments with allocated amounts
-- ============================================================================
IF EXISTS (SELECT * FROM sys.views WHERE name = 'vw_payment_details')
    DROP VIEW vw_payment_details;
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

-- ============================================================================
-- SEED DATA: Default users
-- ============================================================================
PRINT 'Seeding default users...';

-- Check if users already exist (per default school)
DECLARE @SeedSchoolId INT = (SELECT TOP 1 id FROM schools WHERE school_id = 'SCHdefault');
IF NOT EXISTS (SELECT * FROM users WHERE school_id = @SeedSchoolId AND email IN ('admin@kobotrack.com', 'accountant@kobotrack.com'))
BEGIN
    INSERT INTO users (school_id, user_id, email, password_hash, full_name, role, is_active)
    VALUES 
        (@SeedSchoolId, 'USRseed001', 'admin@kobotrack.com', 'PLACEHOLDER_HASH', 'System Administrator', 'admin', 1),
        (@SeedSchoolId, 'USRseed002', 'accountant@kobotrack.com', 'PLACEHOLDER_HASH', 'School Accountant', 'accountant', 1);
    
    PRINT '  ⚠️  WARNING: Default users created with placeholder passwords!';
    PRINT '  ⚠️  RUN seed_users.go to set proper password hashes!';
END
ELSE
BEGIN
    PRINT '  ✓ Users already exist, skipping seed';
END
GO

-- ============================================================================
-- SEED DATA: Sample students (for testing)
-- ============================================================================
PRINT 'Seeding sample students...';

DECLARE @StudentSchoolId INT = (SELECT TOP 1 id FROM schools WHERE school_id = 'SCHdefault');
IF NOT EXISTS (SELECT * FROM students WHERE school_id = @StudentSchoolId AND student_id LIKE 'STUseed%')
BEGIN
    INSERT INTO students (school_id, student_id, first_name, last_name, phone_number, parent_phone, class_name)
    VALUES 
        (@StudentSchoolId, 'STUseed001', 'Kwame', 'Mensah', '0241234567', '0241234567', 'Primary 6'),
        (@StudentSchoolId, 'STUseed002', 'Akosua', 'Boateng', NULL, '0541234568', 'Primary 5'),
        (@StudentSchoolId, 'STUseed003', 'Kofi', 'Asante', '0271234569', '0271234569', 'Primary 6'),
        (@StudentSchoolId, 'STUseed004', 'Ama', 'Owusu', NULL, '0201234570', 'JHS 1'),
        (@StudentSchoolId, 'STUseed005', 'Yaw', 'Adjei', '0551234571', '0551234571', 'JHS 2');
    
    PRINT '  ✓ Created 5 sample students';
END
ELSE
BEGIN
    PRINT '  ✓ Sample students already exist, skipping seed';
END
GO

-- ============================================================================
-- SEED DATA: Sample charges
-- ============================================================================
PRINT 'Seeding sample charges...';

DECLARE @ChargeSchoolId INT = (SELECT TOP 1 id FROM schools WHERE school_id = 'SCHdefault');
IF NOT EXISTS (SELECT * FROM charges WHERE charge_id LIKE 'CHGseed%')
BEGIN
    DECLARE @student1 INT = (SELECT id FROM students WHERE school_id = @ChargeSchoolId AND student_id = 'STUseed001');
    DECLARE @student2 INT = (SELECT id FROM students WHERE school_id = @ChargeSchoolId AND student_id = 'STUseed002');
    DECLARE @student3 INT = (SELECT id FROM students WHERE school_id = @ChargeSchoolId AND student_id = 'STUseed003');
    DECLARE @student4 INT = (SELECT id FROM students WHERE school_id = @ChargeSchoolId AND student_id = 'STUseed004');
    DECLARE @student5 INT = (SELECT id FROM students WHERE school_id = @ChargeSchoolId AND student_id = 'STUseed005');

    INSERT INTO charges (charge_id, student_id, amount, description, term, status)
    VALUES 
        ('CHGseed001', @student1, 1200.00, 'Tuition Fee - Term 1', '2025-T1', 'unallocated'),
        ('CHGseed002', @student2, 1200.00, 'Tuition Fee - Term 1', '2025-T1', 'unallocated'),
        ('CHGseed003', @student3, 1200.00, 'Tuition Fee - Term 1', '2025-T1', 'unallocated'),
        ('CHGseed004', @student4, 1500.00, 'Tuition Fee - Term 1', '2025-T1', 'unallocated'),
        ('CHGseed005', @student5, 1500.00, 'Tuition Fee - Term 1', '2025-T1', 'unallocated');

    -- Create corresponding ledger entries (debit = charge)
    INSERT INTO ledger (entry_id, entry_type, account_id, charge_id, debit, credit, balance, description)
    SELECT 
        'LEDseed' + RIGHT('000' + CAST(ROW_NUMBER() OVER (ORDER BY id) AS VARCHAR), 3),
        'charge',
        student_id,
        id,
        amount,
        0,
        amount,
        'Charge: ' + description
    FROM charges WHERE charge_id LIKE 'CHGseed%';

    PRINT '  ✓ Created 5 sample charges with ledger entries';
END
ELSE
BEGIN
    PRINT '  ✓ Sample charges already exist, skipping seed';
END
GO

-- ============================================================================
-- SEED DATA: Sample payments
-- ============================================================================
PRINT 'Seeding sample payments...';

DECLARE @PaymentSchoolId INT = (SELECT TOP 1 id FROM schools WHERE school_id = 'SCHdefault');
IF NOT EXISTS (SELECT * FROM payments WHERE school_id = @PaymentSchoolId AND payment_id LIKE 'PAYseed%')
BEGIN
    INSERT INTO payments (school_id, payment_id, transaction_ref, amount, sender_name, sender_phone, reference, provider, payment_date, status)
    VALUES 
        (@PaymentSchoolId, 'PAYseed001', 'MTN123456789', 1200.00, 'Kwame Mensah', '0241234567', 'Tuition', 'MTN', DATEADD(day, -2, GETDATE()), 'unmatched'),
        (@PaymentSchoolId, 'PAYseed002', 'VOD987654321', 1200.00, 'Akosua Boateng', '0541234568', 'School Fees', 'VODAFONE', DATEADD(day, -1, GETDATE()), 'unmatched'),
        (@PaymentSchoolId, 'PAYseed003', 'ATG456789123', 600.00, 'Kofi Asante', '0271234569', 'Part Payment', 'AIRTELTIGO', GETDATE(), 'unmatched'),
        (@PaymentSchoolId, 'PAYseed004', 'MTN111222333', 1500.00, 'Ama Owusu Parent', '0201234570', 'Term 1', 'MTN', GETDATE(), 'unmatched');

    PRINT '  ✓ Created 4 sample payments (ready for reconciliation testing)';
END
ELSE
BEGIN
    PRINT '  ✓ Sample payments already exist, skipping seed';
END
GO

-- ============================================================================
-- DATABASE STATISTICS
-- ============================================================================
PRINT '';
PRINT '============================================================================';
PRINT 'DATABASE SETUP COMPLETE!';
PRINT '============================================================================';
PRINT '';
PRINT 'Tables created:';
SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME;
PRINT '';
PRINT 'Views created:';
SELECT TABLE_NAME FROM INFORMATION_SCHEMA.VIEWS ORDER BY TABLE_NAME;
PRINT '';
PRINT 'Sample data counts:';
PRINT '  Students: ' + CAST((SELECT COUNT(*) FROM students) AS VARCHAR);
PRINT '  Charges:  ' + CAST((SELECT COUNT(*) FROM charges) AS VARCHAR);
PRINT '  Payments: ' + CAST((SELECT COUNT(*) FROM payments) AS VARCHAR);
PRINT '  Ledger:   ' + CAST((SELECT COUNT(*) FROM ledger) AS VARCHAR);
PRINT '';
PRINT '⚠️  IMPORTANT: Run seed_users.go to create proper password hashes!';
PRINT '';
PRINT 'Next steps:';
PRINT '  1. Run: go run seed_users.go';
PRINT '  2. Run: go run main.go';
PRINT '  3. Login at http://localhost:3000';
PRINT '============================================================================';
GO
