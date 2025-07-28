package json

import (
	"bytes"
	"strings"
	"testing"
)

type TestStruct struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Email   string `json:"email"`
	Active  bool   `json:"active"`
	HTMLTag string `json:"html_tag"`
}

func TestStructToString(t *testing.T) {
	testData := TestStruct{
		Name:    "John Doe",
		Age:     30,
		Email:   "john@example.com",
		Active:  true,
		HTMLTag: "<script>alert('test')</script>",
	}

	// Test compact JSON.
	compact, err := StructToString(testData, false)
	if err != nil {
		t.Fatalf("StructToString failed: %v", err)
	}

	// Should not contain newlines or indentation.
	if strings.Contains(compact, "\n") || strings.Contains(compact, "    ") {
		t.Errorf("Compact JSON should not contain newlines or indentation, got: %s", compact)
	}

	// Should contain HTML characters unescaped.
	if !strings.Contains(compact, "<script>alert('test')</script>") {
		t.Errorf("HTML characters should not be escaped, got: %s", compact)
	}

	// Test indented JSON.
	indented, err := StructToString(testData, true)
	if err != nil {
		t.Fatalf("StructToString with indent failed: %v", err)
	}

	// Should contain indentation.
	if !strings.Contains(indented, "    ") {
		t.Errorf("Indented JSON should contain indentation, got: %s", indented)
	}

	// Should contain HTML characters unescaped.
	if !strings.Contains(indented, "<script>alert('test')</script>") {
		t.Errorf("HTML characters should not be escaped in indented JSON, got: %s", indented)
	}

	// Should not end with newline.
	if strings.HasSuffix(compact, "\n") {
		t.Errorf("Compact JSON should not end with newline")
	}
	if strings.HasSuffix(indented, "\n") {
		t.Errorf("Indented JSON should not end with newline")
	}
}

func TestStructToStringInvalidInput(t *testing.T) {
	// Test with invalid input (function that cannot be marshaled).
	invalidData := func() {}
	_, err := StructToString(invalidData, false)
	if err == nil {
		t.Error("Expected error for invalid input, got nil")
	}
}

func TestStructToWriter(t *testing.T) {
	testData := TestStruct{
		Name:    "Jane Smith",
		Age:     25,
		Email:   "jane@example.com",
		Active:  false,
		HTMLTag: "<div>content & more</div>",
	}

	// Test compact JSON to writer.
	var compactBuf bytes.Buffer
	err := StructToWriter(testData, &compactBuf, false)
	if err != nil {
		t.Fatalf("StructToWriter failed: %v", err)
	}

	compactResult := compactBuf.String()
	// Should contain HTML characters unescaped.
	if !strings.Contains(compactResult, "<div>content & more</div>") {
		t.Errorf("HTML characters should not be escaped, got: %s", compactResult)
	}

	// Test indented JSON to writer.
	var indentedBuf bytes.Buffer
	err = StructToWriter(testData, &indentedBuf, true)
	if err != nil {
		t.Fatalf("StructToWriter with indent failed: %v", err)
	}

	indentedResult := indentedBuf.String()
	// Should contain indentation.
	if !strings.Contains(indentedResult, "    ") {
		t.Errorf("Indented JSON should contain indentation, got: %s", indentedResult)
	}

	// Should contain HTML characters unescaped.
	if !strings.Contains(indentedResult, "<div>content & more</div>") {
		t.Errorf("HTML characters should not be escaped in indented JSON, got: %s", indentedResult)
	}
}

func TestStructToWriterInvalidInput(t *testing.T) {
	// Test with invalid input (function that cannot be marshaled).
	invalidData := func() {}
	var buf bytes.Buffer
	err := StructToWriter(invalidData, &buf, false)
	if err == nil {
		t.Error("Expected error for invalid input, got nil")
	}
}

func TestHTMLEscaping(t *testing.T) {
	testData := struct {
		HTML string `json:"html"`
	}{
		HTML: "<script>alert('xss')</script> & other < > chars",
	}

	// Test StructToString.
	result, err := StructToString(testData, false)
	if err != nil {
		t.Fatalf("StructToString failed: %v", err)
	}

	// HTML characters should not be escaped.
	expected := `{"html":"<script>alert('xss')</script> & other < > chars"}`
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}

	// Test StructToWriter.
	var buf bytes.Buffer
	err = StructToWriter(testData, &buf, false)
	if err != nil {
		t.Fatalf("StructToWriter failed: %v", err)
	}

	// Remove the trailing newline that encoder adds.
	writerResult := strings.TrimSuffix(buf.String(), "\n")
	if writerResult != expected {
		t.Errorf("Expected %s, got %s", expected, writerResult)
	}
}

func TestEmptyStruct(t *testing.T) {
	emptyData := struct{}{}

	// Test StructToString.
	result, err := StructToString(emptyData, false)
	if err != nil {
		t.Fatalf("StructToString failed: %v", err)
	}
	if result != "{}" {
		t.Errorf("Expected {}, got %s", result)
	}

	// Test StructToWriter.
	var buf bytes.Buffer
	err = StructToWriter(emptyData, &buf, false)
	if err != nil {
		t.Fatalf("StructToWriter failed: %v", err)
	}
	// Note: encoder adds a newline, so we expect "{}\n".
	if buf.String() != "{}\n" {
		t.Errorf("Expected {}\\n, got %s", buf.String())
	}
}
