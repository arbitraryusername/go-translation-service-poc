// Translation Service Demo
//
// This is a comprehensive example of a message translation service written in Go.
// It demonstrates several important Go concepts and software engineering patterns:
//
// 1. STRUCT DESIGN: How to create clean, well-documented data structures
// 2. ERROR HANDLING: Go's idiomatic error handling with error wrapping
// 3. CONCURRENCY: Using goroutines and mutexes for thread-safe operations
// 4. INTERFACE USAGE: Working with interface{} for flexible data handling
// 5. FILE I/O: Reading and writing files, watching for changes
// 6. JSON PROCESSING: Parsing and marshaling JSON data
// 7. TYPE ASSERTIONS: Safely converting between different types
// 8. DEFER STATEMENTS: Ensuring cleanup operations happen
//
// The service works in three main stages:
// 1. PARSER: Converts incoming messages (JSON/XML/CSV) into a standard format
// 2. TRANSLATOR: Applies configuration rules to transform the data
// 3. FORWARDER: Sends the transformed data to target systems
//
// This is designed for Go beginners to learn both language features and
// real-world software engineering practices.
package main

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CanonicalMessage is the internal, standardized data model for all messages.
// This is the core of the system and acts as the common language between services.
//
// Think of this as a "universal translator" - no matter what format a message
// comes in (JSON, XML, CSV), we convert it to this standard structure first.
// This makes the rest of our code much simpler because we only need to work
// with one data format.
type CanonicalMessage struct {
	// Type identifies what kind of message this is (e.g., "CustomerProfile", "Order")
	Type string `json:"type"`

	// Version tracks which version of the message format we're using
	// This allows us to handle different versions of the same message type
	Version string `json:"version"`

	// Payload contains the actual data. We use map[string]interface{} because:
	// - map[string] = keys are always strings (field names)
	// - interface{} = values can be any type (string, int, bool, nested objects, etc.)
	// This flexibility lets us handle any kind of data structure
	Payload map[string]interface{} `json:"payload"`
}

// ConfigRule represents a single translation rule for a specific message version.
// This tells us how to transform data from one system's format to another's.
type ConfigRule struct {
	// SourceAPI identifies which system the incoming message comes from
	SourceAPI string `json:"source_api"`

	// TargetAPI identifies which system we're sending the transformed message to
	TargetAPI string `json:"target_api"`

	// Rules defines how to transform each field from source to target format.
	// The key is the source field name, the value tells us how to transform it.
	//
	// Examples of rule values:
	// - Simple mapping: "CustomerID" -> just copy the value
	// - Complex mapping: {"op": "toInt", "target": "totalPriceInCents"} -> convert string to int
	// - Nested mapping: {"FirstName": "first", "LastName": "last"} -> extract nested fields
	Rules map[string]interface{} `json:"rules"`
}

// Global variables to hold the translation configuration and related state.
// These are protected by a mutex because they will be accessed by multiple goroutines.
//
// IMPORTANT: In Go, global variables are generally discouraged in favor of
// dependency injection or passing data as parameters. However, for this demo,
// we use globals to keep the code simpler and focus on the core concepts.
var (
	// translationConfig stores all our translation rules.
	// Key format: "MessageType_Version" (e.g., "CustomerProfile_v1.0")
	translationConfig map[string]ConfigRule

	// configMutex protects translationConfig from concurrent access.
	// We use RWMutex (Read-Write Mutex) because:
	// - Multiple goroutines can read simultaneously (RLock)
	// - Only one goroutine can write at a time (Lock)
	// This is more efficient than a regular Mutex when reads are frequent
	configMutex sync.RWMutex

	// lastConfigModTime tracks when the config file was last modified.
	// We use this to detect when the file has changed and needs reloading.
	lastConfigModTime time.Time

	// configFilePath is the name of our configuration file.
	configFilePath = "config.json"

	// configCheckInterval determines how often we check for config file changes.
	// 5 seconds is a reasonable balance between responsiveness and performance.
	configCheckInterval = 5 * time.Second
)

// ParserService takes a raw message and its format, and converts it into the canonical format.
//
// Parameters:
//   - payload: The raw message data as bytes (could be JSON, XML, or CSV text)
//   - format: A string indicating the format ("json", "xml", or "csv")
//
// Returns:
//   - *CanonicalMessage: A pointer to our standardized message structure
//   - error: Any error that occurred during parsing
//
// This function demonstrates several Go concepts:
// - Pointer returns (*CanonicalMessage) for efficiency (avoids copying large structs)
// - Multiple return values (Go's idiomatic error handling)
// - Type assertions for safe type conversions
// - Switch statements for handling different cases
func ParserService(payload []byte, format string) (*CanonicalMessage, error) {
	// Create a new CanonicalMessage struct.
	// The & operator creates a pointer to the struct (more efficient than copying)
	// make() initializes the map with zero capacity (it will grow as needed)
	canonicalMsg := &CanonicalMessage{
		Payload: make(map[string]interface{}),
	}

	// Use a switch statement to handle different message formats.
	// This is more efficient and cleaner than multiple if-else statements.
	switch format {
	case "json":
		// Declare a variable to hold the parsed JSON data.
		// map[string]interface{} can hold any JSON structure.
		var jsonData map[string]interface{}

		// json.Unmarshal converts JSON bytes into Go data structures.
		// The & operator passes a pointer to jsonData so Unmarshal can modify it.
		// %w in fmt.Errorf wraps the original error (Go 1.13+ feature)
		if err := json.Unmarshal(payload, &jsonData); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
		// Check that required fields exist before accessing them.
		// The "comma ok" idiom: map access returns (value, exists).
		// We use _ to ignore the value since we only care if the key exists.
		if _, ok := jsonData["type"]; !ok {
			return nil, fmt.Errorf("missing 'type' field in JSON payload")
		}
		if _, ok := jsonData["version"]; !ok {
			return nil, fmt.Errorf("missing 'version' field in JSON payload")
		}
		// Type assertions: convert interface{} values to specific types.
		// The .(string) syntax tells Go "I know this is a string, convert it."
		// If it's not a string, this will panic, but we checked above that the keys exist.
		canonicalMsg.Type = jsonData["type"].(string)
		canonicalMsg.Version = jsonData["version"].(string)
		canonicalMsg.Payload = jsonData
	case "xml":
		// Define an anonymous struct to match the expected XML structure.
		// Anonymous structs are useful when you only need a struct in one place.
		// The xml tags tell Go how to map XML elements to struct fields.
		var xmlData struct {
			XMLName xml.Name // Special field that captures the root element name
			Type    string   `xml:"Type"`    // Maps to <Type> element
			Version string   `xml:"Version"` // Maps to <Version> element
			Fields  []struct {
				Key   string `xml:"Key"`   // Maps to <Key> element
				Value string `xml:"Value"` // Maps to <Value> element
			} `xml:"Field"` // This is a slice because there can be multiple <Field> elements
		}
		// Parse XML into our struct. Similar to JSON unmarshaling.
		if err := xml.Unmarshal(payload, &xmlData); err != nil {
			return nil, fmt.Errorf("failed to parse XML: %w", err)
		}

		// Copy the parsed data to our canonical message.
		canonicalMsg.Type = xmlData.Type
		canonicalMsg.Version = xmlData.Version

		// Range over the Fields slice to build our payload map.
		// The _ ignores the index, we only need the field value.
		for _, field := range xmlData.Fields {
			canonicalMsg.Payload[field.Key] = field.Value
		}
	case "csv":
		// Convert bytes to string, then create a CSV reader.
		// strings.NewReader creates an io.Reader from a string.
		r := csv.NewReader(strings.NewReader(string(payload)))

		// ReadAll() reads the entire CSV file into a 2D slice of strings.
		// records[0] = headers, records[1] = first data row, etc.
		records, err := r.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("failed to parse CSV: %w", err)
		}

		// Validate that we have at least headers and one data row.
		if len(records) < 2 {
			return nil, fmt.Errorf("invalid CSV format: expected at least two rows for headers and data")
		}

		// Extract headers and data from the first two rows.
		headers := records[0] // First row contains column names
		data := records[1]    // Second row contains the actual data

		// Create key-value pairs by matching headers with data.
		// Range over headers gives us both index and value.
		for i, header := range headers {
			canonicalMsg.Payload[header] = data[i]
		}
		// CSV files don't contain type/version information in the data itself.
		// In a real system, this metadata would come from:
		// - File naming conventions (e.g., "customer_data_v1.csv")
		// - Configuration files
		// - Database metadata
		// - API parameters
		canonicalMsg.Type = "FlatFile"
		canonicalMsg.Version = "v1.0"
	default:
		return nil, fmt.Errorf("unsupported message format: %s", format)
	}

	return canonicalMsg, nil
}

// TranslatorService applies the configuration rules to the canonical message.
// This is where the "magic" happens - we transform data from one format to another.
//
// Parameters:
//   - msg: A pointer to the canonical message we want to transform
//
// Returns:
//   - *CanonicalMessage: A new canonical message with transformed data
//   - error: Any error that occurred during translation
//
// This function demonstrates:
// - Mutex usage for thread-safe access to shared data
// - Type assertions and type switches
// - Complex data transformation logic
// - Error handling with logging
func TranslatorService(msg *CanonicalMessage) (*CanonicalMessage, error) {
	// Acquire a read lock on the configuration.
	// RLock() allows multiple readers simultaneously, but blocks writers.
	// defer ensures the lock is released when the function exits, even if there's an error.
	configMutex.RLock()
	defer configMutex.RUnlock()

	// Look up the translation rules based on the message type and version.
	// We create a composite key by combining type and version.
	ruleKey := fmt.Sprintf("%s_%s", msg.Type, msg.Version)

	// Check if we have rules for this message type/version combination.
	// The "comma ok" idiom returns (value, exists).
	rule, exists := translationConfig[ruleKey]
	if !exists {
		return nil, fmt.Errorf("no translation rules found for type %s and version %s", msg.Type, msg.Version)
	}

	// Create a new message for the translated payload.
	// We create a completely new struct rather than modifying the original.
	// This prevents side effects and makes the function safer.
	translatedMsg := &CanonicalMessage{
		Type:    rule.TargetAPI,               // Use the target API name as the new type
		Version: rule.TargetAPI,               // Using target API as a simple version for this example
		Payload: make(map[string]interface{}), // Initialize empty payload map
	}

	// Apply the translation rules. This is where the configuration magic happens.
	// We iterate over each rule in our configuration.
	// sourceKey = field name in the source message
	// targetValue = how to transform that field (could be string, map, etc.)
	for sourceKey, targetValue := range rule.Rules {
		// Check if the source key exists in the incoming payload.
		// If the field doesn't exist in the source message, we skip this rule.
		value, ok := msg.Payload[sourceKey]
		if !ok {
			continue // Skip if the source key is not present.
		}

		// Check the type of the target value to determine the action.
		// Type assertions with the "comma ok" idiom:
		// - If targetValue is a string, targetKey gets the value and isString is true
		// - If targetValue is not a string, targetKey is zero value and isString is false
		if targetKey, isString := targetValue.(string); isString {
			// Simple string mapping: just copy the value to a new field name.
			// No transformation needed - this is the simplest case.
			translatedMsg.Payload[targetKey] = value
		} else if targetMap, isMap := targetValue.(map[string]interface{}); isMap {
			// Complex rule: targetValue is a map, which means either:
			// 1. A transformation operation (has "op" field)
			// 2. A nested object mapping (maps nested fields)
			if op, opExists := targetMap["op"].(string); opExists {
				// This is a transformation operation.
				// Use a switch statement to handle different transformation types.
				switch op {
				case "toInt":
					// Convert string to integer (useful for prices, counts, etc.)
					if targetKey, targetExists := targetMap["target"].(string); targetExists {
						if val, ok := value.(string); ok {
							// strconv.Atoi converts a string to an integer
							intValue, err := strconv.Atoi(val)
							if err != nil {
								// Log the error but don't crash - just skip this field
								log.Printf("Warning: Failed to convert '%s' to int for key '%s'. Skipping.", val, targetKey)
								continue
							}
							translatedMsg.Payload[targetKey] = intValue
						} else {
							log.Printf("Warning: Value for key '%s' is not a string, cannot apply toInt operation. Skipping.", sourceKey)
						}
					} else {
						log.Printf("Warning: Missing 'target' field in toInt operation for key '%s'. Skipping.", sourceKey)
					}
				case "formatDate":
					// Convert date from one format to another (e.g., ISO to MM/DD/YYYY)
					// Extract the source and target date formats from the configuration
					if targetKey, targetExists := targetMap["target"].(string); targetExists {
						sourceFormat, sourceFormatOk := targetMap["sourceFormat"].(string)
						targetFormat, targetFormatOk := targetMap["targetFormat"].(string)

						if !sourceFormatOk || !targetFormatOk {
							log.Printf("Warning: Invalid date format configuration for key '%s'. Skipping.", sourceKey)
							continue
						}

						if val, ok := value.(string); ok {
							// Parse the date string using the source format
							// Go uses a specific reference time: Mon Jan 2 15:04:05 MST 2006 (Unix time)
							t, err := time.Parse(sourceFormat, val)
							if err != nil {
								log.Printf("Warning: Failed to parse date '%s' with format '%s'. Skipping. Error: %v", val, sourceFormat, err)
								continue
							}
							// Format the parsed time using the target format
							translatedMsg.Payload[targetKey] = t.Format(targetFormat)
						} else {
							log.Printf("Warning: Value for key '%s' is not a string, cannot apply formatDate operation. Skipping.", sourceKey)
						}
					} else {
						log.Printf("Warning: Missing 'target' field in formatDate operation for key '%s'. Skipping.", sourceKey)
					}
				case "formatPhoneNumber":
					// Format phone numbers to a standard (XXX) XXX-XXXX format
					if targetKey, targetExists := targetMap["target"].(string); targetExists {
						if val, ok := value.(string); ok {
							// Use a regex to remove any non-digit characters.
							// [^0-9] means "any character that is NOT a digit"
							re := regexp.MustCompile(`[^0-9]`)
							cleanedNumber := re.ReplaceAllString(val, "")

							// Validate that we have exactly 10 digits (US phone number)
							if len(cleanedNumber) == 10 {
								// Format as (XXX) XXX-XXXX using string slicing
								// cleanedNumber[0:3] gets characters 0, 1, 2
								formattedNumber := fmt.Sprintf("(%s) %s-%s", cleanedNumber[0:3], cleanedNumber[3:6], cleanedNumber[6:10])
								translatedMsg.Payload[targetKey] = formattedNumber
							} else {
								log.Printf("Warning: Phone number '%s' is not 10 digits. Skipping.", val)
							}
						} else {
							log.Printf("Warning: Value for key '%s' is not a string, cannot format phone number. Skipping.", sourceKey)
						}
					} else {
						log.Printf("Warning: Missing 'target' field in formatPhoneNumber operation for key '%s'. Skipping.", sourceKey)
					}
				case "centsToFloat":
					// Convert cents (integer) to dollars (float) for price formatting
					if targetKey, targetExists := targetMap["target"].(string); targetExists {
						if val, ok := value.(string); ok {
							// First convert string to integer (cents)
							centsValue, err := strconv.Atoi(val)
							if err != nil {
								log.Printf("Warning: Failed to convert '%s' to int for key '%s'. Skipping.", val, targetKey)
								continue
							}
							// Convert cents to dollars by dividing by 100
							dollarValue := float64(centsValue) / 100.0
							translatedMsg.Payload[targetKey] = dollarValue
						} else {
							log.Printf("Warning: Value for key '%s' is not a string, cannot apply centsToFloat operation. Skipping.", sourceKey)
						}
					} else {
						log.Printf("Warning: Missing 'target' field in centsToFloat operation for key '%s'. Skipping.", sourceKey)
					}
				case "duplicateToFields":
					// Duplicate a single field value to multiple target fields
					// This is useful when the same ID needs to be stored in multiple fields
					// (e.g., CustomerID and ProspectID for B2B customers)
					if targets, ok := targetMap["targets"].([]interface{}); ok {
						for _, target := range targets {
							if targetKey, isString := target.(string); isString {
								translatedMsg.Payload[targetKey] = value
							} else {
								log.Printf("Warning: Invalid target field name in duplicateToFields operation. Skipping.")
							}
						}
					} else {
						log.Printf("Warning: Invalid targets array in duplicateToFields operation for key '%s'. Skipping.", sourceKey)
					}
				default:
					// Handle unknown operators gracefully
					log.Printf("Warning: Unknown operator '%s'. Skipping rule for key '%s'.", op, sourceKey)
				}
			} else {
				// This is a nested object mapping (no "op" field).
				// Example: {"FirstName": "first", "LastName": "last"}
				// This extracts nested fields from the source object.
				nestedMap := make(map[string]interface{})

				// Iterate over each nested mapping rule
				for nestedSourceKey, nestedTargetKey := range targetMap {
					// Check if the source value is actually a nested object
					if sourceMap, isSourceMap := value.(map[string]interface{}); isSourceMap {
						// Extract the nested value and map it to the target key
						if nestedValue, nestedOk := sourceMap[nestedSourceKey]; nestedOk {
							// nestedTargetKey is interface{}, so we need to assert it's a string
							if targetKeyStr, isString := nestedTargetKey.(string); isString {
								nestedMap[targetKeyStr] = nestedValue
							} else {
								log.Printf("Warning: Invalid nested target key type for '%s'. Skipping.", nestedSourceKey)
							}
						}
					}
				}
				// Store the nested map in the translated message
				translatedMsg.Payload[sourceKey] = nestedMap
			}
		}
	}

	return translatedMsg, nil
}

// ForwarderService simulates sending the final translated message to an external application.
// In a real system, this would make HTTP requests, send to message queues, etc.
//
// Parameters:
//   - msg: A pointer to the canonical message to forward
//
// Returns:
//   - error: Any error that occurred during forwarding
//
// This function demonstrates:
// - JSON marshaling with pretty printing
// - Error wrapping
// - Logging for debugging/monitoring
func ForwarderService(msg *CanonicalMessage) error {
	// Determine the output format based on the target API name
	var finalPayload string
	var err error

	if strings.Contains(msg.Type, "CSV") {
		// Convert to CSV format for CSV targets
		finalPayload, err = convertToCSV(msg.Payload)
		if err != nil {
			return fmt.Errorf("failed to convert to CSV: %w", err)
		}
	} else {
		// Default to JSON format for other targets
		jsonBytes, jsonErr := json.MarshalIndent(msg.Payload, "", "  ")
		if jsonErr != nil {
			return fmt.Errorf("failed to marshal final payload: %w", jsonErr)
		}
		finalPayload = string(jsonBytes)
	}

	// In a real application, this would be an HTTP, WebSocket, or other API call.
	// For this demo, we just log the message that would be sent.
	log.Printf("Forwarding message to target API: %s", msg.Type)
	log.Printf("Final payload:\n%s\n", finalPayload)
	return nil
}

// convertToCSV converts a map payload to CSV format
// This demonstrates how to output data in different formats based on target requirements
func convertToCSV(payload map[string]interface{}) (string, error) {
	if len(payload) == 0 {
		return "", fmt.Errorf("empty payload cannot be converted to CSV")
	}

	// Sort keys for consistent output
	var sortedKeys []string
	for key := range payload {
		sortedKeys = append(sortedKeys, key)
	}
	sort.Strings(sortedKeys)

	// Build headers and values
	var headers []string
	var values []string
	for _, key := range sortedKeys {
		headers = append(headers, key)
		// Format values appropriately for CSV
		value := payload[key]
		if floatVal, isFloat := value.(float64); isFloat {
			// Format float values without scientific notation and with appropriate precision
			values = append(values, fmt.Sprintf("%.2f", floatVal))
		} else {
			// Use default formatting for other types
			values = append(values, fmt.Sprintf("%v", value))
		}
	}

	// Create CSV format: headers on first line, values on second line
	csvOutput := strings.Join(headers, ",") + "\n" + strings.Join(values, ",")
	return csvOutput, nil
}

// loadConfigFromFile loads the configuration from a JSON file.
// This function demonstrates file I/O, JSON parsing, and mutex usage.
//
// Returns:
//   - error: Any error that occurred during loading
func loadConfigFromFile() error {
	log.Println("Loading configuration from file:", configFilePath)

	// Open the configuration file for reading.
	file, err := os.Open(configFilePath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	// defer ensures the file is closed when the function exits.
	// This is important to prevent file handle leaks.
	defer file.Close()

	// Create a JSON decoder that reads from the file.
	// This is more efficient than reading the entire file into memory first.
	decoder := json.NewDecoder(file)

	// Declare a variable to hold the loaded configuration.
	var loadedConfig map[string]ConfigRule

	// Decode the JSON into our configuration structure.
	if err := decoder.Decode(&loadedConfig); err != nil {
		return fmt.Errorf("failed to decode config JSON: %w", err)
	}

	// Acquire a write lock to update the global configuration.
	// Write locks are exclusive - no other goroutines can read or write.
	configMutex.Lock()
	defer configMutex.Unlock()

	// Update the global configuration.
	translationConfig = loadedConfig
	log.Println("Configuration successfully loaded.")
	return nil
}

// watchConfigChanges checks the config file for updates and reloads it if necessary.
// This function runs in a separate goroutine and demonstrates:
// - Goroutines and concurrent programming
// - Tickers for periodic operations
// - File system monitoring
// - Error handling in background processes
func watchConfigChanges() {
	// Create a ticker that fires every configCheckInterval (5 seconds).
	// Tickers are perfect for periodic operations.
	ticker := time.NewTicker(configCheckInterval)
	// defer ensures the ticker is stopped when the function exits.
	// This prevents goroutine leaks.
	defer ticker.Stop()

	// Range over the ticker channel.
	// Each time the ticker fires, we get a timestamp.
	// We ignore the timestamp with _ since we only care about the timing.
	for range ticker.C {
		// Check if the config file still exists and get its modification time.
		fileInfo, err := os.Stat(configFilePath)
		if err != nil {
			// Log the error but don't crash - the file might be temporarily unavailable
			log.Printf("Error checking config file: %v", err)
			continue
		}

		// Compare modification times to detect changes.
		modTime := fileInfo.ModTime()
		if modTime.After(lastConfigModTime) {
			log.Println("Configuration file has been modified. Reloading...")
			if err := loadConfigFromFile(); err != nil {
				log.Printf("Failed to reload configuration: %v", err)
			} else {
				// Update our tracking variable only on successful reload
				lastConfigModTime = modTime
			}
		}
	}
}

func main() {
	// This is the entry point of our application.
	// It demonstrates:
	// - File creation and management
	// - Goroutine usage
	// - Error handling with log.Fatalf
	// - The complete message processing pipeline
	//
	// A new, separate file is needed to store the configuration.
	// In a production environment, this file would be placed next to the executable.
	configContent := `
{
	"CustomerProfile_v1.0": {
		"source_api": "CustomerProfile_v1.0",
		"target_api": "CustomerCRM_v2.0",
		"rules": {
			"ID":      "CustomerID",
			"Name":    "CustomerFullName",
			"Address": "CustomerLocation"
		}
	},
	"CustomerProfile_v1.1": {
		"source_api": "CustomerProfile_v1.1",
		"target_api": "CustomerCRM_v2.0",
		"rules": {
			"customer_id": "CustomerID",
			"full_name":   "CustomerFullName",
			"location":    "CustomerLocation",
			"country":     "CustomerCountry"
		}
	},
	"CustomerProfile_v2.0": {
		"source_api": "CustomerProfile_v2.0",
		"target_api": "CustomerCRM_v3.0",
		"rules": {
			"Name": {
				"FirstName": "first",
				"LastName":  "last"
			},
			"Email": "CustomerEmail",
			"Phone": "CustomerPhone"
		}
	},
	"UserProfile_v1.0": {
		"source_api": "UserProfile_v1.0",
		"target_api": "UserCRM_v1.0",
		"rules": {
			"first_name": "firstName",
			"last_name":  "lastName",
			"email":      "emailAddress"
		}
	},
	"FlatFile_v1.0": {
		"source_api": "FlatFile_v1.0",
		"target_api": "InventoryAPI_v1.0",
		"rules": {
			"sku":       "inventory_id",
			"item_name": "product_name",
			"quantity":  "item_count",
			"category":  "product_category",
			"type":      "product_type",
			"material":  "product_material",
			"warehouse_location": "storage_location",
			"supplier":  "vendor_name",
			"cost":      "unit_cost",
			"reorder_level": "min_stock_threshold"
		}
	},
	"Order_v1.0": {
		"source_api": "Order_v1.0",
		"target_api": "Billing_v2.0",
		"rules": {
			"order_id": "orderId",
			"total_price": {
				"op":     "toInt",
				"target": "totalPriceInCents"
			},
			"order_date": {
				"op":           "formatDate",
				"sourceFormat": "2006-01-02T15:04:05Z",
				"targetFormat": "2006-01-02",
				"target":       "billDate"
			},
			"items": "lineItems"
		}
	},
	"Contact_v1.0": {
		"source_api": "Contact_v1.0",
		"target_api": "CustomerService_v1.0",
		"rules": {
			"name":  "name",
			"phone": {
				"op":     "formatPhoneNumber",
				"target": "formattedPhone"
			}
		}
	},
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
			},
			"category": "product_category"
		}
	},
	"B2BCustomer_v1.0": {
		"source_api": "B2BCustomer_v1.0",
		"target_api": "CustomerCSV_v1.0",
		"rules": {
			"customer_id": {
				"op": "duplicateToFields",
				"targets": ["CustomerID", "ProspectID"]
			},
			"company_name": "CompanyName",
			"contact_person": "ContactPerson",
			"email": "Email",
			"phone": "Phone",
			"industry": "Industry",
			"company_size": "CompanySize"
		}
	}
}
`
	err := os.WriteFile(configFilePath, []byte(configContent), 0644)
	if err != nil {
		log.Fatalf("Failed to create initial config file: %v", err)
	}

	// Load initial configuration from the file.
	// log.Fatalf will terminate the program if this fails.
	if err := loadConfigFromFile(); err != nil {
		log.Fatalf("Initial configuration load failed: %v", err)
	}

	// Get the initial modification time so we can detect future changes.
	fileInfo, err := os.Stat(configFilePath)
	if err != nil {
		log.Fatalf("Failed to get initial file info: %v", err)
	}
	lastConfigModTime = fileInfo.ModTime()

	// Start a goroutine to watch for configuration changes.
	// The "go" keyword starts a new goroutine (lightweight thread).
	// This runs concurrently with the main goroutine.
	go watchConfigChanges()

	// --- Example 1: JSON to JSON Translation (CustomerProfile v1.0) ---
	// This demonstrates the complete message processing pipeline:
	// 1. Parse raw JSON into canonical format
	// 2. Apply translation rules
	// 3. Forward to target system
	log.Println("-----------------------------------------------------")
	log.Println("--- Processing JSON Message (CustomerProfile v1.0) ---")

	// Raw JSON message as bytes (this would come from an API, file, etc.)
	jsonPayloadV1 := []byte(`
		{
			"type": "CustomerProfile",
			"version": "v1.0",
			"ID": "12345",
			"Name": "John Doe",
			"Address": "123 Main St"
		}
	`)

	// Step 1: Parse the raw JSON into our canonical format
	canonicalMsg, err := ParserService(jsonPayloadV1, "json")
	if err != nil {
		log.Fatalf("Error during JSON v1 parsing: %v", err)
	}
	// %+v prints structs with field names (useful for debugging)
	fmt.Printf("Parsed Canonical Message (v1):\n%+v\n\n", canonicalMsg)

	// Step 2: Apply translation rules to transform the data
	translatedMsg, err := TranslatorService(canonicalMsg)
	if err != nil {
		log.Fatalf("Error during JSON v1 translation: %v", err)
	}
	fmt.Printf("Translated Canonical Message (v1):\n%+v\n\n", translatedMsg)

	// Step 3: Forward the transformed message to the target system
	ForwarderService(translatedMsg)
	log.Println("-----------------------------------------------------")

	// --- Example 2: XML to CSV Translation (ProductCatalog v1.0) ---
	// This demonstrates XML message processing with data type transformations:
	// 1. Parse XML message into canonical format
	// 2. Apply translation rules with type conversions
	// 3. Forward to CSV-compatible target system
	log.Println("--- Processing XML Message (ProductCatalog v1.0) ---")

	// Raw XML message as bytes (this would come from an API, file, etc.)
	xmlPayload := []byte(`
		<ProductCatalog>
			<Type>ProductCatalog</Type>
			<Version>v1.0</Version>
			<Field>
				<Key>product_id</Key>
				<Value>PROD-001</Value>
			</Field>
			<Field>
				<Key>product_name</Key>
				<Value>Wireless Headphones</Value>
			</Field>
			<Field>
				<Key>stock_quantity</Key>
				<Value>150</Value>
			</Field>
			<Field>
				<Key>unit_price</Key>
				<Value>9999</Value>
			</Field>
			<Field>
				<Key>category</Key>
				<Value>Electronics</Value>
			</Field>
		</ProductCatalog>
	`)

	// Step 1: Parse the raw XML into our canonical format
	canonicalMsgXML, err := ParserService(xmlPayload, "xml")
	if err != nil {
		log.Fatalf("Error during XML parsing: %v", err)
	}
	fmt.Printf("Parsed Canonical Message (XML):\n%+v\n\n", canonicalMsgXML)

	// Step 2: Apply translation rules to transform the data
	// This will convert string values to integers for quantity and price
	translatedMsgXML, err := TranslatorService(canonicalMsgXML)
	if err != nil {
		log.Fatalf("Error during XML translation: %v", err)
	}
	fmt.Printf("Translated Canonical Message (XML):\n%+v\n\n", translatedMsgXML)

	// Step 3: Forward the transformed message to the target system
	// The output is now in CSV-compatible format for inventory systems
	ForwarderService(translatedMsgXML)
	log.Println("-----------------------------------------------------")

	// --- Example 3: JSON to JSON Translation (CustomerProfile v1.1 with country) ---
	// This demonstrates the expanded CustomerProfile v1.1 with the new country field
	log.Println("--- Processing JSON Message (CustomerProfile v1.1 with country) ---")

	// Raw JSON message as bytes with the new country field
	jsonPayloadV11 := []byte(`
		{
			"type": "CustomerProfile",
			"version": "v1.1",
			"customer_id": "67890",
			"full_name": "Jane Smith",
			"location": "456 Oak Avenue",
			"country": "United States"
		}
	`)

	// Step 1: Parse the raw JSON into our canonical format
	canonicalMsgV11, err := ParserService(jsonPayloadV11, "json")
	if err != nil {
		log.Fatalf("Error during JSON v1.1 parsing: %v", err)
	}
	fmt.Printf("Parsed Canonical Message (v1.1):\n%+v\n\n", canonicalMsgV11)

	// Step 2: Apply translation rules to transform the data
	translatedMsgV11, err := TranslatorService(canonicalMsgV11)
	if err != nil {
		log.Fatalf("Error during JSON v1.1 translation: %v", err)
	}
	fmt.Printf("Translated Canonical Message (v1.1):\n%+v\n\n", translatedMsgV11)

	// Step 3: Forward the transformed message to the target system
	ForwarderService(translatedMsgV11)
	log.Println("-----------------------------------------------------")

	// --- Example 4: CSV to JSON Translation (FlatFile v1.0 with expanded inventory fields) ---
	// This demonstrates the expanded FlatFile v1.0 with additional product and inventory fields
	log.Println("--- Processing CSV Message (FlatFile v1.0 with expanded fields) ---")

	// Raw CSV message as bytes with expanded inventory fields
	csvPayload := []byte(`sku,item_name,quantity,category,type,material,warehouse_location,supplier,cost,reorder_level
INV-001,Wireless Mouse,250,Electronics,Computer Accessory,Plastic,Warehouse A,TechSupply Inc,12.50,50`)

	// Step 1: Parse the raw CSV into our canonical format
	canonicalMsgCSV, err := ParserService(csvPayload, "csv")
	if err != nil {
		log.Fatalf("Error during CSV parsing: %v", err)
	}
	fmt.Printf("Parsed Canonical Message (CSV):\n%+v\n\n", canonicalMsgCSV)

	// Step 2: Apply translation rules to transform the data
	translatedMsgCSV, err := TranslatorService(canonicalMsgCSV)
	if err != nil {
		log.Fatalf("Error during CSV translation: %v", err)
	}
	fmt.Printf("Translated Canonical Message (CSV):\n%+v\n\n", translatedMsgCSV)

	// Step 3: Forward the transformed message to the target system
	ForwarderService(translatedMsgCSV)
	log.Println("-----------------------------------------------------")

	// --- Example 5: XML to CSV Translation (B2B Customer with ID duplication) ---
	// This demonstrates XML message processing for B2B customers where the same ID
	// needs to be stored in both CustomerID and ProspectID fields since we don't know
	// if this is a signed customer or just a prospect
	log.Println("--- Processing XML Message (B2B Customer v1.0 with ID duplication) ---")

	// Raw XML message as bytes for B2B customer data
	xmlPayloadB2B := []byte(`
		<B2BCustomer>
			<Type>B2BCustomer</Type>
			<Version>v1.0</Version>
			<Field>
				<Key>customer_id</Key>
				<Value>B2B-ABC123XYZ</Value>
			</Field>
			<Field>
				<Key>company_name</Key>
				<Value>TechCorp Solutions Inc.</Value>
			</Field>
			<Field>
				<Key>contact_person</Key>
				<Value>Sarah Johnson</Value>
			</Field>
			<Field>
				<Key>email</Key>
				<Value>sarah.johnson@techcorp.com</Value>
			</Field>
			<Field>
				<Key>phone</Key>
				<Value>+1-555-123-4567</Value>
			</Field>
			<Field>
				<Key>industry</Key>
				<Value>Technology</Value>
			</Field>
			<Field>
				<Key>company_size</Key>
				<Value>500-1000 employees</Value>
			</Field>
		</B2BCustomer>
	`)

	// Step 1: Parse the raw XML into our canonical format
	canonicalMsgB2B, err := ParserService(xmlPayloadB2B, "xml")
	if err != nil {
		log.Fatalf("Error during B2B XML parsing: %v", err)
	}
	fmt.Printf("Parsed Canonical Message (B2B XML):\n%+v\n\n", canonicalMsgB2B)

	// Step 2: Apply translation rules to transform the data
	// This will duplicate the customer_id to both CustomerID and ProspectID fields
	translatedMsgB2B, err := TranslatorService(canonicalMsgB2B)
	if err != nil {
		log.Fatalf("Error during B2B XML translation: %v", err)
	}
	fmt.Printf("Translated Canonical Message (B2B XML):\n%+v\n\n", translatedMsgB2B)

	// Step 3: Forward the transformed message to the target system
	// The output will be in CSV format for customer management systems
	ForwarderService(translatedMsgB2B)
	log.Println("-----------------------------------------------------")

	// The rest of the main function is identical to the previous version,
	// demonstrating that the core logic is unchanged by the externalized config.
	// ... (rest of the main function remains the same)

	// Keep the program running to allow the file watcher to work.
	// The select{} statement blocks forever, which is common in:
	// - Web servers
	// - Message queue consumers
	// - Background services
	// - Any long-running application
	//
	// In a real microservice, this would be the main application loop
	// where you'd handle incoming requests, process messages, etc.
	select {}
}
