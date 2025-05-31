# Database Schema Documentation

This document provides comprehensive documentation of the DACA API database schema, including table structures, relationships, indexes, and constraints.

## Database Overview

The DACA API uses PostgreSQL 13+ as the primary database. The schema is designed to support contract analysis, user management, file storage, and audit capabilities.

### Key Design Principles

- **Normalization**: Proper normalization to reduce data redundancy
- **Referential Integrity**: Foreign key constraints to maintain data consistency
- **Performance**: Strategic indexing for query optimization
- **Auditability**: Comprehensive audit trails and timestamps
- **Scalability**: Design supports horizontal scaling and partitioning

## Schema Diagrams

### Entity Relationship Diagram

```mermaid
erDiagram
    users ||--o{ contracts : creates
    users ||--o{ user_sessions : has
    users ||--o{ refresh_tokens : has
    users ||--o{ audit_logs : creates
    
    contracts ||--o{ contract_versions : has
    contracts ||--o{ contract_comparisons : compares
    contracts ||--o{ customer_supplier_pairs : contains
    contracts ||--o{ problematic_contracts : flagged_as
    contracts ||--o{ dumping_contracts : identified_as
    contracts ||--o{ contract_files : stores
    
    contract_comparisons ||--o{ contract_changes : contains
    customer_supplier_pairs ||--o{ pair_analysis : analyzed_in
    
    files ||--o{ contract_files : referenced_in
    
    users {
        uuid id PK
        string email UK
        string password_hash
        string first_name
        string last_name
        string role
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }
    
    contracts {
        uuid id PK
        uuid created_by FK
        string title
        string contract_number
        string contract_type
        text description
        decimal value
        string currency
        date start_date
        date end_date
        string status
        timestamp created_at
        timestamp updated_at
    }
```

## Core Tables

### Users Table

Stores user account information and authentication data.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMP NULL,
    last_login TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_is_active ON users(is_active);
CREATE INDEX idx_users_created_at ON users(created_at);

-- Constraints
ALTER TABLE users ADD CONSTRAINT chk_users_email 
    CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');
ALTER TABLE users ADD CONSTRAINT chk_users_role 
    CHECK (role IN ('admin', 'manager', 'analyst', 'viewer'));
```

### Contracts Table

Central table for contract information.

```sql
CREATE TABLE contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by UUID NOT NULL REFERENCES users(id),
    title VARCHAR(500) NOT NULL,
    contract_number VARCHAR(100) UNIQUE,
    contract_type VARCHAR(100),
    description TEXT,
    value DECIMAL(15,2),
    currency VARCHAR(3) DEFAULT 'USD',
    customer_name VARCHAR(255),
    supplier_name VARCHAR(255),
    start_date DATE,
    end_date DATE,
    status VARCHAR(50) DEFAULT 'draft',
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_contracts_created_by ON contracts(created_by);
CREATE INDEX idx_contracts_contract_number ON contracts(contract_number);
CREATE INDEX idx_contracts_contract_type ON contracts(contract_type);
CREATE INDEX idx_contracts_status ON contracts(status);
CREATE INDEX idx_contracts_customer_name ON contracts(customer_name);
CREATE INDEX idx_contracts_supplier_name ON contracts(supplier_name);
CREATE INDEX idx_contracts_dates ON contracts(start_date, end_date);
CREATE INDEX idx_contracts_created_at ON contracts(created_at);
CREATE INDEX idx_contracts_metadata ON contracts USING GIN(metadata);

-- Constraints
ALTER TABLE contracts ADD CONSTRAINT chk_contracts_status 
    CHECK (status IN ('draft', 'active', 'completed', 'cancelled', 'expired'));
ALTER TABLE contracts ADD CONSTRAINT chk_contracts_currency 
    CHECK (currency IN ('USD', 'EUR', 'GBP', 'JPY', 'CAD', 'AUD'));
ALTER TABLE contracts ADD CONSTRAINT chk_contracts_date_order 
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date);
```

### Contract Versions Table

Tracks different versions of contracts for change management.

```sql
CREATE TABLE contract_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    version_number VARCHAR(20) NOT NULL,
    title VARCHAR(500) NOT NULL,
    content TEXT,
    file_path VARCHAR(1000),
    file_size BIGINT,
    file_hash VARCHAR(64),
    changes_summary TEXT,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_contract_versions_contract_id ON contract_versions(contract_id);
CREATE INDEX idx_contract_versions_version ON contract_versions(contract_id, version_number);
CREATE INDEX idx_contract_versions_created_by ON contract_versions(created_by);
CREATE INDEX idx_contract_versions_created_at ON contract_versions(created_at);
CREATE INDEX idx_contract_versions_file_hash ON contract_versions(file_hash);

-- Constraints
CREATE UNIQUE INDEX idx_contract_versions_unique 
    ON contract_versions(contract_id, version_number);
```

## Authentication Tables

### Refresh Tokens Table

Manages JWT refresh tokens for secure authentication.

```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    revoked_at TIMESTAMP NULL,
    device_info TEXT,
    ip_address INET
);

-- Indexes
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
CREATE INDEX idx_refresh_tokens_ip_address ON refresh_tokens(ip_address);

-- Unique constraint for active tokens
CREATE UNIQUE INDEX idx_refresh_tokens_active 
    ON refresh_tokens(user_id, token_hash) 
    WHERE revoked_at IS NULL;
```

### User Sessions Table

Tracks active user sessions for security monitoring.

```sql
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) NOT NULL,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    is_active BOOLEAN DEFAULT true
);

-- Indexes
CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_token ON user_sessions(session_token);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX idx_user_sessions_last_activity ON user_sessions(last_activity);
CREATE INDEX idx_user_sessions_ip_address ON user_sessions(ip_address);
```

## Contract Analysis Tables

### Contract Comparisons Table

Stores contract diff analysis results.

```sql
CREATE TABLE contract_comparisons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_contract_id UUID NOT NULL REFERENCES contracts(id),
    modified_contract_id UUID NOT NULL REFERENCES contracts(id),
    comparison_type VARCHAR(50) NOT NULL DEFAULT 'full',
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    total_changes INTEGER DEFAULT 0,
    critical_changes INTEGER DEFAULT 0,
    risk_level VARCHAR(20),
    analysis_results JSONB,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP NULL
);

-- Indexes
CREATE INDEX idx_contract_comparisons_original ON contract_comparisons(original_contract_id);
CREATE INDEX idx_contract_comparisons_modified ON contract_comparisons(modified_contract_id);
CREATE INDEX idx_contract_comparisons_created_by ON contract_comparisons(created_by);
CREATE INDEX idx_contract_comparisons_status ON contract_comparisons(status);
CREATE INDEX idx_contract_comparisons_risk_level ON contract_comparisons(risk_level);
CREATE INDEX idx_contract_comparisons_results ON contract_comparisons USING GIN(analysis_results);

-- Constraints
ALTER TABLE contract_comparisons ADD CONSTRAINT chk_comparison_status 
    CHECK (status IN ('pending', 'processing', 'completed', 'failed'));
ALTER TABLE contract_comparisons ADD CONSTRAINT chk_comparison_risk 
    CHECK (risk_level IN ('low', 'medium', 'high', 'critical'));
```

### Contract Changes Table

Detailed change information from contract comparisons.

```sql
CREATE TABLE contract_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comparison_id UUID NOT NULL REFERENCES contract_comparisons(id) ON DELETE CASCADE,
    change_type VARCHAR(50) NOT NULL,
    section_name VARCHAR(255),
    severity VARCHAR(20) NOT NULL,
    change_category VARCHAR(100),
    original_text TEXT,
    modified_text TEXT,
    line_number INTEGER,
    context_before TEXT,
    context_after TEXT,
    impact_score DECIMAL(5,2),
    requires_approval BOOLEAN DEFAULT false,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_contract_changes_comparison_id ON contract_changes(comparison_id);
CREATE INDEX idx_contract_changes_severity ON contract_changes(severity);
CREATE INDEX idx_contract_changes_category ON contract_changes(change_category);
CREATE INDEX idx_contract_changes_type ON contract_changes(change_type);
CREATE INDEX idx_contract_changes_approval ON contract_changes(requires_approval);
CREATE INDEX idx_contract_changes_metadata ON contract_changes USING GIN(metadata);

-- Constraints
ALTER TABLE contract_changes ADD CONSTRAINT chk_change_severity 
    CHECK (severity IN ('low', 'medium', 'high', 'critical'));
ALTER TABLE contract_changes ADD CONSTRAINT chk_change_type 
    CHECK (change_type IN ('addition', 'deletion', 'modification', 'movement'));
```

### Customer Supplier Pairs Table

Manages customer-supplier relationship analysis.

```sql
CREATE TABLE customer_supplier_pairs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_name VARCHAR(255) NOT NULL,
    supplier_name VARCHAR(255) NOT NULL,
    relationship_type VARCHAR(100),
    total_contracts INTEGER DEFAULT 0,
    total_value DECIMAL(15,2) DEFAULT 0,
    active_contracts INTEGER DEFAULT 0,
    risk_score DECIMAL(5,2),
    risk_factors JSONB,
    analysis_date DATE DEFAULT CURRENT_DATE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_customer_supplier_customer ON customer_supplier_pairs(customer_name);
CREATE INDEX idx_customer_supplier_supplier ON customer_supplier_pairs(supplier_name);
CREATE INDEX idx_customer_supplier_risk_score ON customer_supplier_pairs(risk_score);
CREATE INDEX idx_customer_supplier_analysis_date ON customer_supplier_pairs(analysis_date);
CREATE INDEX idx_customer_supplier_risk_factors ON customer_supplier_pairs USING GIN(risk_factors);

-- Unique constraint for pair relationships
CREATE UNIQUE INDEX idx_customer_supplier_unique 
    ON customer_supplier_pairs(customer_name, supplier_name, analysis_date);
```

### Problematic Contracts Table

Identifies and tracks contracts with potential issues.

```sql
CREATE TABLE problematic_contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id),
    problem_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    description TEXT NOT NULL,
    identified_by VARCHAR(100), -- system, user, external
    detection_date TIMESTAMP DEFAULT NOW(),
    resolution_status VARCHAR(50) DEFAULT 'open',
    resolution_notes TEXT,
    resolved_by UUID REFERENCES users(id),
    resolved_at TIMESTAMP NULL,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_problematic_contracts_contract_id ON problematic_contracts(contract_id);
CREATE INDEX idx_problematic_contracts_problem_type ON problematic_contracts(problem_type);
CREATE INDEX idx_problematic_contracts_severity ON problematic_contracts(severity);
CREATE INDEX idx_problematic_contracts_status ON problematic_contracts(resolution_status);
CREATE INDEX idx_problematic_contracts_detection_date ON problematic_contracts(detection_date);
CREATE INDEX idx_problematic_contracts_metadata ON problematic_contracts USING GIN(metadata);

-- Constraints
ALTER TABLE problematic_contracts ADD CONSTRAINT chk_problematic_severity 
    CHECK (severity IN ('low', 'medium', 'high', 'critical'));
ALTER TABLE problematic_contracts ADD CONSTRAINT chk_problematic_status 
    CHECK (resolution_status IN ('open', 'investigating', 'resolved', 'closed', 'false_positive'));
```

### Dumping Contracts Table

Tracks contracts identified as potential dumping cases.

```sql
CREATE TABLE dumping_contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id),
    dumping_type VARCHAR(100) NOT NULL,
    confidence_score DECIMAL(5,2) NOT NULL,
    market_price DECIMAL(15,2),
    contract_price DECIMAL(15,2),
    price_difference_percent DECIMAL(5,2),
    analysis_method VARCHAR(100),
    supporting_evidence JSONB,
    investigation_status VARCHAR(50) DEFAULT 'pending',
    reviewed_by UUID REFERENCES users(id),
    reviewed_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_dumping_contracts_contract_id ON dumping_contracts(contract_id);
CREATE INDEX idx_dumping_contracts_dumping_type ON dumping_contracts(dumping_type);
CREATE INDEX idx_dumping_contracts_confidence_score ON dumping_contracts(confidence_score);
CREATE INDEX idx_dumping_contracts_price_diff ON dumping_contracts(price_difference_percent);
CREATE INDEX idx_dumping_contracts_status ON dumping_contracts(investigation_status);
CREATE INDEX idx_dumping_contracts_evidence ON dumping_contracts USING GIN(supporting_evidence);

-- Constraints
ALTER TABLE dumping_contracts ADD CONSTRAINT chk_dumping_confidence 
    CHECK (confidence_score >= 0 AND confidence_score <= 100);
ALTER TABLE dumping_contracts ADD CONSTRAINT chk_dumping_status 
    CHECK (investigation_status IN ('pending', 'investigating', 'confirmed', 'dismissed', 'escalated'));
```

## File Management Tables

### Files Table

Central file storage metadata.

```sql
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename VARCHAR(500) NOT NULL,
    original_filename VARCHAR(500) NOT NULL,
    file_path VARCHAR(1000) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_hash VARCHAR(64) NOT NULL,
    storage_type VARCHAR(50) DEFAULT 'local',
    storage_metadata JSONB,
    uploaded_by UUID NOT NULL REFERENCES users(id),
    uploaded_at TIMESTAMP DEFAULT NOW(),
    is_deleted BOOLEAN DEFAULT false,
    deleted_at TIMESTAMP NULL
);

-- Indexes
CREATE INDEX idx_files_filename ON files(filename);
CREATE INDEX idx_files_file_hash ON files(file_hash);
CREATE INDEX idx_files_uploaded_by ON files(uploaded_by);
CREATE INDEX idx_files_uploaded_at ON files(uploaded_at);
CREATE INDEX idx_files_mime_type ON files(mime_type);
CREATE INDEX idx_files_storage_type ON files(storage_type);
CREATE INDEX idx_files_storage_metadata ON files USING GIN(storage_metadata);

-- Unique constraint for file hash (deduplication)
CREATE UNIQUE INDEX idx_files_hash_unique ON files(file_hash) WHERE is_deleted = false;
```

### Contract Files Table

Links contracts to their associated files.

```sql
CREATE TABLE contract_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    file_id UUID NOT NULL REFERENCES files(id),
    file_type VARCHAR(50) NOT NULL,
    version VARCHAR(20),
    is_primary BOOLEAN DEFAULT false,
    upload_date TIMESTAMP DEFAULT NOW(),
    uploaded_by UUID NOT NULL REFERENCES users(id)
);

-- Indexes
CREATE INDEX idx_contract_files_contract_id ON contract_files(contract_id);
CREATE INDEX idx_contract_files_file_id ON contract_files(file_id);
CREATE INDEX idx_contract_files_file_type ON contract_files(file_type);
CREATE INDEX idx_contract_files_is_primary ON contract_files(is_primary);

-- Unique constraint for primary files
CREATE UNIQUE INDEX idx_contract_files_primary 
    ON contract_files(contract_id, file_type) 
    WHERE is_primary = true;

-- Constraints
ALTER TABLE contract_files ADD CONSTRAINT chk_contract_files_type 
    CHECK (file_type IN ('original', 'amendment', 'attachment', 'analysis', 'report'));
```

## Audit and Logging Tables

### Audit Logs Table

Comprehensive audit trail for all system activities.

```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(100) NOT NULL,
    resource_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    session_id UUID,
    timestamp TIMESTAMP DEFAULT NOW(),
    success BOOLEAN DEFAULT true,
    error_message TEXT
);

-- Indexes
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource_type ON audit_logs(resource_type);
CREATE INDEX idx_audit_logs_resource_id ON audit_logs(resource_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(timestamp);
CREATE INDEX idx_audit_logs_ip_address ON audit_logs(ip_address);
CREATE INDEX idx_audit_logs_success ON audit_logs(success);

-- Partitioning for performance (monthly partitions)
CREATE TABLE audit_logs_y2024m01 PARTITION OF audit_logs 
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

## Indexes and Performance

### Composite Indexes

Strategic composite indexes for common query patterns:

```sql
-- User activity patterns
CREATE INDEX idx_user_contracts_active ON contracts(created_by, status, created_at);

-- Contract search patterns
CREATE INDEX idx_contracts_search ON contracts(customer_name, supplier_name, contract_type, status);

-- Analysis patterns
CREATE INDEX idx_comparisons_analysis ON contract_comparisons(created_by, status, created_at, risk_level);

-- File access patterns
CREATE INDEX idx_contract_files_access ON contract_files(contract_id, file_type, is_primary);
```

### Partial Indexes

Indexes on filtered data for performance:

```sql
-- Active contracts only
CREATE INDEX idx_contracts_active ON contracts(created_at) WHERE status = 'active';

-- Unresolved problems only
CREATE INDEX idx_problems_unresolved ON problematic_contracts(severity, detection_date) 
    WHERE resolution_status IN ('open', 'investigating');

-- Active sessions only
CREATE INDEX idx_sessions_active ON user_sessions(user_id, last_activity) 
    WHERE is_active = true;
```

## Views

### Active Contracts View

```sql
CREATE VIEW active_contracts AS
SELECT 
    c.*,
    u.first_name || ' ' || u.last_name AS created_by_name,
    COUNT(cf.id) AS file_count
FROM contracts c
JOIN users u ON c.created_by = u.id
LEFT JOIN contract_files cf ON c.id = cf.contract_id
WHERE c.status = 'active'
GROUP BY c.id, u.first_name, u.last_name;
```

### Contract Analysis Summary View

```sql
CREATE VIEW contract_analysis_summary AS
SELECT 
    c.id,
    c.title,
    c.customer_name,
    c.supplier_name,
    COUNT(DISTINCT cc.id) AS comparison_count,
    COUNT(DISTINCT pc.id) AS problem_count,
    COUNT(DISTINCT dc.id) AS dumping_count,
    MAX(cc.created_at) AS last_analysis_date
FROM contracts c
LEFT JOIN contract_comparisons cc ON c.id = cc.original_contract_id OR c.id = cc.modified_contract_id
LEFT JOIN problematic_contracts pc ON c.id = pc.contract_id
LEFT JOIN dumping_contracts dc ON c.id = dc.contract_id
GROUP BY c.id, c.title, c.customer_name, c.supplier_name;
```

## Database Functions

### Update Timestamp Trigger

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply to relevant tables
CREATE TRIGGER update_contracts_updated_at 
    BEFORE UPDATE ON contracts 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_customer_supplier_pairs_updated_at 
    BEFORE UPDATE ON customer_supplier_pairs 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

### Contract Statistics Function

```sql
CREATE OR REPLACE FUNCTION get_contract_statistics(user_uuid UUID DEFAULT NULL)
RETURNS TABLE(
    total_contracts BIGINT,
    active_contracts BIGINT,
    total_value DECIMAL(15,2),
    avg_value DECIMAL(15,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) AS total_contracts,
        COUNT(*) FILTER (WHERE status = 'active') AS active_contracts,
        COALESCE(SUM(value), 0) AS total_value,
        COALESCE(AVG(value), 0) AS avg_value
    FROM contracts c
    WHERE (user_uuid IS NULL OR c.created_by = user_uuid);
END;
$$ LANGUAGE plpgsql;
```

## Data Retention Policies

### Automatic Cleanup

```sql
-- Clean up expired sessions
DELETE FROM user_sessions 
WHERE expires_at < NOW() - INTERVAL '7 days';

-- Clean up revoked refresh tokens
DELETE FROM refresh_tokens 
WHERE revoked_at IS NOT NULL AND revoked_at < NOW() - INTERVAL '30 days';

-- Archive old audit logs (example for data over 2 years)
CREATE TABLE audit_logs_archive AS 
SELECT * FROM audit_logs 
WHERE timestamp < NOW() - INTERVAL '2 years';

DELETE FROM audit_logs 
WHERE timestamp < NOW() - INTERVAL '2 years';
```

## Backup and Recovery

### Backup Strategy

```sql
-- Full database backup
pg_dump -h localhost -U postgres daca_api > daca_api_backup_$(date +%Y%m%d).sql

-- Schema-only backup
pg_dump -h localhost -U postgres -s daca_api > daca_api_schema_$(date +%Y%m%d).sql

-- Data-only backup
pg_dump -h localhost -U postgres -a daca_api > daca_api_data_$(date +%Y%m%d).sql
```

### Point-in-Time Recovery

```sql
-- Enable WAL archiving in postgresql.conf
archive_mode = on
archive_command = 'cp %p /backup/archive/%f'
wal_level = replica

-- Create base backup
SELECT pg_start_backup('base_backup');
-- Copy data directory
SELECT pg_stop_backup();
```

## Security Considerations

### Row Level Security

```sql
-- Enable RLS on sensitive tables
ALTER TABLE contracts ENABLE ROW LEVEL SECURITY;

-- Users can only see their own contracts or public ones
CREATE POLICY contracts_user_policy ON contracts
    FOR ALL TO authenticated_user
    USING (created_by = current_user_id() OR is_public = true);

-- Admins can see all contracts
CREATE POLICY contracts_admin_policy ON contracts
    FOR ALL TO admin_user
    USING (true);
```

### Sensitive Data Encryption

```sql
-- Install pgcrypto extension
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Encrypt sensitive fields
ALTER TABLE users ADD COLUMN encrypted_ssn TEXT;
UPDATE users SET encrypted_ssn = pgp_sym_encrypt(ssn, 'encryption_key');
```

## Monitoring and Maintenance

### Database Statistics

```sql
-- Table sizes
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Index usage
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;

-- Slow queries
SELECT 
    query,
    calls,
    total_time,
    mean_time,
    rows
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;
```

### Maintenance Tasks

```sql
-- Analyze tables for query planner
ANALYZE;

-- Vacuum for cleanup
VACUUM ANALYZE;

-- Reindex for performance
REINDEX DATABASE daca_api;

-- Update table statistics
UPDATE pg_statistic SET...;
```
