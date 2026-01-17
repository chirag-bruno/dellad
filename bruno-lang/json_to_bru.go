package bruno

import (
	"fmt"
	"strconv"
	"strings"
)

// JsonToBru converts a BruDocument back to .bru format
func JsonToBru(doc *BruDocument) string {
	var sb strings.Builder
	
	// Meta block
	if doc.Meta != nil {
		sb.WriteString("meta {\n")
		if doc.Meta.Name != "" {
			sb.WriteString("  name: " + doc.Meta.Name + "\n")
		}
		if doc.Meta.Type != "" {
			sb.WriteString("  type: " + doc.Meta.Type + "\n")
		}
		if doc.Meta.Seq != "" {
			sb.WriteString("  seq: " + doc.Meta.Seq + "\n")
		}
		if len(doc.Meta.Tags) > 0 {
			sb.WriteString("  tags: [\n")
			for _, tag := range doc.Meta.Tags {
				sb.WriteString("    " + tag + "\n")
			}
			sb.WriteString("  ]\n")
		}
		sb.WriteString("}\n\n")
	}
	
	// HTTP block
	if doc.HTTP != nil {
		writeHTTPBlock(&sb, doc.HTTP)
	}
	
	// GRPC block
	if doc.GRPC != nil {
		writeGRPCBlock(&sb, doc.GRPC)
	}
	
	// WS block
	if doc.WS != nil {
		writeWSBlock(&sb, doc.WS)
	}
	
	// Params
	if len(doc.Params) > 0 {
		writeParamsBlocks(&sb, doc.Params)
	}
	
	// Headers
	if len(doc.Headers) > 0 {
		sb.WriteString("headers {\n")
		writeKVPairs(&sb, doc.Headers)
		sb.WriteString("}\n\n")
	}
	
	// Metadata
	if len(doc.Metadata) > 0 {
		sb.WriteString("metadata {\n")
		writeKVPairs(&sb, doc.Metadata)
		sb.WriteString("}\n\n")
	}
	
	// Auth blocks
	if doc.Auth != nil {
		writeAllAuthBlocks(&sb, doc.Auth)
	}
	
	// Body blocks
	if doc.Body != nil {
		writeBodyBlocks(&sb, doc.Body)
	}
	
	// Vars
	if doc.Vars != nil {
		writeVarsBlocks(&sb, doc.Vars)
	}
	
	// Assertions
	if len(doc.Assertions) > 0 {
		sb.WriteString("assert {\n")
		writeAssertions(&sb, doc.Assertions)
		sb.WriteString("}\n\n")
	}
	
	// Script
	if doc.Script != nil {
		writeScriptBlocks(&sb, doc.Script)
	}
	
	// Tests
	if doc.Tests != "" {
		sb.WriteString("tests {\n")
		sb.WriteString(indentText(doc.Tests, 2))
		sb.WriteString("\n}\n\n")
	}
	
	// Settings
	if doc.Settings != nil {
		writeSettingsBlock(&sb, doc.Settings)
	}
	
	// Docs
	if doc.Docs != "" {
		sb.WriteString("docs {\n")
		sb.WriteString(indentText(doc.Docs, 2))
		sb.WriteString("\n}\n\n")
	}
	
	// Examples
	if len(doc.Examples) > 0 {
		writeExamples(&sb, doc.Examples)
	}
	
	// OAuth2 additional params
	writeOAuth2AdditionalParams(&sb, doc)
	
	result := sb.String()
	return strings.TrimRight(result, "\n")
}

func writeHTTPBlock(sb *strings.Builder, http *HTTPRequest) {
	standardMethods := map[string]bool{
		"get": true, "post": true, "put": true, "patch": true,
		"delete": true, "head": true, "options": true, "trace": true, "connect": true,
	}
	
	method := strings.ToLower(http.Method)
	
	if standardMethods[method] {
		sb.WriteString(method + " {\n")
	} else {
		sb.WriteString("http {\n")
		sb.WriteString("  method: " + http.Method + "\n")
	}
	
	if http.URL != "" {
		sb.WriteString("  url: " + http.URL + "\n")
	}
	if http.Body != "" {
		sb.WriteString("  body: " + http.Body + "\n")
	}
	if http.Auth != "" {
		sb.WriteString("  auth: " + http.Auth + "\n")
	}
	sb.WriteString("}\n\n")
}

func writeGRPCBlock(sb *strings.Builder, grpc *GRPCRequest) {
	sb.WriteString("grpc {\n")
	if grpc.URL != "" {
		sb.WriteString("  url: " + grpc.URL + "\n")
	}
	if grpc.Method != "" {
		sb.WriteString("  method: " + grpc.Method + "\n")
	}
	if grpc.Body != "" {
		sb.WriteString("  body: " + grpc.Body + "\n")
	}
	if grpc.ProtoPath != "" {
		sb.WriteString("  protoPath: " + grpc.ProtoPath + "\n")
	}
	if grpc.Auth != "" {
		sb.WriteString("  auth: " + grpc.Auth + "\n")
	}
	if grpc.MethodType != "" {
		sb.WriteString("  methodType: " + grpc.MethodType + "\n")
	}
	sb.WriteString("}\n\n")
}

func writeWSBlock(sb *strings.Builder, ws *WSRequest) {
	sb.WriteString("ws {\n")
	if ws.URL != "" {
		sb.WriteString("  url: " + ws.URL + "\n")
	}
	if ws.Body != "" {
		sb.WriteString("  body: " + ws.Body + "\n")
	}
	if ws.Auth != "" {
		sb.WriteString("  auth: " + ws.Auth + "\n")
	}
	if ws.MethodType != "" {
		sb.WriteString("  methodType: " + ws.MethodType + "\n")
	}
	sb.WriteString("}\n\n")
}

func writeParamsBlocks(sb *strings.Builder, params []KeyValuePair) {
	var queryParams, pathParams []KeyValuePair
	
	for _, p := range params {
		if p.Type == "path" {
			pathParams = append(pathParams, p)
		} else {
			queryParams = append(queryParams, p)
		}
	}
	
	if len(queryParams) > 0 {
		sb.WriteString("params:query {\n")
		writeKVPairs(sb, queryParams)
		sb.WriteString("}\n\n")
	}
	
	if len(pathParams) > 0 {
		sb.WriteString("params:path {\n")
		writeKVPairs(sb, pathParams)
		sb.WriteString("}\n\n")
	}
}

func writeKVPairs(sb *strings.Builder, pairs []KeyValuePair) {
	for _, p := range pairs {
		prefix := ""
		if !p.Enabled {
			prefix = "~"
		}
		
		key := getKeyString(p.Name)
		sb.WriteString("  " + prefix + key + ": " + getValueString(p.Value) + "\n")
	}
}

func writeAllAuthBlocks(sb *strings.Builder, auth *Auth) {
	if auth.AWSV4 != nil {
		sb.WriteString("auth:awsv4 {\n")
		sb.WriteString("  accessKeyId: " + auth.AWSV4.AccessKeyId + "\n")
		sb.WriteString("  secretAccessKey: " + auth.AWSV4.SecretAccessKey + "\n")
		sb.WriteString("  sessionToken: " + auth.AWSV4.SessionToken + "\n")
		sb.WriteString("  service: " + auth.AWSV4.Service + "\n")
		sb.WriteString("  region: " + auth.AWSV4.Region + "\n")
		sb.WriteString("  profileName: " + auth.AWSV4.ProfileName + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.Basic != nil {
		sb.WriteString("auth:basic {\n")
		sb.WriteString("  username: " + auth.Basic.Username + "\n")
		sb.WriteString("  password: " + auth.Basic.Password + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.Bearer != nil {
		sb.WriteString("auth:bearer {\n")
		sb.WriteString("  token: " + auth.Bearer.Token + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.Digest != nil {
		sb.WriteString("auth:digest {\n")
		sb.WriteString("  username: " + auth.Digest.Username + "\n")
		sb.WriteString("  password: " + auth.Digest.Password + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.NTLM != nil {
		sb.WriteString("auth:ntlm {\n")
		sb.WriteString("  username: " + auth.NTLM.Username + "\n")
		sb.WriteString("  password: " + auth.NTLM.Password + "\n")
		sb.WriteString("  domain: " + auth.NTLM.Domain + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.WSSE != nil {
		sb.WriteString("auth:wsse {\n")
		sb.WriteString("  username: " + auth.WSSE.Username + "\n")
		sb.WriteString("  password: " + auth.WSSE.Password + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.APIKey != nil {
		sb.WriteString("auth:apikey {\n")
		sb.WriteString("  key: " + auth.APIKey.Key + "\n")
		sb.WriteString("  value: " + auth.APIKey.Value + "\n")
		sb.WriteString("  placement: " + auth.APIKey.Placement + "\n")
		sb.WriteString("}\n\n")
	}
	
	if auth.OAuth2 != nil {
		writeOAuth2Block(sb, auth.OAuth2)
	}
}

func writeOAuth2Block(sb *strings.Builder, oauth2 *OAuth2Config) {
	sb.WriteString("auth:oauth2 {\n")
	sb.WriteString("  grant_type: " + oauth2.GrantType + "\n")
	
	switch oauth2.GrantType {
	case "password":
		sb.WriteString("  access_token_url: " + oauth2.AccessTokenUrl + "\n")
		sb.WriteString("  refresh_token_url: " + oauth2.RefreshTokenUrl + "\n")
		sb.WriteString("  username: " + oauth2.Username + "\n")
		sb.WriteString("  password: " + oauth2.Password + "\n")
		sb.WriteString("  client_id: " + oauth2.ClientId + "\n")
		sb.WriteString("  client_secret: " + oauth2.ClientSecret + "\n")
		sb.WriteString("  scope: " + oauth2.Scope + "\n")
		
	case "authorization_code":
		sb.WriteString("  callback_url: " + oauth2.CallbackUrl + "\n")
		sb.WriteString("  authorization_url: " + oauth2.AuthorizationUrl + "\n")
		sb.WriteString("  access_token_url: " + oauth2.AccessTokenUrl + "\n")
		sb.WriteString("  refresh_token_url: " + oauth2.RefreshTokenUrl + "\n")
		sb.WriteString("  client_id: " + oauth2.ClientId + "\n")
		sb.WriteString("  client_secret: " + oauth2.ClientSecret + "\n")
		sb.WriteString("  scope: " + oauth2.Scope + "\n")
		sb.WriteString("  state: " + oauth2.State + "\n")
		sb.WriteString("  pkce: " + strconv.FormatBool(oauth2.Pkce) + "\n")
		
	case "client_credentials":
		sb.WriteString("  access_token_url: " + oauth2.AccessTokenUrl + "\n")
		sb.WriteString("  refresh_token_url: " + oauth2.RefreshTokenUrl + "\n")
		sb.WriteString("  client_id: " + oauth2.ClientId + "\n")
		sb.WriteString("  client_secret: " + oauth2.ClientSecret + "\n")
		sb.WriteString("  scope: " + oauth2.Scope + "\n")
		
	case "implicit":
		sb.WriteString("  callback_url: " + oauth2.CallbackUrl + "\n")
		sb.WriteString("  authorization_url: " + oauth2.AuthorizationUrl + "\n")
		sb.WriteString("  client_id: " + oauth2.ClientId + "\n")
		sb.WriteString("  scope: " + oauth2.Scope + "\n")
		sb.WriteString("  state: " + oauth2.State + "\n")
	}
	
	// Common fields
	sb.WriteString("  credentials_placement: " + oauth2.CredentialsPlacement + "\n")
	sb.WriteString("  credentials_id: " + oauth2.CredentialsId + "\n")
	sb.WriteString("  token_placement: " + oauth2.TokenPlacement + "\n")
	
	if oauth2.TokenPlacement == "header" {
		sb.WriteString("  token_header_prefix: " + oauth2.TokenHeaderPrefix + "\n")
	} else {
		sb.WriteString("  token_query_key: " + oauth2.TokenQueryKey + "\n")
	}
	
	sb.WriteString("  auto_fetch_token: " + strconv.FormatBool(oauth2.AutoFetchToken) + "\n")
	if oauth2.GrantType != "implicit" {
		sb.WriteString("  auto_refresh_token: " + strconv.FormatBool(oauth2.AutoRefreshToken) + "\n")
	}
	
	sb.WriteString("}\n\n")
}

func writeBodyBlocks(sb *strings.Builder, body *Body) {
	if body.JSON != "" {
		sb.WriteString("body:json {\n")
		sb.WriteString(indentText(body.JSON, 2))
		sb.WriteString("\n}\n\n")
	}
	
	if body.Text != "" {
		sb.WriteString("body:text {\n")
		sb.WriteString(indentText(body.Text, 2))
		sb.WriteString("\n}\n\n")
	}
	
	if body.XML != "" {
		sb.WriteString("body:xml {\n")
		sb.WriteString(indentText(body.XML, 2))
		sb.WriteString("\n}\n\n")
	}
	
	if body.Sparql != "" {
		sb.WriteString("body:sparql {\n")
		sb.WriteString(indentText(body.Sparql, 2))
		sb.WriteString("\n}\n\n")
	}
	
	if body.GraphQL != nil {
		if body.GraphQL.Query != "" {
			sb.WriteString("body:graphql {\n")
			sb.WriteString(indentText(body.GraphQL.Query, 2))
			sb.WriteString("\n}\n\n")
		}
		if body.GraphQL.Variables != "" {
			sb.WriteString("body:graphql:vars {\n")
			sb.WriteString(indentText(body.GraphQL.Variables, 2))
			sb.WriteString("\n}\n\n")
		}
	}
	
	if len(body.FormUrlEncoded) > 0 {
		sb.WriteString("body:form-urlencoded {\n")
		writeKVPairs(sb, body.FormUrlEncoded)
		sb.WriteString("}\n\n")
	}
	
	if len(body.MultipartForm) > 0 {
		sb.WriteString("body:multipart-form {\n")
		writeMultipartForm(sb, body.MultipartForm)
		sb.WriteString("}\n\n")
	}
	
	if len(body.File) > 0 {
		sb.WriteString("body:file {\n")
		writeFileItems(sb, body.File)
		sb.WriteString("}\n\n")
	}
	
	if len(body.GRPC) > 0 {
		for _, msg := range body.GRPC {
			sb.WriteString("body:grpc {\n")
			sb.WriteString("  name: " + getValueString(msg.Name) + "\n")
			sb.WriteString("  content: '''\n")
			sb.WriteString(indentText(msg.Content, 4))
			sb.WriteString("\n  '''\n")
			sb.WriteString("}\n\n")
		}
	}
	
	if len(body.WS) > 0 {
		for _, msg := range body.WS {
			sb.WriteString("body:ws {\n")
			sb.WriteString("  name: " + getValueString(msg.Name) + "\n")
			if msg.Type != "" {
				sb.WriteString("  type: " + getValueString(msg.Type) + "\n")
			}
			sb.WriteString("  content: '''\n")
			sb.WriteString(indentText(msg.Content, 4))
			sb.WriteString("\n  '''\n")
			sb.WriteString("}\n\n")
		}
	}
}

func writeMultipartForm(sb *strings.Builder, items []MultipartFormItem) {
	for _, item := range items {
		prefix := ""
		if !item.Enabled {
			prefix = "~"
		}
		
		key := getKeyString(item.Name)
		var value string
		
		if item.Type == "file" {
			fileStr := strings.Join(item.ValueArray, "|")
			if fileStr == "" && item.Value != "" {
				fileStr = item.Value
			}
			value = "@file(" + fileStr + ")"
		} else {
			value = getValueString(item.Value)
		}
		
		if item.ContentType != "" {
			value += " @contentType(" + item.ContentType + ")"
		}
		
		sb.WriteString("  " + prefix + key + ": " + value + "\n")
	}
}

func writeFileItems(sb *strings.Builder, items []FileItem) {
	for _, item := range items {
		prefix := ""
		if !item.Selected {
			prefix = "~"
		}
		
		value := "@file(" + item.FilePath + ")"
		if item.ContentType != "" {
			value += " @contentType(" + item.ContentType + ")"
		}
		
		sb.WriteString("  " + prefix + "file: " + value + "\n")
	}
}

func writeVarsBlocks(sb *strings.Builder, vars *Vars) {
	if len(vars.Req) > 0 {
		sb.WriteString("vars:pre-request {\n")
		writeVarsPairs(sb, vars.Req)
		sb.WriteString("}\n\n")
	}
	
	if len(vars.Res) > 0 {
		sb.WriteString("vars:post-response {\n")
		writeVarsPairs(sb, vars.Res)
		sb.WriteString("}\n\n")
	}
}

func writeVarsPairs(sb *strings.Builder, pairs []KeyValuePair) {
	for _, p := range pairs {
		prefix := ""
		if !p.Enabled {
			prefix = "~"
		}
		if p.Local {
			prefix += "@"
		}
		sb.WriteString("  " + prefix + p.Name + ": " + getValueString(p.Value) + "\n")
	}
}

func writeAssertions(sb *strings.Builder, assertions []KeyValuePair) {
	for _, a := range assertions {
		prefix := ""
		if !a.Enabled {
			prefix = "~"
		}
		// Assertions don't quote keys
		sb.WriteString("  " + prefix + a.Name + ": " + getValueString(a.Value) + "\n")
	}
}

func writeScriptBlocks(sb *strings.Builder, script *Script) {
	if script.Req != "" {
		sb.WriteString("script:pre-request {\n")
		sb.WriteString(indentText(script.Req, 2))
		sb.WriteString("\n}\n\n")
	}
	
	if script.Res != "" {
		sb.WriteString("script:post-response {\n")
		sb.WriteString(indentText(script.Res, 2))
		sb.WriteString("\n}\n\n")
	}
}

func writeSettingsBlock(sb *strings.Builder, settings *Settings) {
	sb.WriteString("settings {\n")
	sb.WriteString("  encodeUrl: " + strconv.FormatBool(settings.EncodeUrl) + "\n")
	
	switch v := settings.Timeout.(type) {
	case string:
		sb.WriteString("  timeout: " + v + "\n")
	case int:
		sb.WriteString("  timeout: " + strconv.Itoa(v) + "\n")
	}
	
	if settings.FollowRedirects != nil {
		sb.WriteString("  followRedirects: " + strconv.FormatBool(*settings.FollowRedirects) + "\n")
	}
	if settings.MaxRedirects != nil {
		sb.WriteString("  maxRedirects: " + strconv.Itoa(*settings.MaxRedirects) + "\n")
	}
	if settings.KeepAliveInterval > 0 {
		sb.WriteString("  keepAliveInterval: " + strconv.Itoa(settings.KeepAliveInterval) + "\n")
	}
	sb.WriteString("}\n\n")
}

func writeExamples(sb *strings.Builder, examples []*Example) {
	for _, ex := range examples {
		sb.WriteString("example {\n")
		
		if ex.Name != "" {
			sb.WriteString("  name: " + ex.Name + "\n")
		}
		if ex.Description != "" {
			sb.WriteString("  description: " + ex.Description + "\n")
		}
		
		if ex.Request != nil {
			sb.WriteString("\n  request: {\n")
			if ex.Request.URL != "" {
				sb.WriteString("    url: " + ex.Request.URL + "\n")
			}
			if ex.Request.Method != "" {
				sb.WriteString("    method: " + ex.Request.Method + "\n")
			}
			if ex.Request.Mode != "" {
				sb.WriteString("    mode: " + ex.Request.Mode + "\n")
			}
			// Write body if present
			if ex.Request.Body != nil {
				writeExampleRequestBody(sb, ex.Request.Body)
			}
			sb.WriteString("  }\n")
		}
		
		if ex.Response != nil {
			sb.WriteString("\n  response: {\n")
			if ex.Response.Status != nil && ex.Response.Status.Code > 0 {
				sb.WriteString("    status: {\n")
				sb.WriteString("      code: " + strconv.Itoa(ex.Response.Status.Code) + "\n")
				sb.WriteString("    }\n")
			}
			if ex.Response.Body != nil {
				sb.WriteString("\n    body: {\n")
				if ex.Response.Body.Type != "" {
					sb.WriteString("      type: " + ex.Response.Body.Type + "\n")
				}
				if ex.Response.Body.Content != "" {
					sb.WriteString("      content: '''\n")
					sb.WriteString(indentText(ex.Response.Body.Content, 8))
					sb.WriteString("\n      '''\n")
				}
				sb.WriteString("    }\n")
			}
			sb.WriteString("  }\n")
		}
		
		sb.WriteString("}\n\n")
	}
}

func writeExampleRequestBody(sb *strings.Builder, body *Body) {
	if body.JSON != "" {
		sb.WriteString("    body:json: {\n")
		sb.WriteString(indentText(body.JSON, 6))
		sb.WriteString("\n    }\n")
	}
	if body.XML != "" {
		sb.WriteString("    body:xml: {\n")
		sb.WriteString(indentText(body.XML, 6))
		sb.WriteString("\n    }\n")
	}
	if body.Text != "" {
		sb.WriteString("    body:text: {\n")
		sb.WriteString(indentText(body.Text, 6))
		sb.WriteString("\n    }\n")
	}
}

func writeOAuth2AdditionalParams(sb *strings.Builder, doc *BruDocument) {
	if len(doc.OAuth2AdditionalParamsAuthReqHeaders) > 0 {
		sb.WriteString("auth:oauth2:additional_params:auth_req:headers {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsAuthReqHeaders)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsAuthReqQueryParams) > 0 {
		sb.WriteString("auth:oauth2:additional_params:auth_req:queryparams {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsAuthReqQueryParams)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqHeaders) > 0 {
		sb.WriteString("auth:oauth2:additional_params:access_token_req:headers {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsAccessTokenReqHeaders)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqQueryParams) > 0 {
		sb.WriteString("auth:oauth2:additional_params:access_token_req:queryparams {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsAccessTokenReqQueryParams)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsAccessTokenReqBody) > 0 {
		sb.WriteString("auth:oauth2:additional_params:access_token_req:body {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsAccessTokenReqBody)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqHeaders) > 0 {
		sb.WriteString("auth:oauth2:additional_params:refresh_token_req:headers {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsRefreshTokenReqHeaders)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams) > 0 {
		sb.WriteString("auth:oauth2:additional_params:refresh_token_req:queryparams {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams)
		sb.WriteString("}\n\n")
	}
	if len(doc.OAuth2AdditionalParamsRefreshTokenReqBody) > 0 {
		sb.WriteString("auth:oauth2:additional_params:refresh_token_req:body {\n")
		writeKVPairs(sb, doc.OAuth2AdditionalParamsRefreshTokenReqBody)
		sb.WriteString("}\n\n")
	}
}

// indentText is similar to indentString but takes raw spaces count
func indentText(text string, spaces int) string {
	prefix := strings.Repeat(" ", spaces)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

// GetValueUrl handles URL values (similar to reference implementation)
func GetValueUrl(url string) string {
	return url
}

// FormatBool returns "true" or "false"
func FormatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// FormatInt returns string representation of int
func FormatInt(i int) string {
	return fmt.Sprintf("%d", i)
}
