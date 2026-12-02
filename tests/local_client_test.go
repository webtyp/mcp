package mcp_test

import (
	"strings"
	"testing"

	"webtyp.com/context"
	"webtyp.com/mcp"
	"webtyp.com/model"
)

// A local client is the HTTP client without the network: the same requests reach the same
// server and come back the same way.
func TestLocalClient_SameAnswersAsHTTP(t *testing.T) {
	tool := mcp.Tool{Name: "catalog.specialty.read", Description: "Find specialty.", Resource: "specialty", Action: model.Read,
		Execute: func(ctx *context.Context, req mcp.Request) (*mcp.Result, error) {
			return mcp.Text("echo:" + req.Params.Arguments), nil
		}}
	srv, err := mcp.NewServer(mcp.Config{Name: "test-server", Version: "1.0.0", Authorize: mcp.AllowAll},
		[]mcp.ToolProvider{toolList{tool}})
	if err != nil {
		t.Fatalf("mcp.NewServer: %v", err)
	}
	client := mcp.NewLocalClient(srv, "test-user")

	var list []byte
	client.Call(context.Background(), string(mcp.MethodToolsList), nil, func(body []byte, err error) {
		if err != nil {
			t.Fatalf("tools/list: %v", err)
		}
		list = body
	})
	if !strings.Contains(string(list), tool.Name) {
		t.Fatalf("tools/list = %s, want %s", list, tool.Name)
	}

	var got []byte
	params := &mcp.CallToolParams{Name: tool.Name, Arguments: `{"search":"pe"}`}
	client.Call(context.Background(), string(mcp.MethodToolsCall), params, func(body []byte, err error) {
		if err != nil {
			t.Fatalf("tools/call: %v", err)
		}
		got = body
	})
	if !strings.Contains(string(got), `echo:{\"search\":\"pe\"}`) {
		t.Errorf("tools/call = %s", got)
	}
}

// toolList is a ToolProvider with a fixed list.
type toolList []mcp.Tool

func (l toolList) Tools() []mcp.Tool { return l }
