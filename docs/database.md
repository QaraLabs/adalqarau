# Database Schema Documentation

This document provides comprehensive documentation of the DACA API database schema, including table structures, relationships, indexes, and constraints.

## Database Overview

The DACA API uses PostgreSQL 13+ as the primary database. The schema is designed to support contract analysis for Kazakhstan's government procurement system, user management with regional permissions, and background data processing.

### Key Design Principles

- **Regional Data Isolation**: Multi-regional support for Kazakhstan's administrative divisions
- **Performance Optimization**: Extensive indexing for large-scale contract analytics
- **Status-based Workflows**: Status fields for managing data lifecycle
- **Efficient Analytics**: Optimized for contract difference analysis and dumping detection
- **Scalability**: Supports large volumes of procurement data

## Schema Diagrams

### Entity Relationship Diagram

```mermaid
erDiagram
    contracts ||--o{ acts : has
    contracts ||--o{ contract_payments : has
    contracts ||--o{ contract_plans : has
    contracts ||--o{ contract_diffs : references
    contracts ||--o{ problematic_contracts : flagged_as
    contracts ||--o{ dumping_contracts : analyzed_as
    
    company ||--o{ contracts : customer_bin
    company ||--o{ contracts : supplier_bin
    company ||--o{ customer_supplier_pairs : customer_bin
    company ||--o{ customer_supplier_pairs : supplier_bin
    
    users ||--o{ user_roles : has
    regions ||--o{ contracts : region_id
    regions ||--o{ customer_supplier_pairs : region_id
    
    contracts {
        bigint id PK
        text contract_number_sys
        text customer_bin FK
        text supplier_bin FK
        numeric contract_sum
        numeric fakt_sum
        bigint root_id
        bigint parent_id
        timestamp crdate
        int fin_year
        int region_id FK
        text fakt_trade_name
    }
    
    company {
        bigint pid PK
        text bin UK
        text name_ru
        text full_name_ru
        int year
        int customer
        int supplier
        int organizer
    }
    
    users {
        serial id PK
        text username UK
        text password
        int_array region_id
        text name
        int_array role_ids FK
    }
```

## Core Tables

### Contracts Table

Central table for government procurement contract information.

```sql
CREATE TABLE contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT,
    customer_bin TEXT,                    -- BIN of purchasing organization
    supplier_bin TEXT,                    -- BIN of supplier organization
    supplier_legal_address TEXT DEFAULT '',
    customer_legal_address TEXT DEFAULT '',
    region_id INT NOT NULL DEFAULT 0,    -- Region ID (0 = unknown)
    contract_sum NUMERIC,                -- Original contract amount
    fakt_sum NUMERIC,                    -- Actual amount spent
    plan_sum NUMERIC,                    -- Planned amount (added 2025-04-15)
    root_id BIGINT,                      -- Root contract ID for amendments
    parent_id BIGINT,                    -- Parent contract ID for amendments
    crdate TIMESTAMP,                    -- Contract creation date
    last_update_date TIMESTAMP,          -- Last modification date
    fin_year INTEGER,                    -- Financial year
    ref_contract_year_type_id BIGINT,
    ref_contract_status_id BIGINT,
    ref_subject_type_id BIGINT,
    ref_contract_type_id BIGINT,
    organizer BOOLEAN,                   -- Is organizing entity
    fakt_trade_name TEXT NOT NULL DEFAULT ''  -- Trade method name
);

-- Key Indexes for Performance
CREATE INDEX idx_contracts_customer_supplier_bin ON contracts(customer_bin, supplier_bin);
CREATE INDEX idx_contracts_root_id_parent_id ON contracts(root_id, parent_id);
CREATE INDEX idx_contracts_ref_year_type_id ON contracts(ref_contract_year_type_id);
CREATE INDEX idx_contracts_crdate ON contracts(crdate);
CREATE INDEX idx_contracts_join_covering ON contracts(id) INCLUDE (contract_sum, fakt_sum);
CREATE INDEX idx_contracts_contract_sum_sort ON contracts(contract_sum DESC NULLS LAST, id);
CREATE INDEX idx_contracts_fakt_sum_sort ON contracts(fakt_sum DESC NULLS LAST, id);
```

### Company Table

Information about organizations (customers and suppliers).

```sql
CREATE TABLE company (
    pid BIGINT PRIMARY KEY,               -- Unique organization ID
    bin TEXT NOT NULL,                    -- Business Identification Number
    name_ru TEXT NOT NULL,               -- Short name in Russian
    full_name_ru TEXT,                   -- Full legal name in Russian
    email TEXT,
    phone TEXT,
    website TEXT,
    country_code TEXT,
    qvazi INT DEFAULT 0,                 -- Quasi-governmental flag
    customer INT DEFAULT 0,             -- Is customer flag
    organizer INT DEFAULT 0,            -- Is organizer flag
    mark_national_company INT DEFAULT 0, -- National company flag
    year INT NOT NULL,                   -- Data year
    supplier INT DEFAULT 0,             -- Is supplier flag
    type_supplier TEXT,                  -- Supplier type
    company_type TEXT                    -- Organization type
);

-- Indexes
CREATE INDEX idx_company_bin ON company(bin);
CREATE INDEX idx_company_bin_covering_optimized ON company(bin) 
    INCLUDE (pid, name_ru, full_name_ru, customer, supplier, organizer);
CREATE INDEX idx_company_customers_only ON company(bin) WHERE customer = 1;
CREATE INDEX idx_company_suppliers_only ON company(bin) WHERE supplier = 1;
CREATE INDEX idx_company_name_search ON company USING GIN(to_tsvector('russian', name_ru));
```

### Users Table

User authentication and regional access management.

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,               -- Password hash
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    region_id INT[] NOT NULL DEFAULT ARRAY[0]::INT[],  -- Accessible regions
    name TEXT DEFAULT '',                 -- Display name
    role_ids INTEGER[] NOT NULL DEFAULT '{1}'          -- Array of role IDs
);

-- Indexes
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_region_id ON users USING GIN(region_id);
CREATE INDEX idx_users_role_ids ON users USING GIN(role_ids);
```

## Analysis Tables

### Customer Supplier Pairs Table

Manages customer-supplier relationship analysis for procurement monitoring.

```sql
CREATE TABLE customer_supplier_pairs (
    id SERIAL PRIMARY KEY,
    customer_bin TEXT NOT NULL,          -- Customer organization BIN
    supplier_bin TEXT NOT NULL,          -- Supplier organization BIN
    status INTEGER NOT NULL DEFAULT 1,   -- Status: 1=review, 2=progress, 3=done, 4=cancelled
    reason TEXT,                         -- Status change reason
    count INTEGER DEFAULT 0,            -- Number of contracts between pair
    supplier_percentage NUMERIC DEFAULT 0,  -- Supplier's share in customer's purchases
    customer_percentage NUMERIC DEFAULT 0,  -- Customer's share in supplier's sales
    region_id INT NOT NULL DEFAULT 0,
    "year" INT NOT NULL DEFAULT 0,
    hidden BOOLEAN DEFAULT FALSE,
    UNIQUE (customer_bin, supplier_bin)
);

-- Extensive indexing for query optimization
CREATE INDEX idx_customer_supplier_pairs_status ON customer_supplier_pairs(status);
CREATE INDEX idx_customer_supplier_pairs_region_year ON customer_supplier_pairs(region_id, year);
CREATE INDEX idx_customer_supplier_pairs_percentages ON customer_supplier_pairs(supplier_percentage, customer_percentage);
```

### Contract Diffs Table

Stores contract difference analysis results.

```sql
CREATE TABLE contract_diffs (
    id SERIAL PRIMARY KEY,
    last_id BIGINT NOT NULL,             -- Later contract ID
    first_id BIGINT NOT NULL,            -- Earlier contract ID
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    contract_sum_diff_percent NUMERIC DEFAULT 0,  -- Contract sum difference %
    fakt_sum_diff_percent NUMERIC DEFAULT 0,      -- Actual sum difference %
    calculated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    is_deleted BOOLEAN DEFAULT false,
    contract_count INT NOT NULL DEFAULT 2,
    region_id INT NOT NULL DEFAULT 0,
    "year" INT NOT NULL DEFAULT 0,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    UNIQUE (last_id, first_id)
);

-- Performance indexes
CREATE INDEX idx_contract_diffs_bins ON contract_diffs(customer_bin, supplier_bin);
CREATE INDEX idx_contract_diffs_region_year ON contract_diffs(region_id, year);
CREATE INDEX idx_contract_diffs_status ON contract_diffs(status);
```

### Problematic Contracts Table

Identifies and tracks contracts with potential issues.

```sql
CREATE TABLE problematic_contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT UNIQUE,
    crdate TIMESTAMP,                    -- Contract creation date
    pay_date TIMESTAMP,                  -- Payment date
    act_types TEXT[],                    -- Array of act types
    status INTEGER NOT NULL DEFAULT 1,   -- Review status
    pay_sum NUMERIC DEFAULT 0,          -- Payment amount
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    "year" INT NOT NULL DEFAULT 0,
    region_id INT NOT NULL DEFAULT 0,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    reason TEXT                          -- Issue description
);

-- Indexes for filtering and search
CREATE INDEX idx_problematic_contracts_bins ON problematic_contracts(customer_bin, supplier_bin);
CREATE INDEX idx_problematic_contracts_status ON problematic_contracts(status);
CREATE INDEX idx_problematic_contracts_region_year ON problematic_contracts(region_id, year);
CREATE INDEX idx_problematic_contracts_trade_name ON problematic_contracts(fakt_trade_name);
```

### Dumping Contracts Table

Tracks contracts identified as potential dumping cases.

```sql
CREATE TABLE dumping_contracts (
    id SERIAL PRIMARY KEY,
    dumping_percentage NUMERIC NOT NULL,    -- Calculated dumping percentage
    total_planned_sum NUMERIC NOT NULL,     -- Total planned amount
    total_contract_sum NUMERIC NOT NULL,    -- Total contract amount
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    region_id INTEGER NOT NULL,
    year INTEGER NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,      -- Analysis status
    reason TEXT                             -- Analysis notes
);

-- Indexes for dumping analysis
CREATE INDEX idx_dumping_contracts_percentage ON dumping_contracts(dumping_percentage);
CREATE INDEX idx_dumping_contracts_bins ON dumping_contracts(customer_bin, supplier_bin);
CREATE INDEX idx_dumping_contracts_region_year ON dumping_contracts(region_id, year);
```

## Supporting Tables

### User Roles Table

Defines available user roles in the system.

```sql
CREATE TABLE user_roles (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT
);

-- Pre-populated roles
INSERT INTO user_roles (id, name, description) VALUES
(1, 'user', 'Обычный пользователь'),
(2, 'admin', 'Администратор с полными правами');
```

### Regions Table

Kazakhstan administrative regions mapping.

```sql
CREATE TABLE regions (
    region_id INT PRIMARY KEY,
    values TEXT[] NOT NULL              -- Array of region name variations
);

-- Pre-populated with Kazakhstan regions (0-20)
-- 0 = Unknown, 1 = Astana, 2 = Almaty, etc.
```

### Contract Supporting Tables

#### Acts Table
Tracks contract acts and modifications.

```sql
CREATE TABLE acts (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts(id),
    type_act TEXT NOT NULL,
    UNIQUE (contract_id, type_act)
);
```

#### Contract Payments Table
Records contract payment information.

```sql
CREATE TABLE contract_payments (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts(id),
    pay_date TIMESTAMP NOT NULL,
    pay_sum NUMERIC NOT NULL DEFAULT 0,
    UNIQUE (contract_id, pay_date)
);
```

#### Contract Plans Table
Detailed contract planning information.

```sql
CREATE TABLE contract_plans (
    id BIGINT,
    contract_id BIGINT,
    rootrecord_id BIGINT,
    ref_trade_methods_id BIGINT,
    ref_units_code TEXT,
    code_gu TEXT,
    count FLOAT8,
    price NUMERIC,
    amount NUMERIC,
    ref_months_id BIGINT,
    -- ... additional planning fields
    PRIMARY KEY (id, contract_id)
);
```

## System Management Tables

### Unload Requests Table

Manages background data export requests.

```sql
CREATE TABLE unload_requests (
    id SERIAL PRIMARY KEY,
    priority INTEGER NOT NULL,           -- Export priority (1=low, 2=normal, 3=high, 4=urgent)
    request JSONB NOT NULL,             -- Export parameters and filters
    status INTEGER NOT NULL,            -- Status: 1=pending, 2=processing, 3=completed, 4=failed, 5=cancelled
    indicator INT NOT NULL,             -- What to export: 1=contract_diff, 2=pairs, 3=problematic, 4=dumping
    url TEXT NOT NULL,                  -- S3 download URL when completed
    author TEXT NOT NULL,              -- Username who requested export
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_unload_requests_status ON unload_requests(status);
CREATE INDEX idx_unload_requests_author ON unload_requests(author);
CREATE INDEX idx_unload_requests_indicator ON unload_requests(indicator);
CREATE INDEX idx_unload_requests_created_at ON unload_requests(created_at);
```

### Indicator Events Table

Tracks status changes and user actions on indicators.

```sql
CREATE TABLE indicator_events (
    id SERIAL PRIMARY KEY,
    indicator INTEGER NOT NULL,         -- Type: 1=contract_diff, 2=pairs, 3=problematic, 4=dumping
    indicator_id INTEGER NOT NULL,      -- ID of the specific record
    status INTEGER NOT NULL,            -- New status value
    login TEXT NOT NULL,               -- Username who made the change
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    reason TEXT                        -- Reason for status change
);

-- Indexes
CREATE INDEX idx_indicator_events_indicator ON indicator_events(indicator, indicator_id);
CREATE INDEX idx_indicator_events_login ON indicator_events(login);
CREATE INDEX idx_indicator_events_created_at ON indicator_events(created_at);
```

### Cron Info Table

Tracks background job processing state.

```sql
CREATE TABLE cron_info (
    id SERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL UNIQUE,   -- Job type identifier
    last_processed_id BIGINT           -- Last processed record ID for incremental processing
);

-- Pre-populated job types
INSERT INTO cron_info (entity_type, last_processed_id) VALUES
('sync_contracts', 0),
('process_contract_diffs', 0),
('process_customer_supplier_pairs', 0),
('process_problematic_contracts', 0),
('process_dumping_contracts', 0);
```

## Performance Optimization

### Key Performance Features

The database is heavily optimized for Kazakhstan's procurement data analysis:

1. **Extensive Indexing**: Over 50 specialized indexes for different query patterns
2. **Covering Indexes**: Include frequently accessed columns to avoid table lookups
3. **Partial Indexes**: Conditional indexes for common filtered queries
4. **GIN Indexes**: For array operations (regions, roles) and full-text search
5. **Unique Constraints**: Prevent data duplication and enable fast lookups

### Critical Query Patterns

#### BIN-based Lookups
```sql
-- Optimized for customer/supplier searches
CREATE INDEX idx_contracts_customer_supplier_bin ON contracts(customer_bin, supplier_bin);
CREATE INDEX idx_company_bin_covering_optimized ON company(bin) 
    INCLUDE (pid, name_ru, full_name_ru, customer, supplier);
```

#### Regional Data Access
```sql
-- Fast region-based filtering
CREATE INDEX idx_customer_supplier_pairs_region_year ON customer_supplier_pairs(region_id, year);
CREATE INDEX idx_contract_diffs_region_year ON contract_diffs(region_id, year);
```

#### Status-based Queries
```sql
-- Efficient status filtering across all analysis tables
CREATE INDEX idx_customer_supplier_pairs_status ON customer_supplier_pairs(status);
CREATE INDEX idx_contract_diffs_status ON contract_diffs(status);
CREATE INDEX idx_problematic_contracts_status ON problematic_contracts(status);
```

### Text Search Optimization

Full-text search capabilities for organization names:
```sql
CREATE INDEX idx_company_name_search ON company USING GIN(to_tsvector('russian', name_ru));
```

## Data Relationships

### Key Foreign Key Relationships

1. **contracts** ↔ **company**: Linked via `customer_bin` and `supplier_bin` fields
2. **contracts** → **acts**: One-to-many via `contract_id`
3. **contracts** → **contract_payments**: One-to-many via `contract_id`
4. **contracts** → **contract_plans**: One-to-many via `contract_id`
5. **users** ↔ **user_roles**: Many-to-many via `role_ids` array
6. **All analysis tables** → **regions**: Linked via `region_id`

### Status System

Most analysis tables use an integer status system:
- `1` = In Review (INDICATOR_STATUS_IN_REVIEW)
- `2` = In Progress (INDICATOR_STATUS_IN_PROGRESS)  
- `3` = Done (INDICATOR_STATUS_DONE)
- `4` = Cancelled (INDICATOR_STATUS_CANCELLED)

### Regional Data Isolation

Kazakhstan regions (0-20):
- `0` = Unknown/All regions
- `1` = Astana
- `2` = Almaty
- `3` = Shymkent
- `4-20` = Various oblasts

Users have regional access via `region_id` arrays, enabling data isolation by administrative division.

## Migration Management

### Migration Tool
The project uses **Goose** for database migrations with the following pattern:
- Migrations in `migrations/` directory
- Sequential naming: `YYYYMMDDHHMMSS_description.sql`
- Automatic application on startup

### Key Migration History
1. **2024-11-26**: Core tables (contracts, acts, payments, analysis tables)
2. **2024-12-06**: Company information
3. **2024-12-08**: User management
4. **2025-01-11**: Regions mapping
5. **2025-03-08**: Event tracking
6. **2025-04-15**: Dumping analysis
7. **2025-05-30**: Role-based access control
8. **2025-06-20**: Performance optimizations

## Important Notes

### Data Characteristics

- **Volume**: Designed for millions of procurement contracts
- **Languages**: Russian language content with UTF-8 encoding
- **Business Logic**: Complex percentage calculations for dumping and relationship analysis
- **Real-time Updates**: Background jobs continuously process new contract data
- **Regional Compliance**: Adheres to Kazakhstan's administrative structure

### Development Considerations

1. **BIN Format**: Business Identification Numbers are 12-digit strings
2. **Array Fields**: PostgreSQL arrays used for regions and roles
3. **Status Integers**: Consistent status codes across all analysis tables
4. **JSONB Usage**: Flexible storage for export parameters and metadata
5. **Temporal Data**: Financial year-based data organization

### Query Performance Tips

1. **Always filter by region** when possible to reduce dataset size
2. **Use BIN indexes** for customer/supplier lookups
3. **Filter by year** for temporal queries
4. **Use status indexes** for workflow queries
5. **Leverage covering indexes** to avoid table lookups

### Schema Evolution

The database schema is actively maintained with regular optimizations:
- **Index additions** for new query patterns
- **Performance improvements** based on usage analysis  
- **New analysis features** require table additions
- **Migration safety** ensured through careful change management

This schema supports Kazakhstan's government procurement transparency initiative, enabling detection of irregular procurement patterns, relationship analysis, and comprehensive audit capabilities.
