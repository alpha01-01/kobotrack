-- KoboTC restore drill validation script
-- Usage:
--   sqlcmd -S <server> -d <restored_db_name> -i tools/scripts/restore_drill_validate.sql

SET NOCOUNT ON;

PRINT '=== KoboTC Restore Drill Validation ===';
PRINT 'Database: ' + DB_NAME();
PRINT 'Timestamp: ' + CONVERT(VARCHAR(30), GETDATE(), 126);

IF OBJECT_ID('schools') IS NULL OR
   OBJECT_ID('users') IS NULL OR
   OBJECT_ID('payments') IS NULL OR
   OBJECT_ID('obligations') IS NULL OR
   OBJECT_ID('allocations') IS NULL
BEGIN
    RAISERROR('Required tables missing in restored database.', 16, 1);
    RETURN;
END

SELECT 'schools' AS table_name, COUNT(*) AS row_count FROM schools
UNION ALL
SELECT 'users', COUNT(*) FROM users
UNION ALL
SELECT 'payments', COUNT(*) FROM payments
UNION ALL
SELECT 'obligations', COUNT(*) FROM obligations
UNION ALL
SELECT 'allocations', COUNT(*) FROM allocations;

PRINT 'Validation script completed.';

