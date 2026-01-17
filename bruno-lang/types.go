package bruno

// KeyValuePair represents a key-value pair with optional enabled flag
type KeyValuePair struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled,omitempty"`
	Type    string `json:"type,omitempty"`
	Local   bool   `json:"local,omitempty"`
}

// MultipartFormItem represents a multipart form item
type MultipartFormItem struct {
	Name        string   `json:"name"`
	Value       string   `json:"value,omitempty"`
	Type        string   `json:"type"` // "text" or "file"
	Enabled     bool     `json:"enabled,omitempty"`
	ContentType string   `json:"contentType,omitempty"`
	FilePath    string   `json:"filePath,omitempty"`
	Selected    bool     `json:"selected,omitempty"`
	ValueArray  []string `json:"-"`
}

// FileItem represents a file item
type FileItem struct {
	FilePath    string `json:"filePath"`
	ContentType string `json:"contentType,omitempty"`
	Selected    bool   `json:"selected,omitempty"`
}

// OAuth2Config represents OAuth2 authentication configuration
type OAuth2Config struct {
	GrantType            string `json:"grantType"`
	AccessTokenUrl       string `json:"accessTokenUrl,omitempty"`
	RefreshTokenUrl      string `json:"refreshTokenUrl,omitempty"`
	Username             string `json:"username,omitempty"`
	Password             string `json:"password,omitempty"`
	CallbackUrl          string `json:"callbackUrl,omitempty"`
	AuthorizationUrl     string `json:"authorizationUrl,omitempty"`
	ClientId             string `json:"clientId,omitempty"`
	ClientSecret         string `json:"clientSecret,omitempty"`
	Scope                string `json:"scope,omitempty"`
	State                string `json:"state,omitempty"`
	Pkce                 bool   `json:"pkce,omitempty"`
	CredentialsPlacement string `json:"credentialsPlacement,omitempty"`
	CredentialsId        string `json:"credentialsId,omitempty"`
	TokenPlacement       string `json:"tokenPlacement,omitempty"`
	TokenHeaderPrefix    string `json:"tokenHeaderPrefix,omitempty"`
	TokenQueryKey        string `json:"tokenQueryKey,omitempty"`
	AutoFetchToken       bool   `json:"autoFetchToken,omitempty"`
	AutoRefreshToken     bool   `json:"autoRefreshToken,omitempty"`
}

// Auth represents authentication configuration
type Auth struct {
	Mode   string        `json:"mode,omitempty"`
	AWSV4  *AWSV4Auth    `json:"awsv4,omitempty"`
	Basic  *BasicAuth    `json:"basic,omitempty"`
	Bearer *BearerAuth   `json:"bearer,omitempty"`
	Digest *DigestAuth   `json:"digest,omitempty"`
	NTLM   *NTLMAuth     `json:"ntlm,omitempty"`
	OAuth2 *OAuth2Config `json:"oauth2,omitempty"`
	WSSE   *WSSEAuth     `json:"wsse,omitempty"`
	APIKey *APIKeyAuth   `json:"apikey,omitempty"`
}

// AWSV4Auth represents AWS V4 authentication
type AWSV4Auth struct {
	AccessKeyId     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	SessionToken    string `json:"sessionToken,omitempty"`
	Service         string `json:"service,omitempty"`
	Region          string `json:"region,omitempty"`
	ProfileName     string `json:"profileName,omitempty"`
}

// BasicAuth represents basic authentication
type BasicAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// BearerAuth represents bearer token authentication
type BearerAuth struct {
	Token string `json:"token"`
}

// DigestAuth represents digest authentication
type DigestAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// NTLMAuth represents NTLM authentication
type NTLMAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Domain   string `json:"domain,omitempty"`
}

// WSSEAuth represents WSSE authentication
type WSSEAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// APIKeyAuth represents API key authentication
type APIKeyAuth struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Placement string `json:"placement"`
}

// Body represents request body configuration
type Body struct {
	Mode           string              `json:"mode,omitempty"`
	JSON           string              `json:"json,omitempty"`
	Text           string              `json:"text,omitempty"`
	XML            string              `json:"xml,omitempty"`
	Sparql         string              `json:"sparql,omitempty"`
	GraphQL        *GraphQLBody        `json:"graphql,omitempty"`
	FormUrlEncoded []KeyValuePair      `json:"formUrlEncoded,omitempty"`
	MultipartForm  []MultipartFormItem `json:"multipartForm,omitempty"`
	File           []FileItem          `json:"file,omitempty"`
	GRPC           []GRPCMessage       `json:"grpc,omitempty"`
	WS             []WSMessage         `json:"ws,omitempty"`
}

// GraphQLBody represents GraphQL body
type GraphQLBody struct {
	Query     string `json:"query,omitempty"`
	Variables string `json:"variables,omitempty"`
}

// GRPCMessage represents a gRPC message
type GRPCMessage struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// WSMessage represents a WebSocket message
type WSMessage struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Content string `json:"content"`
}

// HTTPRequest represents HTTP request configuration
type HTTPRequest struct {
	Method string `json:"method"`
	URL    string `json:"url,omitempty"`
	Body   string `json:"body,omitempty"`
	Auth   string `json:"auth,omitempty"`
}

// GRPCRequest represents gRPC request configuration
type GRPCRequest struct {
	URL        string `json:"url,omitempty"`
	Method     string `json:"method,omitempty"`
	Body       string `json:"body,omitempty"`
	ProtoPath  string `json:"protoPath,omitempty"`
	Auth       string `json:"auth,omitempty"`
	MethodType string `json:"methodType,omitempty"`
}

// WSRequest represents WebSocket request configuration
type WSRequest struct {
	URL        string `json:"url,omitempty"`
	Body       string `json:"body,omitempty"`
	Auth       string `json:"auth,omitempty"`
	MethodType string `json:"methodType,omitempty"`
}

// Settings represents request settings
type Settings struct {
	EncodeUrl         bool        `json:"encodeUrl,omitempty"`
	Timeout           interface{} `json:"timeout,omitempty"` // Can be int or "inherit"
	FollowRedirects   *bool       `json:"followRedirects,omitempty"`
	MaxRedirects      *int        `json:"maxRedirects,omitempty"`
	KeepAliveInterval int         `json:"keepAliveInterval,omitempty"`
}

// Meta represents metadata
type Meta struct {
	Name string   `json:"name,omitempty"`
	Type string   `json:"type,omitempty"`
	Seq  string   `json:"seq,omitempty"`
	Tags []string `json:"tags,omitempty"`
}

// Vars represents variables
type Vars struct {
	Req []KeyValuePair `json:"req,omitempty"`
	Res []KeyValuePair `json:"res,omitempty"`
}

// BruDocument represents the parsed .bru file structure
type BruDocument struct {
	Meta       *Meta          `json:"meta,omitempty"`
	HTTP       *HTTPRequest   `json:"http,omitempty"`
	GRPC       *GRPCRequest   `json:"grpc,omitempty"`
	WS         *WSRequest     `json:"ws,omitempty"`
	Params     []KeyValuePair `json:"params,omitempty"`
	Headers    []KeyValuePair `json:"headers,omitempty"`
	Metadata   []KeyValuePair `json:"metadata,omitempty"`
	Auth       *Auth          `json:"auth,omitempty"`
	Body       *Body          `json:"body,omitempty"`
	Vars       *Vars          `json:"vars,omitempty"`
	Assertions []KeyValuePair `json:"assertions,omitempty"`
	Script     *Script        `json:"script,omitempty"`
	Tests      string         `json:"tests,omitempty"`
	Settings   *Settings      `json:"settings,omitempty"`
	Docs       string         `json:"docs,omitempty"`
	Examples   []*Example     `json:"examples,omitempty"`
	// OAuth2 additional params
	OAuth2AdditionalParamsAuthReqHeaders             []KeyValuePair `json:"oauth2_additional_parameters_auth_req_headers,omitempty"`
	OAuth2AdditionalParamsAuthReqQueryParams         []KeyValuePair `json:"oauth2_additional_parameters_auth_req_queryparams,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqHeaders      []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_headers,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqQueryParams  []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_queryparams,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqBody         []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_bodyvalues,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqHeaders     []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_headers,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqQueryParams []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_queryparams,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqBody        []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_bodyvalues,omitempty"`
}

// Script represents script blocks
type Script struct {
	Req string `json:"req,omitempty"`
	Res string `json:"res,omitempty"`
}

// OAuth2AdditionalParam represents an OAuth2 additional parameter with sendIn info
type OAuth2AdditionalParam struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
	SendIn  string `json:"sendIn,omitempty"` // "headers", "queryparams", or "body"
}

// Example represents a parsed example block
type Example struct {
	Name        string           `json:"name,omitempty"`
	Description string           `json:"description,omitempty"`
	Request     *ExampleRequest  `json:"request,omitempty"`
	Response    *ExampleResponse `json:"response,omitempty"`
}

// ExampleRequest represents the request part of an example
type ExampleRequest struct {
	URL     string         `json:"url,omitempty"`
	Method  string         `json:"method,omitempty"`
	Mode    string         `json:"mode,omitempty"`
	Headers []KeyValuePair `json:"headers,omitempty"`
	Body    *Body          `json:"body,omitempty"`
}

// ExampleResponse represents the response part of an example
type ExampleResponse struct {
	Status *ExampleStatus `json:"status,omitempty"`
	Body   *ExampleBody   `json:"body,omitempty"`
}

// ExampleStatus represents response status
type ExampleStatus struct {
	Code int `json:"code,omitempty"`
}

// ExampleBody represents response body
type ExampleBody struct {
	Type    string `json:"type,omitempty"`
	Content string `json:"content,omitempty"`
}

// CollectionDocument represents a parsed collection .bru file
type CollectionDocument struct {
	Meta    *CollectionMeta `json:"meta,omitempty"`
	Auth    *CollectionAuth `json:"auth,omitempty"`
	Query   []KeyValuePair  `json:"query,omitempty"`
	Headers []KeyValuePair  `json:"headers,omitempty"`
	Vars    *Vars           `json:"vars,omitempty"`
	Script  *Script         `json:"script,omitempty"`
	Tests   string          `json:"tests,omitempty"`
	Docs    string          `json:"docs,omitempty"`
	// OAuth2 additional params for collection level
	OAuth2AdditionalParamsAuthReqHeaders             []KeyValuePair `json:"oauth2_additional_parameters_auth_req_headers,omitempty"`
	OAuth2AdditionalParamsAuthReqQueryParams         []KeyValuePair `json:"oauth2_additional_parameters_auth_req_queryparams,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqHeaders      []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_headers,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqQueryParams  []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_queryparams,omitempty"`
	OAuth2AdditionalParamsAccessTokenReqBody         []KeyValuePair `json:"oauth2_additional_parameters_access_token_req_bodyvalues,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqHeaders     []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_headers,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqQueryParams []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_queryparams,omitempty"`
	OAuth2AdditionalParamsRefreshTokenReqBody        []KeyValuePair `json:"oauth2_additional_parameters_refresh_token_req_bodyvalues,omitempty"`
}

// CollectionMeta represents collection metadata
type CollectionMeta struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"` // Always "collection"
}

// CollectionAuth represents collection-level auth (just mode)
type CollectionAuth struct {
	Mode   string        `json:"mode,omitempty"`
	AWSV4  *AWSV4Auth    `json:"awsv4,omitempty"`
	Basic  *BasicAuth    `json:"basic,omitempty"`
	Bearer *BearerAuth   `json:"bearer,omitempty"`
	Digest *DigestAuth   `json:"digest,omitempty"`
	NTLM   *NTLMAuth     `json:"ntlm,omitempty"`
	OAuth2 *OAuth2Config `json:"oauth2,omitempty"`
	WSSE   *WSSEAuth     `json:"wsse,omitempty"`
	APIKey *APIKeyAuth   `json:"apikey,omitempty"`
}

// EnvDocument represents a parsed environment .bru file
type EnvDocument struct {
	Variables []EnvVariable `json:"variables,omitempty"`
}

// EnvVariable represents an environment variable
type EnvVariable struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
	Secret  bool   `json:"secret,omitempty"`
}
