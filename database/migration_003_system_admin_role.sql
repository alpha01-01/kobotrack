-- ============================================================================
-- Migration 003: Allow system_admin in users.role constraint
-- ============================================================================

USE KoboTC;
GO

DECLARE @dropSql NVARCHAR(MAX) = N'';

SELECT @dropSql = @dropSql + N'ALTER TABLE users DROP CONSTRAINT [' + cc.name + N'];'
FROM sys.check_constraints cc
INNER JOIN sys.columns c
	ON c.object_id = cc.parent_object_id
	AND c.column_id = cc.parent_column_id
WHERE cc.parent_object_id = OBJECT_ID('users')
  AND c.name = 'role';

IF (@dropSql <> N'')
BEGIN
	EXEC sp_executesql @dropSql;
	PRINT 'Dropped existing users.role CHECK constraints';
END
GO

ALTER TABLE users
ADD CONSTRAINT chk_users_role
CHECK (role IN ('system_admin', 'admin', 'accountant', 'viewer'));
GO

PRINT 'Migration 003 complete: users.role now allows system_admin';
GO

