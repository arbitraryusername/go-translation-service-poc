# Translation Service

A comprehensive message translation service that enables seamless data transformation between different system formats and APIs. This service acts as a universal translator, converting messages from various sources into standardized formats and then transforming them for target systems.

## Overview

The Translation Service implements a three-stage pipeline architecture for processing messages across different system formats and APIs:

1. **Parser Service**: Multi-format message ingestion (JSON, XML, CSV)
2. **Translator Service**: Rule-based data transformation engine  
3. **Forwarder Service**: Output delivery with format detection

## Core Architecture

### Canonical Data Model

The service uses a standardized internal message format (`CanonicalMessage`) that acts as the common language between all services:

```go
type CanonicalMessage struct {
    Type    string                 `json:"type"`    // Message type identifier
    Version string                 `json:"version"` // Message version
    Payload map[string]interface{} `json:"payload"` // Flexible data container
}
```

This design allows the service to handle any data structure while maintaining consistency across the pipeline.

### Configuration-Driven Translation

Translation rules are stored in external JSON configuration files, enabling:

- **Hot Reloading**: Runtime configuration updates without service restart
- **Version-Specific Rules**: Support for different message format versions
- **Thread-Safe Updates**: Concurrent access protection for configuration changes
- **Declarative Approach**: Easy maintenance and rule management

## Supported Formats

### Input Formats

- **JSON**: Automatic type/version extraction with validation
- **XML**: Structured field mapping with anonymous structs
- **CSV**: Header-to-data row mapping for flat file processing

### Output Formats

- **JSON**: Pretty-printed structured output
- **CSV**: Comma-separated values with headers
- **Format Detection**: Automatic output format based on target API name

## Translation Capabilities

### 1. Simple Field Mapping
Direct field name transformations:
```json
{
  "ID": "CustomerID",
  "Name": "CustomerFullName", 
  "Address": "CustomerLocation"
}
```

### 2. Data Type Transformations
Built-in transformation operations:

- **String to Integer**: `toInt` operation for numeric conversions
- **Cents to Float**: `centsToFloat` operation for price formatting (converts cents to dollars)
- **Date Formatting**: `formatDate` with configurable source/target formats
- **Phone Number Standardization**: `formatPhoneNumber` with regex cleaning

### 3. Nested Object Mapping
Extract and map nested fields from complex data structures:
```json
{
  "Name": {
    "FirstName": "first",
    "LastName": "last"
  }
}
```

### 4. Complex Transformation Rules
Advanced transformations with multiple parameters:
```json
{
  "total_price": {
    "op": "toInt",
    "target": "totalPriceInCents"
  },
  "order_date": {
    "op": "formatDate",
    "sourceFormat": "2006-01-02T15:04:05Z",
    "targetFormat": "2006-01-02",
    "target": "billDate"
  }
}
```

### 5. Field Duplication
Duplicate a single field value to multiple target fields:
```json
{
  "customer_id": {
    "op": "duplicateToFields",
    "targets": ["CustomerID", "ProspectID"]
  }
}
```

## Configuration Examples

The service supports various integration scenarios through configuration:

### Customer Profile Translation
```json
{
  "CustomerProfile_v1.0": {
    "source_api": "CustomerProfile_v1.0",
    "target_api": "CustomerCRM_v2.0",
    "rules": {
      "ID": "CustomerID",
      "Name": "CustomerFullName",
      "Address": "CustomerLocation"
    }
  }
}
```

### Order Processing with Transformations
```json
{
  "Order_v1.0": {
    "source_api": "Order_v1.0",
    "target_api": "Billing_v2.0",
    "rules": {
      "order_id": "orderId",
      "total_price": {
        "op": "toInt",
        "target": "totalPriceInCents"
      },
      "order_date": {
        "op": "formatDate",
        "sourceFormat": "2006-01-02T15:04:05Z",
        "targetFormat": "2006-01-02",
        "target": "billDate"
      }
    }
  }
}
```

### XML to CSV Conversion
```json
{
  "ProductCatalog_v1.0": {
    "source_api": "ProductCatalog_v1.0",
    "target_api": "InventoryCSV_v1.0",
    "rules": {
      "product_id": "sku",
      "product_name": "item_name",
      "stock_quantity": {
        "op": "toInt",
        "target": "quantity"
      },
      "unit_price": {
        "op": "centsToFloat",
        "target": "price"
      }
    }
  }
}
```

## Usage Examples

### Example 1: JSON to JSON Translation
```go
// Input JSON
jsonPayload := []byte(`{
  "type": "CustomerProfile",
  "version": "v1.0",
  "ID": "12345",
  "Name": "John Doe",
  "Address": "123 Main St"
}`)

// Process through pipeline
canonicalMsg, _ := ParserService(jsonPayload, "json")
translatedMsg, _ := TranslatorService(canonicalMsg)
ForwarderService(translatedMsg)

// Output JSON
{
  "CustomerFullName": "John Doe",
  "CustomerID": "12345",
  "CustomerLocation": "123 Main St"
}
```

### Example 2: XML to CSV Translation
```go
// Input XML
xmlPayload := []byte(`
<ProductCatalog>
  <Type>ProductCatalog</Type>
  <Version>v1.0</Version>
  <Field><Key>product_id</Key><Value>PROD-001</Value></Field>
  <Field><Key>product_name</Key><Value>Wireless Headphones</Value></Field>
  <Field><Key>stock_quantity</Key><Value>150</Value></Field>
</ProductCatalog>
`)

// Process through pipeline
canonicalMsg, _ := ParserService(xmlPayload, "xml")
translatedMsg, _ := TranslatorService(canonicalMsg)
ForwarderService(translatedMsg)

// Output CSV
item_name,price,product_category,quantity,sku
Wireless Headphones,99.99,Electronics,150,PROD-001
```

### Example 3: Customer Profile with Country Field (v1.1)
```go
// Input JSON with expanded fields
jsonPayload := []byte(`{
  "type": "CustomerProfile",
  "version": "v1.1",
  "customer_id": "67890",
  "full_name": "Jane Smith",
  "location": "456 Oak Avenue",
  "country": "United States"
}`)

// Process through pipeline
canonicalMsg, _ := ParserService(jsonPayload, "json")
translatedMsg, _ := TranslatorService(canonicalMsg)
ForwarderService(translatedMsg)

// Output JSON
{
  "CustomerCountry": "United States",
  "CustomerFullName": "Jane Smith",
  "CustomerID": "67890",
  "CustomerLocation": "456 Oak Avenue"
}
```

### Example 4: Expanded Inventory Management (CSV to JSON)
```go
// Input CSV with comprehensive inventory data
csvPayload := []byte(`sku,item_name,quantity,category,type,material,warehouse_location,supplier,cost,reorder_level
INV-001,Wireless Mouse,250,Electronics,Computer Accessory,Plastic,Warehouse A,TechSupply Inc,12.50,50`)

// Process through pipeline
canonicalMsg, _ := ParserService(csvPayload, "csv")
translatedMsg, _ := TranslatorService(canonicalMsg)
ForwarderService(translatedMsg)

// Output JSON
{
  "inventory_id": "INV-001",
  "item_count": "250",
  "min_stock_threshold": "50",
  "product_category": "Electronics",
  "product_material": "Plastic",
  "product_name": "Wireless Mouse",
  "product_type": "Computer Accessory",
  "storage_location": "Warehouse A",
  "unit_cost": "12.50",
  "vendor_name": "TechSupply Inc"
}
```

### Example 5: B2B Customer with ID Duplication (XML to CSV)
```go
// Input XML for B2B customer data
xmlPayload := []byte(`
<B2BCustomer>
  <Type>B2BCustomer</Type>
  <Version>v1.0</Version>
  <Field><Key>customer_id</Key><Value>B2B-ABC123XYZ</Value></Field>
  <Field><Key>company_name</Key><Value>TechCorp Solutions Inc.</Value></Field>
  <Field><Key>contact_person</Key><Value>Sarah Johnson</Value></Field>
  <Field><Key>email</Key><Value>sarah.johnson@techcorp.com</Value></Field>
  <Field><Key>phone</Key><Value>+1-555-123-4567</Value></Field>
  <Field><Key>industry</Key><Value>Technology</Value></Field>
  <Field><Key>company_size</Key><Value>500-1000 employees</Value></Field>
</B2BCustomer>
`)

// Process through pipeline
canonicalMsg, _ := ParserService(xmlPayload, "xml")
translatedMsg, _ := TranslatorService(canonicalMsg)
ForwarderService(translatedMsg)

// Output CSV with duplicated ID fields
CompanyName,CompanySize,ContactPerson,CustomerID,Email,Industry,Phone,ProspectID
TechCorp Solutions Inc.,500-1000 employees,Sarah Johnson,B2B-ABC123XYZ,sarah.johnson@techcorp.com,Technology,+1-555-123-4567,B2B-ABC123XYZ
```

## Advanced Translation Features

### 5. Field Duplication Operation
The service supports duplicating a single field value to multiple target fields, useful for scenarios where the same identifier needs to be stored in different contexts:

```json
{
  "customer_id": {
    "op": "duplicateToFields",
    "targets": ["CustomerID", "ProspectID"]
  }
}
```

This is particularly useful for B2B scenarios where you need to track both customer and prospect status for the same entity.

## Key Features

### Error Handling & Resilience
- **Graceful Degradation**: Skip invalid fields rather than failing entire message
- **Comprehensive Logging**: Detailed error messages and warnings
- **Validation**: Required field checking and format validation
- **Type Safety**: Safe type assertions with error handling

### Operational Features
- **Structured Logging**: Detailed processing logs for debugging
- **Pretty-Print Output**: Formatted JSON output for readability
- **Background Processing**: Configuration monitoring in separate goroutine
- **Resource Management**: Proper file handle cleanup and resource management

### Configuration Management
- **File-Based Configuration**: External JSON configuration files
- **Change Detection**: File modification time monitoring
- **Graceful Reloading**: Error handling during configuration updates
- **Concurrent Access**: Read-write mutex protection

## Running the Service

```bash
# Clone the repository
git clone <repository-url>
cd translation-service

# Run the service
go run demo1.go
```

The service will:
1. Create a configuration file (`config.json`)
2. Load translation rules
3. Start configuration monitoring
4. Process example messages through the pipeline
5. Continue running to monitor for configuration changes

## Enterprise Integration Benefits

- **Scalability**: Stateless design enables horizontal scaling
- **Maintainability**: Configuration-driven approach reduces code changes
- **Flexibility**: Supports multiple input/output formats and complex transformations
- **Reliability**: Comprehensive error handling and graceful failure modes
- **Observability**: Detailed logging and structured output for monitoring
- **Version Management**: Support for multiple API versions and format evolution

## Supported Integration Scenarios

1. **Customer Profile Translation**: Multiple version support (v1.0, v1.1, v2.0) with country field expansion
2. **Order Processing**: Complex transformations (price conversion, date formatting)
3. **User Management**: Simple field mapping scenarios
4. **Inventory Management**: Comprehensive CSV/flat file processing with product metadata
5. **Contact Management**: Phone number standardization
6. **Product Catalog**: XML to CSV conversion with data type transformations
7. **B2B Customer Management**: XML to CSV with ID duplication for customer/prospect tracking

## Architecture Benefits

This implementation provides a solid foundation for enterprise integration scenarios where multiple systems need to exchange data in different formats and structures, with emphasis on:

- **Maintainability**: Configuration-driven approach reduces code changes
- **Reliability**: Comprehensive error handling and graceful failure modes
- **Observability**: Detailed logging and structured output for monitoring
- **Flexibility**: Supports multiple input/output formats and complex transformations

The service demonstrates real-world software engineering practices including proper error handling, concurrent programming, resource management, and configuration management patterns commonly used in production systems.

## [Scaling](Scaling.md)

## [Error Handling](Error-handling.md)