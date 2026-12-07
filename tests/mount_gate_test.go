package mcp_test

import (
	"strings"
	"testing"

	"webtyp.com/context"
	"webtyp.com/fmt"
	"webtyp.com/mcp"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/router/backend/mock"
)

const callGuarded = `{"jsonrpc":"2.0","id":"1","method":"tools/call","params":{"name":"guarded","arguments":{}}}`

// serveMCP posts body to a mounted /mcp as userID with assurance, from network, and returns what the agent reads.
func serveMCP(t *testing.T, srv *mcp.Server, network string, assurance model.Assurance) string {
	t.Helper()
	r := &mock.Router{}
	srv.MountAPI(r)
	ctx := &mock.Context{InMethod: "POST", InPath: mcp.MCPPath, InBody: []byte(callGuarded)}
	ctx.SetUserID("ana")
	ctx.SetAssurance(assurance)
	ctx.SetValue(router.ContextKeyNetwork, network)
	r.Invoke("POST", mcp.MCPPath, ctx)
	return string(ctx.ResponseBody())
}

// From the Internet a protected tool needs the second factor, as every protected /api route (SECURITY M3).
func TestMountGate_InternetNeedsSecondFactor(t *testing.T) {
	srv, err := mcp.NewServer(mcp.Config{Name: "t", Version: "1", Authorize: mcp.AllowAll}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.AddTool(okTool("guarded", model.AccessGuarded, "data")); err != nil {
		t.Fatal(err)
	}
	if out := serveMCP(t, srv, router.NetworkInternet, model.AssuranceSingleFactor); !strings.Contains(out, "second factor") {
		t.Errorf("one factor from the Internet reached a guarded tool: %s", out)
	}
	if out := serveMCP(t, srv, router.NetworkInternet, model.AssuranceMultiFactor); !strings.Contains(out, `"ok"`) {
		t.Errorf("two factors from the Internet must reach the tool: %s", out)
	}
	if out := serveMCP(t, srv, router.NetworkLocal, model.AssuranceSingleFactor); !strings.Contains(out, `"ok"`) {
		t.Errorf("one factor from the local network must reach the tool: %s", out)
	}
}

// An internal tool error reaches an agent over HTTP as «internal error», never its text; a domain error keeps its
// message. The daemon, which calls HandleMessage itself, still sees the text.
func TestMountGate_InternalErrorTextHidden(t *testing.T) {
	srv, err := mcp.NewServer(mcp.Config{Name: "t", Version: "1", Authorize: mcp.AllowAll}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tool := okTool("guarded", model.AccessGuarded, "data")
	tool.Execute = func(*context.Context, mcp.Request) (*mcp.Result, error) {
		return nil, fmt.Err("pq: relation secret_table does not exist")
	}
	if err := srv.AddTool(tool); err != nil {
		t.Fatal(err)
	}
	out := serveMCP(t, srv, router.NetworkLocal, model.AssuranceMultiFactor)
	if strings.Contains(out, "secret_table") || !strings.Contains(out, "internal error") {
		t.Errorf("over HTTP the agent read %s, want only «internal error»", out)
	}
	daemon := context.Background()
	daemon.Set(mcp.CtxKeyUserID, "daemon")
	if got, _ := callTool(srv, daemon, "guarded"); !strings.Contains(got, "secret_table") {
		t.Errorf("the daemon must still read the tool's error: %s", got)
	}
}
