package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Autumn-27/artex/db"
)

// TestSharedBrowserNeedsExplicitOptInInRequiredMode pins the required-mode
// gate: the panel-hosted shared browser dials from the panel, outside the task
// egress policy, so a configured proxy alone no longer attaches it. Only the
// operator's ARTEX_SANDBOX_SHARED_BROWSER=unconfined acknowledgement does, and
// then the earlier proxy/target-gate condition still applies.
func TestSharedBrowserNeedsExplicitOptInInRequiredMode(t *testing.T) {
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy", "ARTEX_EGRESS_PROXY"} {
		t.Setenv(k, "")
	}
	args, _ := json.Marshal([]string{"@playwright/mcp", "--proxy-server", "http://127.0.0.1:8788"})
	withProxy := &db.MCPServer{Name: browserMCPName, Transport: "stdio", Command: "npx", Args: args}
	noProxy := &db.MCPServer{Name: browserMCPName, Transport: "stdio", Command: "npx"}
	ctx := context.Background()

	// Only the exact lowercase value counts (surrounding space is trimmed).
	for _, v := range []string{"", "1", "true", "on", "Unconfined", "UNCONFINED"} {
		t.Setenv(envSandboxSharedBrowser, v)
		if sharedBrowserAllowedInSandbox(ctx, withProxy) {
			t.Errorf("%s=%q with a browser proxy: shared browser allowed, want refused without the explicit opt-in", envSandboxSharedBrowser, v)
		}
	}

	t.Setenv(envSandboxSharedBrowser, " unconfined ")
	if !sharedBrowserAllowedInSandbox(ctx, withProxy) {
		t.Errorf("opted in with a browser proxy: shared browser refused, want allowed")
	}
	if sharedBrowserAllowedInSandbox(ctx, noProxy) {
		t.Errorf("opted in without proxy or target gate: shared browser allowed, want refused")
	}
}
