package bruno

import (
	"regexp"
	"strings"
)

// CollectionBruToJSON parses a collection .bru file content and returns a CollectionDocument
func CollectionBruToJSON(input string) (*CollectionDocument, error) {
	doc := &CollectionDocument{}

	// Parse meta block
	if meta := parseCollectionMeta(input); meta != nil {
		doc.Meta = meta
	}

	// Parse auth block (simple mode only for collection)
	if auth := parseCollectionAuth(input); auth != nil {
		doc.Auth = auth
	}

	// Parse query block
	if query := parseCollectionQuery(input); query != nil {
		doc.Query = query
	}

	// Parse headers block
	if headers := parseCollectionHeaders(input); headers != nil {
		doc.Headers = headers
	}

	// Parse vars blocks
	if vars := parseCollectionVars(input); vars != nil {
		doc.Vars = vars
	}

	// Parse script blocks
	if script := parseCollectionScript(input); script != nil {
		doc.Script = script
	}

	// Parse tests block
	if tests := parseCollectionTests(input); tests != "" {
		doc.Tests = tests
	}

	// Parse docs block
	if docs := parseCollectionDocs(input); docs != "" {
		doc.Docs = docs
	}

	// Parse auth type blocks (awsv4, basic, bearer, etc.)
	parseCollectionAuthTypes(input, doc)

	// Parse OAuth2 additional params
	parseCollectionOAuth2AdditionalParams(input, doc)

	return doc, nil
}

func parseCollectionMeta(input string) *CollectionMeta {
	re := regexp.MustCompile(`(?s)meta\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return nil
	}

	meta := &CollectionMeta{Type: "collection"}
	pairs := parseDictContent(matches[1])
	for _, p := range pairs {
		if p.Key == "name" {
			meta.Name = p.Value
		}
	}

	return meta
}

func parseCollectionAuth(input string) *CollectionAuth {
	// Look for simple auth block (not auth:xxx)
	re := regexp.MustCompile(`(?s)(?:^|\n)auth\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return nil
	}

	auth := &CollectionAuth{Mode: "none"}
	pairs := parseDictContent(matches[1])
	for _, p := range pairs {
		if p.Key == "mode" {
			auth.Mode = p.Value
		}
	}

	return auth
}

func parseCollectionQuery(input string) []KeyValuePair {
	re := regexp.MustCompile(`(?s)query\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return nil
	}

	return parseKeyValuePairs(matches[1])
}

func parseCollectionHeaders(input string) []KeyValuePair {
	re := regexp.MustCompile(`(?s)headers\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return nil
	}

	return parseKeyValuePairs(matches[1])
}

func parseCollectionVars(input string) *Vars {
	vars := &Vars{}

	// Pre-request vars
	reReq := regexp.MustCompile(`(?s)vars:pre-request\s*\{([^}]*)\}`)
	if matches := reReq.FindStringSubmatch(input); len(matches) >= 2 {
		vars.Req = parseVarsContent(matches[1])
	}

	// Post-response vars
	reRes := regexp.MustCompile(`(?s)vars:post-response\s*\{([^}]*)\}`)
	if matches := reRes.FindStringSubmatch(input); len(matches) >= 2 {
		vars.Res = parseVarsContent(matches[1])
	}

	if len(vars.Req) == 0 && len(vars.Res) == 0 {
		return nil
	}

	return vars
}

func parseCollectionScript(input string) *Script {
	script := &Script{}

	// Pre-request script
	reReq := regexp.MustCompile(`(?s)script:pre-request\s*\{([^}]*)\}`)
	if matches := reReq.FindStringSubmatch(input); len(matches) >= 2 {
		script.Req = outdentString(matches[1], 2)
	}

	// Post-response script
	reRes := regexp.MustCompile(`(?s)script:post-response\s*\{([^}]*)\}`)
	if matches := reRes.FindStringSubmatch(input); len(matches) >= 2 {
		script.Res = outdentString(matches[1], 2)
	}

	if script.Req == "" && script.Res == "" {
		return nil
	}

	return script
}

func parseCollectionTests(input string) string {
	re := regexp.MustCompile(`(?s)tests\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return ""
	}
	return outdentString(matches[1], 2)
}

func parseCollectionDocs(input string) string {
	re := regexp.MustCompile(`(?s)docs\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return ""
	}
	return outdentString(matches[1], 2)
}

func parseCollectionAuthTypes(input string, doc *CollectionDocument) {
	if doc.Auth == nil {
		doc.Auth = &CollectionAuth{}
	}

	// AWS V4
	if re := regexp.MustCompile(`(?s)auth:awsv4\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &AWSV4Auth{}
			for _, p := range pairs {
				switch p.Key {
				case "accessKeyId":
					auth.AccessKeyId = p.Value
				case "secretAccessKey":
					auth.SecretAccessKey = p.Value
				case "sessionToken":
					auth.SessionToken = p.Value
				case "service":
					auth.Service = p.Value
				case "region":
					auth.Region = p.Value
				case "profileName":
					auth.ProfileName = p.Value
				}
			}
			doc.Auth.AWSV4 = auth
		}
	}

	// Basic
	if re := regexp.MustCompile(`(?s)auth:basic\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &BasicAuth{}
			for _, p := range pairs {
				switch p.Key {
				case "username":
					auth.Username = p.Value
				case "password":
					auth.Password = p.Value
				}
			}
			doc.Auth.Basic = auth
		}
	}

	// Bearer
	if re := regexp.MustCompile(`(?s)auth:bearer\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &BearerAuth{}
			for _, p := range pairs {
				if p.Key == "token" {
					auth.Token = p.Value
				}
			}
			doc.Auth.Bearer = auth
		}
	}

	// Digest
	if re := regexp.MustCompile(`(?s)auth:digest\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &DigestAuth{}
			for _, p := range pairs {
				switch p.Key {
				case "username":
					auth.Username = p.Value
				case "password":
					auth.Password = p.Value
				}
			}
			doc.Auth.Digest = auth
		}
	}

	// NTLM
	if re := regexp.MustCompile(`(?s)auth:ntlm\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &NTLMAuth{}
			for _, p := range pairs {
				switch p.Key {
				case "username":
					auth.Username = p.Value
				case "password":
					auth.Password = p.Value
				case "domain":
					auth.Domain = p.Value
				}
			}
			doc.Auth.NTLM = auth
		}
	}

	// WSSE
	if re := regexp.MustCompile(`(?s)auth:wsse\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &WSSEAuth{}
			for _, p := range pairs {
				switch p.Key {
				case "username":
					auth.Username = p.Value
				case "password":
					auth.Password = p.Value
				}
			}
			doc.Auth.WSSE = auth
		}
	}

	// API Key
	if re := regexp.MustCompile(`(?s)auth:apikey\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			auth := &APIKeyAuth{}
			for _, p := range pairs {
				switch p.Key {
				case "key":
					auth.Key = p.Value
				case "value":
					auth.Value = p.Value
				case "placement":
					auth.Placement = p.Value
				}
			}
			doc.Auth.APIKey = auth
		}
	}

	// OAuth2
	if re := regexp.MustCompile(`(?s)auth:oauth2\s*\{([^}]*)\}`); true {
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			pairs := parseDictContent(matches[1])
			oauth2 := &OAuth2Config{}
			for _, p := range pairs {
				switch p.Key {
				case "grant_type":
					oauth2.GrantType = p.Value
				case "access_token_url":
					oauth2.AccessTokenUrl = p.Value
				case "refresh_token_url":
					oauth2.RefreshTokenUrl = p.Value
				case "username":
					oauth2.Username = p.Value
				case "password":
					oauth2.Password = p.Value
				case "callback_url":
					oauth2.CallbackUrl = p.Value
				case "authorization_url":
					oauth2.AuthorizationUrl = p.Value
				case "client_id":
					oauth2.ClientId = p.Value
				case "client_secret":
					oauth2.ClientSecret = p.Value
				case "scope":
					oauth2.Scope = p.Value
				case "state":
					oauth2.State = p.Value
				case "pkce":
					oauth2.Pkce = p.Value == "true"
				case "credentials_placement":
					oauth2.CredentialsPlacement = p.Value
				case "credentials_id":
					oauth2.CredentialsId = p.Value
				case "token_placement":
					oauth2.TokenPlacement = p.Value
				case "token_header_prefix":
					oauth2.TokenHeaderPrefix = p.Value
				case "token_query_key":
					oauth2.TokenQueryKey = p.Value
				case "auto_fetch_token":
					oauth2.AutoFetchToken = p.Value != "false"
				case "auto_refresh_token":
					oauth2.AutoRefreshToken = p.Value == "true"
				}
			}
			// Set defaults
			if oauth2.CredentialsPlacement == "" {
				oauth2.CredentialsPlacement = "body"
			}
			if oauth2.CredentialsId == "" {
				oauth2.CredentialsId = "credentials"
			}
			if oauth2.TokenPlacement == "" {
				oauth2.TokenPlacement = "header"
			}
			if oauth2.TokenQueryKey == "" {
				oauth2.TokenQueryKey = "access_token"
			}
			doc.Auth.OAuth2 = oauth2
		}
	}
}

func parseCollectionOAuth2AdditionalParams(input string, doc *CollectionDocument) {
	patterns := map[string]*[]KeyValuePair{
		`auth:oauth2:additional_params:auth_req:headers`:              &doc.OAuth2AdditionalParamsAuthReqHeaders,
		`auth:oauth2:additional_params:auth_req:queryparams`:          &doc.OAuth2AdditionalParamsAuthReqQueryParams,
		`auth:oauth2:additional_params:access_token_req:headers`:      &doc.OAuth2AdditionalParamsAccessTokenReqHeaders,
		`auth:oauth2:additional_params:access_token_req:queryparams`:  &doc.OAuth2AdditionalParamsAccessTokenReqQueryParams,
		`auth:oauth2:additional_params:access_token_req:body`:         &doc.OAuth2AdditionalParamsAccessTokenReqBody,
		`auth:oauth2:additional_params:refresh_token_req:headers`:     &doc.OAuth2AdditionalParamsRefreshTokenReqHeaders,
		`auth:oauth2:additional_params:refresh_token_req:queryparams`: &doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams,
		`auth:oauth2:additional_params:refresh_token_req:body`:        &doc.OAuth2AdditionalParamsRefreshTokenReqBody,
	}

	for pattern, target := range patterns {
		re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(pattern) + `\s*\{([^}]*)\}`)
		if matches := re.FindStringSubmatch(input); len(matches) >= 2 {
			*target = parseKeyValuePairs(matches[1])
		}
	}
}

// Helper structs for parsing
type dictPair struct {
	Key   string
	Value string
}

func parseDictContent(content string) []dictPair {
	var pairs []dictPair
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Handle quoted keys
		if strings.HasPrefix(line, "\"") || strings.HasPrefix(line, "~\"") {
			// Parse quoted key
			disabled := strings.HasPrefix(line, "~")
			if disabled {
				line = line[1:]
			}

			// Find closing quote
			endQuote := strings.Index(line[1:], "\"")
			if endQuote == -1 {
				continue
			}

			key := line[1 : endQuote+1]
			rest := line[endQuote+2:]

			// Find colon
			colonIdx := strings.Index(rest, ":")
			if colonIdx == -1 {
				continue
			}

			value := strings.TrimSpace(rest[colonIdx+1:])
			if disabled {
				key = "~" + key
			}
			pairs = append(pairs, dictPair{Key: key, Value: value})
		} else {
			// Simple key: value
			colonIdx := strings.Index(line, ":")
			if colonIdx == -1 {
				continue
			}

			key := strings.TrimSpace(line[:colonIdx])
			value := strings.TrimSpace(line[colonIdx+1:])
			pairs = append(pairs, dictPair{Key: key, Value: value})
		}
	}

	return pairs
}

func parseKeyValuePairs(content string) []KeyValuePair {
	dictPairs := parseDictContent(content)
	var result []KeyValuePair

	for _, p := range dictPairs {
		enabled := true
		key := p.Key

		if strings.HasPrefix(key, "~") {
			key = key[1:]
			enabled = false
		}

		result = append(result, KeyValuePair{
			Name:    key,
			Value:   p.Value,
			Enabled: enabled,
		})
	}

	return result
}

func parseVarsContent(content string) []KeyValuePair {
	dictPairs := parseDictContent(content)
	var result []KeyValuePair

	for _, p := range dictPairs {
		enabled := true
		local := false
		key := p.Key

		if strings.HasPrefix(key, "~") {
			key = key[1:]
			enabled = false
		}
		if strings.HasPrefix(key, "@") {
			key = key[1:]
			local = true
		}

		result = append(result, KeyValuePair{
			Name:    key,
			Value:   p.Value,
			Enabled: enabled,
			Local:   local,
		})
	}

	return result
}

// JsonToCollectionBru converts a CollectionDocument back to .bru format
func JsonToCollectionBru(doc *CollectionDocument) string {
	var sb strings.Builder

	// Meta block
	if doc.Meta != nil {
		sb.WriteString("meta {\n")
		if doc.Meta.Name != "" {
			sb.WriteString("  name: " + doc.Meta.Name + "\n")
		}
		sb.WriteString("}\n\n")
	}

	// Auth mode block
	if doc.Auth != nil && doc.Auth.Mode != "" {
		sb.WriteString("auth {\n")
		sb.WriteString("  mode: " + doc.Auth.Mode + "\n")
		sb.WriteString("}\n\n")
	}

	// Headers
	if len(doc.Headers) > 0 {
		sb.WriteString("headers {\n")
		writeKeyValuePairs(&sb, doc.Headers)
		sb.WriteString("}\n\n")
	}

	// Query
	if len(doc.Query) > 0 {
		sb.WriteString("query {\n")
		writeKeyValuePairs(&sb, doc.Query)
		sb.WriteString("}\n\n")
	}

	// Auth type blocks
	writeAuthBlocks(&sb, doc.Auth)

	// Vars
	if doc.Vars != nil {
		if len(doc.Vars.Req) > 0 {
			sb.WriteString("vars:pre-request {\n")
			writeVarsKeyValuePairs(&sb, doc.Vars.Req)
			sb.WriteString("}\n\n")
		}
		if len(doc.Vars.Res) > 0 {
			sb.WriteString("vars:post-response {\n")
			writeVarsKeyValuePairs(&sb, doc.Vars.Res)
			sb.WriteString("}\n\n")
		}
	}

	// Script
	if doc.Script != nil {
		if doc.Script.Req != "" {
			sb.WriteString("script:pre-request {\n")
			sb.WriteString(indentString(doc.Script.Req, 2))
			sb.WriteString("\n}\n\n")
		}
		if doc.Script.Res != "" {
			sb.WriteString("script:post-response {\n")
			sb.WriteString(indentString(doc.Script.Res, 2))
			sb.WriteString("\n}\n\n")
		}
	}

	// Tests
	if doc.Tests != "" {
		sb.WriteString("tests {\n")
		sb.WriteString(indentString(doc.Tests, 2))
		sb.WriteString("\n}\n\n")
	}

	// Docs
	if doc.Docs != "" {
		sb.WriteString("docs {\n")
		sb.WriteString(indentString(doc.Docs, 2))
		sb.WriteString("\n}\n\n")
	}

	result := sb.String()
	// Remove trailing newlines except for one
	result = strings.TrimRight(result, "\n")
	return result
}

func writeKeyValuePairs(sb *strings.Builder, pairs []KeyValuePair) {
	for _, p := range pairs {
		prefix := ""
		if !p.Enabled {
			prefix = "~"
		}

		key := p.Name
		if needsQuoting(key) {
			key = "\"" + escapeQuotes(key) + "\""
		}

		sb.WriteString("  " + prefix + key + ": " + p.Value + "\n")
	}
}

func writeVarsKeyValuePairs(sb *strings.Builder, pairs []KeyValuePair) {
	for _, p := range pairs {
		prefix := ""
		if !p.Enabled {
			prefix = "~"
		}
		if p.Local {
			prefix += "@"
		}
		sb.WriteString("  " + prefix + p.Name + ": " + p.Value + "\n")
	}
}

func writeAuthBlocks(sb *strings.Builder, auth *CollectionAuth) {
	if auth == nil {
		return
	}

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

	// OAuth2 would need extensive handling - omitted for brevity
}

func needsQuoting(key string) bool {
	return strings.ContainsAny(key, " :\t\"{}[]")
}

func escapeQuotes(s string) string {
	return strings.ReplaceAll(s, "\"", "\\\"")
}
