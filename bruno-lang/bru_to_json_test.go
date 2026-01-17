package bruno

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBruToJSON_Basic(t *testing.T) {
	input := `meta {
  name: test request
  type: http
  seq: 1
}

get {
  url: https://httpbin.org/get
}
`

	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	// Check that we got a result
	if result == nil {
		t.Fatal("Result is nil")
	}

	// Check meta
	if meta, ok := result["meta"].(*Meta); ok {
		if meta.Name != "test request" {
			t.Errorf("Expected name 'test request', got '%s'", meta.Name)
		}
		if meta.Type != "http" {
			t.Errorf("Expected type 'http', got '%s'", meta.Type)
		}
	} else {
		t.Error("Meta not found or wrong type")
	}

	// Check HTTP
	if http, ok := result["http"].(*HTTPRequest); ok {
		if http.Method != "get" {
			t.Errorf("Expected method 'get', got '%s'", http.Method)
		}
		if http.URL != "https://httpbin.org/get" {
			t.Errorf("Expected URL 'https://httpbin.org/get', got '%s'", http.URL)
		}
	} else {
		t.Error("HTTP not found or wrong type")
	}

	// Test JSON output
	jsonStr, err := BruToJSONString(input)
	if err != nil {
		t.Fatalf("Failed to convert to JSON string: %v", err)
	}

	var jsonResult map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &jsonResult); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if jsonResult["meta"] == nil {
		t.Error("JSON output missing meta")
	}
}

func TestBruToJSON_WithHeaders(t *testing.T) {
	input := `meta {
  name: test
  type: http
  seq: 1
}

get {
  url: https://httpbin.org/get
}

headers {
  content-type: application/json
  authorization: Bearer token123
}
`

	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if headers, ok := result["headers"].([]KeyValuePair); ok {
		if len(headers) != 2 {
			t.Errorf("Expected 2 headers, got %d", len(headers))
		}
		foundContentType := false
		for _, h := range headers {
			if h.Name == "content-type" && h.Value == "application/json" {
				foundContentType = true
			}
		}
		if !foundContentType {
			t.Error("content-type header not found")
		}
	} else {
		t.Error("Headers not found or wrong type")
	}
}

func TestBruToJSON_Defaults(t *testing.T) {
	input := `meta {
  name: Create user
}

post {
  url: /users
}
`

	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	// Check defaults
	if meta, ok := result["meta"].(*Meta); ok {
		if meta.Seq != "1" {
			t.Errorf("Expected default seq '1', got '%s'", meta.Seq)
		}
		if meta.Type != "http" {
			t.Errorf("Expected default type 'http', got '%s'", meta.Type)
		}
	} else {
		t.Error("Meta not found")
	}
}

func TestBruToJSON_BodyDefault(t *testing.T) {
	input := `meta {
  name: Create user
}

post {
  url: /users
}

body {
  {
    name: John
    age: 30
  }
}
`

	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	// Check that body default sets http.body to 'json'
	if http, ok := result["http"].(*HTTPRequest); ok {
		if http.Body != "json" {
			t.Errorf("Expected http.body 'json', got '%s'", http.Body)
		}
	} else {
		t.Error("HTTP not found")
	}

	// Check that body content is parsed
	if body, ok := result["body"].(*Body); ok {
		if body.JSON == "" {
			t.Error("Body JSON content is empty")
		}
	} else {
		t.Error("Body not found")
	}
}

func TestBruToJSON_Assertions(t *testing.T) {
	input := `assert {
  $res.status: 200
  ~$res.body.message: success
}
`

	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if assertions, ok := result["assertions"].([]KeyValuePair); ok {
		if len(assertions) != 2 {
			t.Errorf("Expected 2 assertions, got %d", len(assertions))
		}

		// Check first assertion (enabled)
		foundStatus := false
		for _, a := range assertions {
			if a.Name == "$res.status" {
				foundStatus = true
				if a.Value != "200" {
					t.Errorf("Expected value '200', got '%s'", a.Value)
				}
				if !a.Enabled {
					t.Error("Expected assertion to be enabled")
				}
			}
		}
		if !foundStatus {
			t.Error("$res.status assertion not found")
		}

		// Check second assertion (disabled)
		foundMessage := false
		for _, a := range assertions {
			if a.Name == "$res.body.message" {
				foundMessage = true
				if a.Value != "success" {
					t.Errorf("Expected value 'success', got '%s'", a.Value)
				}
				if a.Enabled {
					t.Error("Expected assertion to be disabled")
				}
			}
		}
		if !foundMessage {
			t.Error("$res.body.message assertion not found")
		}
	} else {
		t.Error("Assertions not found or wrong type")
	}
}

func TestBruToJSON_EmptyHeaders(t *testing.T) {
	input := `headers {
}`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if headers, ok := result["headers"].([]KeyValuePair); ok {
		if len(headers) != 0 {
			t.Errorf("Expected 0 headers, got %d", len(headers))
		}
	} else {
		t.Error("Headers not found")
	}
}

func TestBruToJSON_DisabledHeaders(t *testing.T) {
	input := `headers {
  ~content-type: application/json
}`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if headers, ok := result["headers"].([]KeyValuePair); ok {
		if len(headers) != 1 {
			t.Errorf("Expected 1 header, got %d", len(headers))
		}
		if headers[0].Name != "content-type" {
			t.Errorf("Expected name 'content-type', got '%s'", headers[0].Name)
		}
		if headers[0].Enabled {
			t.Error("Expected header to be disabled")
		}
	} else {
		t.Error("Headers not found")
	}
}

func TestBruToJSON_ListInMeta(t *testing.T) {
	input := `meta {
  name: API Test
  tags: [
    api
    integration
    v1
  ]
}`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if meta, ok := result["meta"].(*Meta); ok {
		if len(meta.Tags) != 3 {
			t.Errorf("Expected 3 tags, got %d", len(meta.Tags))
		}
		expectedTags := []string{"api", "integration", "v1"}
		for i, tag := range expectedTags {
			if meta.Tags[i] != tag {
				t.Errorf("Expected tag '%s' at index %d, got '%s'", tag, i, meta.Tags[i])
			}
		}
	} else {
		t.Error("Meta not found")
	}
}

func TestBruToJSON_MultilineValue(t *testing.T) {
	input := `get {
  url: '''
    https://httpbin.io/anything?foo=hello
    world
'''
}`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if http, ok := result["http"].(*HTTPRequest); ok {
		expectedURL := "https://httpbin.io/anything?foo=hello\nworld"
		if http.URL != expectedURL {
			t.Errorf("Expected URL '%s', got '%s'", expectedURL, http.URL)
		}
	} else {
		t.Error("HTTP not found")
	}
}

func TestBruToJSON_BodyWS(t *testing.T) {
	input := `body:ws {
    type: json
    name: message 1
    content: '''
      {"foo":"bar"}
    ''' 
}

settings {
      timeout: 30
}
`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if body, ok := result["body"].(*Body); ok {
		if body.Mode != "ws" {
			t.Errorf("Expected mode 'ws', got '%s'", body.Mode)
		}
		if len(body.WS) != 1 {
			t.Errorf("Expected 1 WS message, got %d", len(body.WS))
		}
		if body.WS[0].Name != "message 1" {
			t.Errorf("Expected name 'message 1', got '%s'", body.WS[0].Name)
		}
		if body.WS[0].Type != "json" {
			t.Errorf("Expected type 'json', got '%s'", body.WS[0].Type)
		}
		if body.WS[0].Content != `{"foo":"bar"}` {
			t.Errorf("Expected content '{\"foo\":\"bar\"}', got '%s'", body.WS[0].Content)
		}
	} else {
		t.Error("Body not found")
	}
}

func TestBruToJSON_BodyGRPC(t *testing.T) {
	input := `body:grpc {
    name: message 1
    content: '''
      {"foo":"bar"}
    ''' 
}
`
	result, err := BruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if body, ok := result["body"].(*Body); ok {
		if body.Mode != "grpc" {
			t.Errorf("Expected mode 'grpc', got '%s'", body.Mode)
		}
		if len(body.GRPC) != 1 {
			t.Errorf("Expected 1 GRPC message, got %d", len(body.GRPC))
		}
		if body.GRPC[0].Name != "message 1" {
			t.Errorf("Expected name 'message 1', got '%s'", body.GRPC[0].Name)
		}
		if body.GRPC[0].Content != `{"foo":"bar"}` {
			t.Errorf("Expected content '{\"foo\":\"bar\"}', got '%s'", body.GRPC[0].Content)
		}
	} else {
		t.Error("Body not found")
	}
}

func TestBruToJSON_OAuth2AdditionalParams(t *testing.T) {
	input := `meta {
  name: OAuth2 Test
}

get {
  url: https://api.example.com/test
}

auth:oauth2 {
  grant_type: authorization_code
  callback_url: http://localhost/callback
  authorization_url: https://auth.example.com/authorize
  access_token_url: https://auth.example.com/token
  client_id: my-client
  client_secret: my-secret
}

auth:oauth2:additional_params:auth_req:headers {
  X-Custom-Header: custom-value
  ~X-Disabled-Header: disabled-value
}

auth:oauth2:additional_params:access_token_req:queryparams {
  extra_param: param-value
}`
	doc, err := BruToJSONDoc(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if len(doc.OAuth2AdditionalParamsAuthReqHeaders) != 2 {
		t.Errorf("Expected 2 auth req headers, got %d", len(doc.OAuth2AdditionalParamsAuthReqHeaders))
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqQueryParams) != 1 {
		t.Errorf("Expected 1 access token req queryparams, got %d", len(doc.OAuth2AdditionalParamsAccessTokenReqQueryParams))
	}
}

func TestBruToJSON_SettingsInherit(t *testing.T) {
	input := `meta {
  name: Settings Test
}

get {
  url: https://api.example.com/test
}

settings {
  encodeUrl: true
  timeout: inherit
  followRedirects: true
}`
	doc, err := BruToJSONDoc(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if doc.Settings == nil {
		t.Fatal("Settings not found")
	}
	if doc.Settings.Timeout != "inherit" {
		t.Errorf("Expected timeout 'inherit', got '%v'", doc.Settings.Timeout)
	}
	if doc.Settings.EncodeUrl != true {
		t.Error("Expected encodeUrl true")
	}
}

func TestCollectionBruToJSON(t *testing.T) {
	input := `meta {
  name: My Collection
}

auth {
  mode: bearer
}

headers {
  Content-Type: application/json
  ~X-Disabled: disabled
}

auth:basic {
  username: john
  password: secret
}

vars:pre-request {
  baseUrl: https://api.example.com
  @localVar: local-value
}

script:pre-request {
  console.log('hello');
}`
	result, err := CollectionBruToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse collection: %v", err)
	}

	if result.Meta == nil || result.Meta.Name != "My Collection" {
		t.Error("Meta name not parsed correctly")
	}
	if result.Meta.Type != "collection" {
		t.Errorf("Expected type 'collection', got '%s'", result.Meta.Type)
	}
	if result.Auth == nil || result.Auth.Mode != "bearer" {
		t.Error("Auth mode not parsed correctly")
	}
	if len(result.Headers) != 2 {
		t.Errorf("Expected 2 headers, got %d", len(result.Headers))
	}
	if result.Auth.Basic == nil || result.Auth.Basic.Username != "john" {
		t.Error("Basic auth not parsed correctly")
	}
	if result.Vars == nil || len(result.Vars.Req) != 2 {
		t.Errorf("Expected 2 pre-request vars, got %d", len(result.Vars.Req))
	}
}

func TestEnvToJSON(t *testing.T) {
	input := `vars {
  API_KEY: my-api-key
  BASE_URL: https://api.example.com
  ~DISABLED_VAR: disabled-value
}

vars:secret [
  SECRET_TOKEN
  ~DISABLED_SECRET
]`
	result, err := EnvToJSON(input)
	if err != nil {
		t.Fatalf("Failed to parse env: %v", err)
	}

	if len(result.Variables) != 5 {
		t.Errorf("Expected 5 variables, got %d", len(result.Variables))
	}

	// Check regular vars
	var apiKey, secretToken *EnvVariable
	for i := range result.Variables {
		if result.Variables[i].Name == "API_KEY" {
			apiKey = &result.Variables[i]
		}
		if result.Variables[i].Name == "SECRET_TOKEN" {
			secretToken = &result.Variables[i]
		}
	}

	if apiKey == nil || apiKey.Value != "my-api-key" || apiKey.Secret {
		t.Error("API_KEY not parsed correctly")
	}
	if secretToken == nil || !secretToken.Secret {
		t.Error("SECRET_TOKEN not parsed correctly")
	}
}

func TestDotenvToJSON(t *testing.T) {
	input := `# This is a comment
API_KEY=my-api-key
BASE_URL="https://api.example.com"
SINGLE_QUOTED='single quoted value'
ESCAPED="has\nnewline"`

	result := DotenvToJSON(input)

	if result["API_KEY"] != "my-api-key" {
		t.Errorf("API_KEY: expected 'my-api-key', got '%s'", result["API_KEY"])
	}
	if result["BASE_URL"] != "https://api.example.com" {
		t.Errorf("BASE_URL: expected 'https://api.example.com', got '%s'", result["BASE_URL"])
	}
	if result["SINGLE_QUOTED"] != "single quoted value" {
		t.Errorf("SINGLE_QUOTED: expected 'single quoted value', got '%s'", result["SINGLE_QUOTED"])
	}
	if result["ESCAPED"] != "has\nnewline" {
		t.Errorf("ESCAPED: expected 'has\\nnewline', got '%s'", result["ESCAPED"])
	}
}

func TestJsonToBru_Basic(t *testing.T) {
	doc := &BruDocument{
		Meta: &Meta{
			Name: "Test Request",
			Type: "http",
			Seq:  "1",
		},
		HTTP: &HTTPRequest{
			Method: "get",
			URL:    "https://api.example.com/test",
		},
		Headers: []KeyValuePair{
			{Name: "Content-Type", Value: "application/json", Enabled: true},
			{Name: "X-Disabled", Value: "disabled", Enabled: false},
		},
	}

	output := JsonToBru(doc)

	if !strings.Contains(output, "meta {") {
		t.Error("Missing meta block")
	}
	if !strings.Contains(output, "name: Test Request") {
		t.Error("Missing name in meta")
	}
	if !strings.Contains(output, "get {") {
		t.Error("Missing get block")
	}
	if !strings.Contains(output, "url: https://api.example.com/test") {
		t.Error("Missing URL")
	}
	if !strings.Contains(output, "headers {") {
		t.Error("Missing headers block")
	}
	if !strings.Contains(output, "Content-Type: application/json") {
		t.Error("Missing Content-Type header")
	}
	if !strings.Contains(output, "~X-Disabled: disabled") {
		t.Error("Missing disabled header with ~ prefix")
	}
}

func TestJsonToBru_WithSettings(t *testing.T) {
	followRedirects := true
	maxRedirects := 5
	doc := &BruDocument{
		Meta: &Meta{Name: "Settings Test"},
		HTTP: &HTTPRequest{Method: "get", URL: "https://api.example.com/test"},
		Settings: &Settings{
			EncodeUrl:       true,
			Timeout:         "inherit",
			FollowRedirects: &followRedirects,
			MaxRedirects:    &maxRedirects,
		},
	}

	output := JsonToBru(doc)

	if !strings.Contains(output, "settings {") {
		t.Error("Missing settings block")
	}
	if !strings.Contains(output, "timeout: inherit") {
		t.Error("Missing inherit timeout")
	}
	if !strings.Contains(output, "encodeUrl: true") {
		t.Error("Missing encodeUrl")
	}
}
