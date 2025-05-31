# Contract Diff Service

The Contract Diff Service analyzes and compares different versions of contracts to identify changes, modifications, and potential issues between contract versions.

## Overview

This service provides sophisticated contract comparison capabilities, highlighting differences in terms, conditions, pricing, and other critical contract elements. It supports various document formats and provides detailed diff reports for legal and business analysis.

## Service Interface

### Proto Definition

```protobuf
service ContractDiffService {
  rpc CompareContracts(CompareContractsRequest) returns (CompareContractsResponse);
  rpc GetDiffHistory(GetDiffHistoryRequest) returns (GetDiffHistoryResponse);
  rpc GetDiffReport(GetDiffReportRequest) returns (GetDiffReportResponse);
  rpc AnalyzeDifferences(AnalyzeDifferencesRequest) returns (AnalyzeDifferencesResponse);
  rpc ExportDiffReport(ExportDiffReportRequest) returns (ExportDiffReportResponse);
}
```

## Key Features

### 1. Contract Comparison

- **Text-based Diff**: Line-by-line and word-level comparisons
- **Semantic Analysis**: Understanding context and meaning of changes
- **Structured Comparison**: Comparing specific contract sections
- **Multi-format Support**: PDF, DOCX, TXT, and other document formats

### 2. Change Detection

- **Content Changes**: Modified text, added/removed clauses
- **Structural Changes**: Section reorganization, formatting changes
- **Metadata Changes**: Dates, parties, contract numbers
- **Critical Changes**: Price modifications, term adjustments

### 3. Analysis Capabilities

- **Risk Assessment**: Identifying potentially problematic changes
- **Impact Analysis**: Evaluating business impact of modifications
- **Compliance Check**: Ensuring changes meet regulatory requirements
- **Change Classification**: Categorizing types of modifications

## API Endpoints

### Compare Contracts

**Endpoint**: `POST /contracts/compare`

**Request**:

```json
{
  "original_contract_id": "123e4567-e89b-12d3-a456-426614174000",
  "modified_contract_id": "123e4567-e89b-12d3-a456-426614174001",
  "comparison_options": {
    "include_formatting": true,
    "ignore_whitespace": false,
    "semantic_analysis": true,
    "highlight_critical_changes": true
  }
}
```

**Response**:

```json
{
  "success": true,
  "data": {
    "comparison_id": "diff-123e4567-e89b-12d3-a456-426614174002",
    "summary": {
      "total_changes": 15,
      "additions": 8,
      "deletions": 3,
      "modifications": 4,
      "critical_changes": 2
    },
    "changes": [
      {
        "id": "change-001",
        "type": "modification",
        "section": "pricing",
        "severity": "high",
        "original_text": "Total contract value: $100,000",
        "modified_text": "Total contract value: $150,000",
        "line_number": 45,
        "change_category": "financial"
      }
    ],
    "risk_assessment": {
      "overall_risk": "medium",
      "financial_risk": "high",
      "legal_risk": "low",
      "compliance_risk": "low"
    }
  }
}
```

### Get Diff History

**Endpoint**: `GET /contracts/{contract_id}/diff-history`

**Query Parameters**:

- `limit`: Number of results (default: 50)
- `offset`: Pagination offset (default: 0)
- `start_date`: Filter by start date
- `end_date`: Filter by end date

**Response**:

```json
{
  "success": true,
  "data": {
    "contract_id": "123e4567-e89b-12d3-a456-426614174000",
    "total_comparisons": 10,
    "comparisons": [
      {
        "comparison_id": "diff-001",
        "compared_with": "version-2.1",
        "created_at": "2024-01-15T10:30:00Z",
        "created_by": "analyst@example.com",
        "changes_count": 5,
        "risk_level": "low"
      }
    ]
  }
}
```

### Get Detailed Diff Report

**Endpoint**: `GET /contracts/diff/{comparison_id}`

**Response**:

```json
{
  "success": true,
  "data": {
    "comparison_id": "diff-123e4567-e89b-12d3-a456-426614174002",
    "metadata": {
      "original_contract": {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Service Agreement v1.0",
        "version": "1.0",
        "created_at": "2024-01-01T00:00:00Z"
      },
      "modified_contract": {
        "id": "123e4567-e89b-12d3-a456-426614174001",
        "title": "Service Agreement v1.1",
        "version": "1.1",
        "created_at": "2024-01-15T00:00:00Z"
      }
    },
    "detailed_changes": [
      {
        "change_id": "change-001",
        "section": "Section 3: Payment Terms",
        "change_type": "modification",
        "severity": "high",
        "description": "Payment amount increased",
        "original": {
          "text": "Monthly payment of $5,000",
          "line_start": 45,
          "line_end": 45
        },
        "modified": {
          "text": "Monthly payment of $7,500",
          "line_start": 45,
          "line_end": 45
        },
        "context": {
          "before": "3.1 Payment Schedule",
          "after": "as agreed by both parties"
        },
        "impact_analysis": {
          "financial_impact": 50.0,
          "risk_level": "high",
          "requires_approval": true
        }
      }
    ],
    "analysis": {
      "summary": "Significant financial changes detected",
      "recommendations": [
        "Review increased payment terms with finance team",
        "Validate budget impact for new amounts"
      ],
      "compliance_notes": "Changes comply with current regulations"
    }
  }
}
```

## Diff Analysis Types

### 1. Textual Differences

```json
{
  "type": "textual",
  "operations": [
    {
      "operation": "replace",
      "original_text": "within 30 days",
      "new_text": "within 45 days",
      "position": {
        "start": 1250,
        "end": 1263
      }
    }
  ]
}
```

### 2. Structural Changes

```json
{
  "type": "structural",
  "changes": [
    {
      "operation": "section_added",
      "section_title": "Force Majeure",
      "position": "after_section_8",
      "content_preview": "Neither party shall be liable..."
    }
  ]
}
```

### 3. Semantic Analysis

```json
{
  "type": "semantic",
  "changes": [
    {
      "concept": "liability_limitation",
      "original_meaning": "unlimited_liability",
      "new_meaning": "limited_to_contract_value",
      "impact": "reduced_risk_exposure"
    }
  ]
}
```

## Change Categories

### Financial Changes

- Payment amounts
- Contract values
- Penalty clauses
- Cost adjustments

### Legal Changes

- Liability modifications
- Warranty changes
- Indemnification clauses
- Governing law updates

### Operational Changes

- Service delivery terms
- Performance metrics
- Timelines and deadlines
- Scope modifications

### Administrative Changes

- Contact information
- Document references
- Formatting updates
- Non-substantive edits

## Risk Assessment

### Risk Levels

- **Critical**: Changes that significantly impact contract obligations
- **High**: Important changes requiring management approval
- **Medium**: Notable changes requiring review
- **Low**: Minor changes with minimal impact

### Risk Factors

```json
{
  "financial_risk": {
    "level": "high",
    "factors": [
      "payment_increase_50_percent",
      "penalty_clause_addition"
    ]
  },
  "legal_risk": {
    "level": "medium",
    "factors": [
      "liability_cap_removal",
      "jurisdiction_change"
    ]
  },
  "operational_risk": {
    "level": "low",
    "factors": [
      "minor_timeline_adjustment"
    ]
  }
}
```

## Database Schema

### Contract Comparisons Table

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
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP NULL
);

CREATE INDEX idx_contract_comparisons_original ON contract_comparisons(original_contract_id);
CREATE INDEX idx_contract_comparisons_modified ON contract_comparisons(modified_contract_id);
CREATE INDEX idx_contract_comparisons_created_by ON contract_comparisons(created_by);
```

### Contract Changes Table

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
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_contract_changes_comparison_id ON contract_changes(comparison_id);
CREATE INDEX idx_contract_changes_severity ON contract_changes(severity);
CREATE INDEX idx_contract_changes_category ON contract_changes(change_category);
```

## Text Processing Pipeline

### 1. Document Parsing

```go
type DocumentParser interface {
    ParseDocument(content []byte, format string) (*ParsedDocument, error)
}

type ParsedDocument struct {
    Text string
    Sections []Section
    Metadata map[string]interface{}
}
```

### 2. Preprocessing

- Text normalization
- Whitespace handling
- Section identification
- Metadata extraction

### 3. Diff Algorithm

```go
type DiffEngine interface {
    ComputeDiff(original, modified *ParsedDocument) (*DiffResult, error)
}

type DiffResult struct {
    Changes []Change
    Statistics DiffStatistics
    RiskAssessment RiskAssessment
}
```

### 4. Post-processing

- Change classification
- Risk assessment
- Impact analysis
- Report generation

## Configuration

### Diff Engine Settings

```yaml
diff_engine:
  algorithms:
    text_diff: "myers"
    semantic_analysis: true
    ignore_whitespace: false
    ignore_case: false
  
  risk_assessment:
    financial_keywords: ["payment", "price", "cost", "fee"]
    legal_keywords: ["liability", "warranty", "indemnify"]
    critical_sections: ["pricing", "terms", "liability"]
  
  performance:
    max_document_size: "10MB"
    timeout: "30s"
    parallel_processing: true
```

## Error Handling

### Common Error Codes

- `DIFF_001`: Document parsing failed
- `DIFF_002`: Unsupported document format
- `DIFF_003`: Document too large
- `DIFF_004`: Comparison timeout
- `DIFF_005`: Invalid comparison parameters

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "DIFF_001",
    "message": "Failed to parse document",
    "details": "Unsupported PDF version or corrupted file"
  }
}
```

## Performance Optimization

### Caching Strategy

- Parsed document caching
- Diff result caching
- Preprocessing cache

### Optimization Techniques

- Parallel processing for large documents
- Incremental diff computation
- Smart section-based comparison
- Memory-efficient algorithms

## Testing

### Unit Tests

```go
func TestContractDiff_CompareContracts(t *testing.T) {
    // Test text differences detection
    // Test structural changes identification
    // Test risk assessment accuracy
}
```

### Integration Tests

```go
func TestDiffWorkflow(t *testing.T) {
    // Test complete diff pipeline
    // Test various document formats
    // Test large document handling
}
```

## Monitoring

### Metrics

- `diff_comparisons_total`: Total comparisons performed
- `diff_processing_duration`: Time to complete diff analysis
- `diff_changes_detected`: Number of changes found
- `diff_errors_total`: Diff processing errors

### Performance Monitoring

- Document parsing time
- Diff computation duration
- Memory usage patterns
- Cache hit rates
