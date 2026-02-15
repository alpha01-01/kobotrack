-- ============================================================================
-- Migration 005: School branding fields (logo + theme colors)
-- ============================================================================

USE KoboTC;
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('schools') AND name = 'logo_url')
BEGIN
    ALTER TABLE schools ADD logo_url NVARCHAR(1000) NULL;
    PRINT 'Added schools.logo_url';
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('schools') AND name = 'primary_color')
BEGIN
    ALTER TABLE schools ADD primary_color VARCHAR(7) NULL;
    PRINT 'Added schools.primary_color';
END
GO

IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('schools') AND name = 'secondary_color')
BEGIN
    ALTER TABLE schools ADD secondary_color VARCHAR(7) NULL;
    PRINT 'Added schools.secondary_color';
END
GO

PRINT 'Migration 005 complete: school branding fields added.';
GO

