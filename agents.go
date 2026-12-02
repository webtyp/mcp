package mcp

import (
	"webtyp.com/model"
	"webtyp.com/router"
)

// serverVersion is the version every Tools server announces to a client.
const serverVersion = "0.0.1"

// Tools lets an agent call, at MCPPath, the tools the app opened. The app names it where it chooses its transports;
// appkit builds the tools (from appkit.App.OpenToAgents) and only sees the small interface it declares.
//
//	backend.Backend{Agents: mcp.Tools{}}
type Tools struct{}

// MountTools builds the MCP server named name with tools and mounts it on r; authorize decides each call.
func (Tools) MountTools(r router.Router, name string, authorize model.Authorizer, tools []Tool) error {
	s, err := NewServer(Config{Name: name, Version: serverVersion, Authorize: authorize}, []ToolProvider{staticProvider(tools)})
	if err != nil {
		return err
	}
	s.MountAPI(r)
	return nil
}

type staticProvider []Tool

func (s staticProvider) Tools() []Tool { return []Tool(s) }
