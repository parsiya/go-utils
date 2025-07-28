package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// StructToString converts a struct into a JSON string.
// HTML characters are not escaped (< > & remain unescaped).
//
// Examples:
//
//	StructToString(user, false)    // compact JSON
//	StructToString(config, true)   // indented JSON
//	StructToString(data, false)    // {"key":"value"}
func StructToString(v any, indent bool) (string, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	// Do not escape < > & in HTML.
	encoder.SetEscapeHTML(false)
	if indent {
		encoder.SetIndent("", "    ")
	}

	if err := encoder.Encode(v); err != nil {
		return "", fmt.Errorf("json.StructToString: failed to marshal: %w", err)
	}

	// Remove trailing newline that Encode() adds.
	result := buf.String()
	return strings.TrimSuffix(result, "\n"), nil
}

// StructToWriter converts a struct to JSON and writes it to an io.Writer.
// HTML characters are not escaped (< > & remain unescaped).
// The output will have an indent if the indent parameter is true.
//
// Examples:
//
//	StructToWriter(user, os.Stdout, false)    // write compact JSON to stdout
//	StructToWriter(config, file, true)        // write indented JSON to file
//	StructToWriter(data, &buffer, false)      // write compact JSON to buffer
func StructToWriter(v any, w io.Writer, indent bool) error {
	encoder := json.NewEncoder(w)
	// Do not escape < > &.
	encoder.SetEscapeHTML(false)
	if indent {
		encoder.SetIndent("", "    ")
	}

	if err := encoder.Encode(v); err != nil {
		return fmt.Errorf("json.StructToWriter: failed to marshal: %w", err)
	}

	return nil
}
