-- ============================================================================
-- SEED DATA: Default users
-- ============================================================================
PRINT 'Seeding default users...';

-- Check if users already exist
IF NOT EXISTS (SELECT * FROM users WHERE email IN ('admin@kobotrack.com', 'accountant@kobotrack.com'))
BEGIN
    -- Note: These are placeholder hashes. Run seed_users.go to create proper hashes
    INSERT INTO users (user_id, email, password_hash, full_name, role, is_active)
    VALUES 
        ('USRseed001', 'admin@kobotrack.com', 'PLACEHOLDER_HASH', 'System Administrator', 'admin', 1),
        ('USRseed002', 'accountant@kobotrack.com', 'PLACEHOLDER_HASH', 'School Accountant', 'accountant', 1);
    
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

IF NOT EXISTS (SELECT * FROM students WHERE student_id LIKE 'STUseed%')
BEGIN
    INSERT INTO students (student_id, first_name, last_name, phone_number, parent_phone, class_name)
    VALUES 
        ('STUseed001', 'Kwame', 'Mensah', '0241234567', '0241234567', 'Primary 6'),
        ('STUseed002', 'Akosua', 'Boateng', NULL, '0541234568', 'Primary 5'),
        ('STUseed003', 'Kofi', 'Asante', '0271234569', '0271234569', 'Primary 6'),
        ('STUseed004', 'Ama', 'Owusu', NULL, '0201234570', 'JHS 1'),
        ('STUseed005', 'Yaw', 'Adjei', '0551234571', '0551234571', 'JHS 2');
    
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

IF NOT EXISTS (SELECT * FROM charges WHERE charge_id LIKE 'CHGseed%')
BEGIN
    DECLARE @student1 INT = (SELECT id FROM students WHERE student_id = 'STUseed001');
    DECLARE @student2 INT = (SELECT id FROM students WHERE student_id = 'STUseed002');
    DECLARE @student3 INT = (SELECT id FROM students WHERE student_id = 'STUseed003');
    DECLARE @student4 INT = (SELECT id FROM students WHERE student_id = 'STUseed004');
    DECLARE @student5 INT = (SELECT id FROM students WHERE student_id = 'STUseed005');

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

IF NOT EXISTS (SELECT * FROM payments WHERE payment_id LIKE 'PAYseed%')
BEGIN
    INSERT INTO payments (payment_id, transaction_ref, amount, sender_name, sender_phone, reference, provider, payment_date, status)
    VALUES 
        ('PAYseed001', 'MTN123456789', 1200.00, 'Kwame Mensah', '0241234567', 'Tuition', 'MTN', DATEADD(day, -2, GETDATE()), 'unmatched'),
        ('PAYseed002', 'VOD987654321', 1200.00, 'Akosua Boateng', '0541234568', 'School Fees', 'VODAFONE', DATEADD(day, -1, GETDATE()), 'unmatched'),
        ('PAYseed003', 'ATG456789123', 600.00, 'Kofi Asante', '0271234569', 'Part Payment', 'AIRTELTIGO', GETDATE(), 'unmatched'),
        ('PAYseed004', 'MTN111222333', 1500.00, 'Ama Owusu Parent', '0201234570', 'Term 1', 'MTN', GETDATE(), 'unmatched');

    PRINT '  ✓ Created 4 sample payments (ready for reconciliation testing)';
END
ELSE
BEGIN
    PRINT '  ✓ Sample payments already exist, skipping seed';
END
GO