package mcp

import (
	"webtyp.com/context"
	"webtyp.com/json"
	"webtyp.com/model"
)

type Request struct {
	Params CallToolParams
	// Action is the CRUD letter ('c','r','u','d'). It stays a byte because it is handed to
	// Validate(action byte) on the ormc-generated models — that is the boundary, and this
	// package does not drag the refactor across it.
	Action byte
}

type Tool struct {
	Name        string
	Description string
	// InputSchema is the JSON Schema of the arguments; empty = no arguments. A tool whose arguments are a Go type
	// writes InputSchema: mcp.SchemaOf(&SearchArgs{}); webtyp.com/agenttools gives it already built.
	InputSchema string
	// Destructive tells the client the tool may delete or overwrite what the person cannot get back, so it asks the
	// person first (MCP destructiveHint).
	Destructive bool
	Resource    model.Resource // required with AccessGuarded; must be empty otherwise
	// Action es obligatoria con AccessGuarded (es la mitad del permiso que se
	// comprueba) y debe ser cero con AccessAuthenticated/AccessPublic, donde
	// no hay recurso sobre el que actuar. Ver AddTool.
	Action  model.Action
	Access  model.Access // zero = model.AccessGuarded: identity AND permission
	Execute func(ctx *context.Context, req Request) (*Result, error)
}

// actionByte is the CRUD letter of a single action, for the ormc Validate boundary.
func (t Tool) actionByte() byte {
	s := t.Action.String()
	if len(s) == 0 {
		return 0
	}
	return s[0]
}

// DecodableFields combines Decodable (codec) with Validate (validation).
// ormc-generated model types satisfy this interface.
type DecodableFields interface {
	model.Decodable
	Validate(action byte) error
}

func (r *Request) Bind(target DecodableFields) error {
	if err := json.Decode([]byte(r.Params.Arguments), target); err != nil {
		return err
	}
	return target.Validate(r.Action)
}

func Text(text string) *Result {
	return NewResult(TextBlock(text))
}

func Image(data []byte, mimeType string) *Result {
	return NewResult(ImageBlock(data, mimeType))
}

type ToolProvider interface {
	Tools() []Tool
}

// The MCP tool annotations: a client (for example webtyp/agent) may run a read-only tool without asking the person,
// and asks first before a destructive one.
const (
	readOnlyAnnotations    = `{"readOnlyHint":true}`
	destructiveAnnotations = `{"destructiveHint":true}`
)

// annotationsOf declares a tool read-only only when its Action is exactly model.Read, and destructive when it says so.
// Every other tool, including public and authenticated ones that carry no Action, is announced without hints, which
// MCP defines as "may modify": closed by default.
func annotationsOf(t Tool) string {
	switch {
	case t.Action == model.Read:
		return readOnlyAnnotations
	case t.Destructive:
		return destructiveAnnotations
	}
	return ""
}
