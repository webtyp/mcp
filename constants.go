package mcp

// Common HTTP header constants used across server transports
const (
	headerContentType        = "Content-Type"
	mimeJSON                 = "application/json"
	HeaderKeySessionID       = "Mcp-Session-Id"
	HeaderKeyProtocolVersion = "Mcp-Protocol-Version"
	ContentTypeText          = "text"
	ContentTypeImage         = "image"
	ContentTypeAudio         = "audio"
	errMsgRequiresMFA        = " requires MFA, which an MCP session (a single bearer token) cannot prove: remove it from expose"
)
