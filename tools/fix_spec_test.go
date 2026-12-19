package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestConfiguredSpecURL(t *testing.T) {
	t.Setenv("OMADA_OPENAPI_URL", "")
	t.Setenv("OMADA_OPENAPI_VERSION", "")
	if got := configuredSpecURL(); !strings.Contains(got, "doc_oc_network_6.4.0/") {
		t.Fatalf("default URL = %q", got)
	}
	t.Setenv("OMADA_OPENAPI_VERSION", "6.5.0")
	if got := configuredSpecURL(); !strings.Contains(got, "doc_oc_network_6.5.0/") {
		t.Fatalf("versioned URL = %q", got)
	}
	t.Setenv("OMADA_OPENAPI_URL", "https://example.com/spec")
	if got := configuredSpecURL(); got != "https://example.com/spec" {
		t.Fatalf("override URL = %q", got)
	}
}

func TestExtractSpec(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr bool
	}{
		{"direct", `{"openapi":"3.0.1"}`, `{"openapi":"3.0.1"}`, false},
		{"envelope", `{"code":"OK","data":{"openapi":"3.0.1","paths":{}}}`, `{"openapi":"3.0.1","paths":{}}`, false},
		{"upstream error", `{"code":"ERROR","data":null}`, "", true},
		{"missing document", `{"code":"OK","data":{}}`, "", true},
		{"invalid JSON", `{`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractSpec([]byte(tt.body))
			if (err != nil) != tt.wantErr {
				t.Fatalf("extractSpec error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Fatalf("extractSpec = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStripUnexpectedMetadata(t *testing.T) {
	input := `{
		"parameters":[{"schema":{"type":"string","types":["string"],"exampleSetFlag":false}}],
		"content":{"application/json":{"exampleSetFlag":false,"schema":{"$ref":"#/components/schemas/Test","exampleSetFlag":false}}},
		"example":{"schema":{"types":["keep"],"exampleSetFlag":true},"content":{"application/json":{"exampleSetFlag":true}}},
		"properties":{"types":{"type":"array","items":{"type":"string"}}}
	}`
	want := `{
		"parameters":[{"schema":{"type":"string"}}],
		"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Test"}}},
		"example":{"schema":{"types":["keep"],"exampleSetFlag":true},"content":{"application/json":{"exampleSetFlag":true}}},
		"properties":{"types":{"type":"array","items":{"type":"string"}}}
	}`
	var got, expected interface{}
	if err := json.Unmarshal([]byte(input), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	stripUnexpectedMetadata(got)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("unexpected result:\ngot  %#v\nwant %#v", got, expected)
	}
}

func TestDeduplicateSchemaEnums(t *testing.T) {
	input := `{
		"components": {
			"schemas": {
				"Query": {
					"type": "object",
					"properties": {
						"sorts": {"additionalProperties": {"type": "string", "enum": ["asc", "desc", "asc", "desc"]}},
						"enum": {"type": "string", "enum": ["x", "x", "y"]},
						"objects": {"items": {"enum": [{"a": 1}, {"a": 1}, {"a": 2}]}},
						"composed": {"oneOf": [{"enum": [1, 1, 2]}]}
					},
					"example": {"enum": ["keep", "keep"]}
				}
			}
		},
		"paths": {"/test": {"get": {"parameters": [
			{"schema": {"enum": ["a", "a", "b"]}, "example": {"enum": [1, 1]}}
		]}}}
	}`
	want := `{
		"components": {
			"schemas": {
				"Query": {
					"type": "object",
					"properties": {
						"sorts": {"additionalProperties": {"type": "string", "enum": ["asc", "desc"]}},
						"enum": {"type": "string", "enum": ["x", "y"]},
						"objects": {"items": {"enum": [{"a": 1}, {"a": 2}]}},
						"composed": {"oneOf": [{"enum": [1, 2]}]}
					},
					"example": {"enum": ["keep", "keep"]}
				}
			}
		},
		"paths": {"/test": {"get": {"parameters": [
			{"schema": {"enum": ["a", "b"]}, "example": {"enum": [1, 1]}}
		]}}}
	}`
	var got, expected map[string]interface{}
	if err := json.Unmarshal([]byte(input), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if removed := deduplicateSchemaEnums(got); removed != 6 {
		t.Fatalf("removed %d duplicate enum values, want 6", removed)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("unexpected result:\ngot  %#v\nwant %#v", got, expected)
	}
}

func TestFixSpecAddsMissingPathParameter(t *testing.T) {
	raw := []byte(`{"openapi":"3.0.1","paths":{"/sites/{siteId}":{"get":{"parameters":[{"name":"filter","in":"query","schema":{"type":"string","types":["string"],"exampleSetFlag":false,"enum":["a","a","b"]}}]}}},"components":{"schemas":{}}}`)
	fixed, err := fixSpec(raw)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Paths map[string]struct {
			Get struct {
				Parameters []struct {
					Name     string                 `json:"name"`
					In       string                 `json:"in"`
					Required bool                   `json:"required"`
					Schema   map[string]interface{} `json:"schema"`
				} `json:"parameters"`
			} `json:"get"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(fixed, &result); err != nil {
		t.Fatal(err)
	}
	params := result.Paths["/sites/{siteId}"].Get.Parameters
	if len(params) != 2 || params[1].Name != "siteId" || params[1].In != "path" || !params[1].Required {
		t.Fatalf("unexpected parameters: %#v", params)
	}
	if !reflect.DeepEqual(params[0].Schema, map[string]interface{}{"type": "string", "enum": []interface{}{"a", "b"}}) {
		t.Fatalf("unexpected filter schema: %#v", params[0].Schema)
	}
}
