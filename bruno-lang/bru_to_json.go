package bruno

import (
	"encoding/json"
	"fmt"
)

// BruToJSON parses a .bru file and converts it to JSON
func BruToJSON(input string) (map[string]interface{}, error) {
	parsed, err := Parse("", []byte(input))
	if err != nil {
		return nil, fmt.Errorf("failed to parse bru file: %w", err)
	}

	doc, ok := parsed.(*BruDocument)
	if !ok {
		return nil, fmt.Errorf("unexpected parse result type: %T", parsed)
	}

	// Convert BruDocument to map[string]interface{} for JSON output
	result := make(map[string]interface{})

	if doc.Meta != nil {
		result["meta"] = doc.Meta
	}

	if doc.HTTP != nil {
		result["http"] = doc.HTTP
	}

	if doc.GRPC != nil {
		result["grpc"] = doc.GRPC
	}

	if doc.WS != nil {
		result["ws"] = doc.WS
	}

	if len(doc.Params) > 0 {
		result["params"] = doc.Params
	}

	if doc.Headers != nil {
		result["headers"] = doc.Headers
	}

	if doc.Metadata != nil {
		result["metadata"] = doc.Metadata
	}

	if doc.Auth != nil {
		result["auth"] = doc.Auth
	}

	if doc.Body != nil {
		result["body"] = doc.Body
	}

	if doc.Vars != nil {
		result["vars"] = doc.Vars
	}

	if len(doc.Assertions) > 0 {
		result["assertions"] = doc.Assertions
	}

	if doc.Script != nil {
		result["script"] = doc.Script
	}

	if doc.Tests != "" {
		result["tests"] = doc.Tests
	}

	if doc.Settings != nil {
		result["settings"] = doc.Settings
	}

	if doc.Docs != "" {
		result["docs"] = doc.Docs
	}

	if len(doc.Examples) > 0 {
		result["examples"] = doc.Examples
	}

	// OAuth2 additional params
	if len(doc.OAuth2AdditionalParamsAuthReqHeaders) > 0 {
		result["oauth2_additional_parameters_auth_req_headers"] = doc.OAuth2AdditionalParamsAuthReqHeaders
	}
	if len(doc.OAuth2AdditionalParamsAuthReqQueryParams) > 0 {
		result["oauth2_additional_parameters_auth_req_queryparams"] = doc.OAuth2AdditionalParamsAuthReqQueryParams
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqHeaders) > 0 {
		result["oauth2_additional_parameters_access_token_req_headers"] = doc.OAuth2AdditionalParamsAccessTokenReqHeaders
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqQueryParams) > 0 {
		result["oauth2_additional_parameters_access_token_req_queryparams"] = doc.OAuth2AdditionalParamsAccessTokenReqQueryParams
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqBody) > 0 {
		result["oauth2_additional_parameters_access_token_req_bodyvalues"] = doc.OAuth2AdditionalParamsAccessTokenReqBody
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqHeaders) > 0 {
		result["oauth2_additional_parameters_refresh_token_req_headers"] = doc.OAuth2AdditionalParamsRefreshTokenReqHeaders
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams) > 0 {
		result["oauth2_additional_parameters_refresh_token_req_queryparams"] = doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqBody) > 0 {
		result["oauth2_additional_parameters_refresh_token_req_bodyvalues"] = doc.OAuth2AdditionalParamsRefreshTokenReqBody
	}

	return result, nil
}

// BruToJSONDoc parses a .bru file and returns the BruDocument struct directly
func BruToJSONDoc(input string) (*BruDocument, error) {
	parsed, err := Parse("", []byte(input))
	if err != nil {
		return nil, fmt.Errorf("failed to parse bru file: %w", err)
	}

	doc, ok := parsed.(*BruDocument)
	if !ok {
		return nil, fmt.Errorf("unexpected parse result type: %T", parsed)
	}

	return doc, nil
}

// BruToJSONString parses a .bru file and returns JSON string
func BruToJSONString(input string) (string, error) {
	result, err := BruToJSON(input)
	if err != nil {
		return "", err
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(jsonBytes), nil
}
