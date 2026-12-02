// Copyright 2025 Redpanda Data, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package generator

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/gomega"

	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/runtime/gosdk"
	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/runtime/mark3labs"
	testdata "github.com/redpanda-data/protoc-gen-go-mcp/pkg/testdata/gen/go/testdata"
	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/testdata/gen/go/testdata/testdatamcp"
)

type toolOptionsServer struct{}

func (toolOptionsServer) GetJob(context.Context, *testdata.ToolOptionsRequest) (*testdata.ToolOptionsResponse, error) {
	return &testdata.ToolOptionsResponse{}, nil
}

func (toolOptionsServer) DeleteJob(context.Context, *testdata.ToolOptionsRequest) (*testdata.ToolOptionsResponse, error) {
	return &testdata.ToolOptionsResponse{}, nil
}

// wantDeleteJobGoSDK is the tools/list wire shape of the generated
// delete_job tool (minus schemas) as seen by an MCP client. go-sdk models
// readOnlyHint/idempotentHint as plain bools, so an explicit false is
// omitted — equivalent, since false is the spec default.
const wantDeleteJobGoSDK = `{
  "name": "delete_job",
  "title": "Delete job",
  "description": "Permanently delete a job posting.",
  "annotations": {"title": "Delete job", "destructiveHint": true, "idempotentHint": true, "openWorldHint": false},
  "icons": [{"src": "https://example.com/delete-dark.png", "mimeType": "image/png", "sizes": ["48x48", "96x96"], "theme": "dark"}],
  "_meta": {"ui": {"resourceUri": "ui://jobs/delete.html"}, "vendor/category": "jobs", "vendor/tier": "pro"}
}`

func listedTool(g Gomega, raw []byte, name string) map[string]any {
	var tools []map[string]any
	g.Expect(json.Unmarshal(raw, &tools)).To(Succeed())
	for _, tool := range tools {
		if tool["name"] == name {
			delete(tool, "inputSchema")
			delete(tool, "outputSchema")
			return tool
		}
	}
	g.Expect(name).To(BeEmpty(), "tool not listed")
	return nil
}

func TestToolOptions_GoSDK(t *testing.T) {
	g := NewWithT(t)
	rawSrv, adapter := gosdk.NewServer("t", "1")
	testdatamcp.RegisterToolOptionsServiceHandler(adapter, toolOptionsServer{})

	ctx := context.Background()
	clientT, serverT := mcp.NewInMemoryTransports()
	go func() { _ = rawSrv.Run(ctx, serverT) }()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx, clientT, nil)
	g.Expect(err).NotTo(HaveOccurred())
	defer session.Close()

	res, err := session.ListTools(ctx, nil)
	g.Expect(err).NotTo(HaveOccurred())
	raw, err := json.Marshal(res.Tools)
	g.Expect(err).NotTo(HaveOccurred())

	got, err := json.Marshal(listedTool(g, raw, "delete_job"))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(got).To(MatchJSON(wantDeleteJobGoSDK))

	// Defaults-only tool: readOnly true, no destructive/idempotent hints.
	getJob, err := json.Marshal(listedTool(g, raw, "get_job"))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(getJob).To(MatchJSON(`{
	  "name": "get_job",
	  "title": "Get job",
	  "description": "Inherits all service defaults.\n",
	  "annotations": {"title": "Get job", "readOnlyHint": true, "openWorldHint": false},
	  "icons": [{"src": "https://example.com/jobs.svg", "mimeType": "image/svg+xml", "sizes": ["any"]}],
	  "_meta": {"vendor/category": "jobs", "vendor/tier": "free"}
	}`))
}

func TestToolOptions_Mark3labs(t *testing.T) {
	g := NewWithT(t)
	rawSrv, adapter := mark3labs.NewServer("t", "1")
	testdatamcp.RegisterToolOptionsServiceHandler(adapter, toolOptionsServer{})

	ctx := context.Background()
	rawSrv.HandleMessage(ctx, json.RawMessage(`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`))
	resp := rawSrv.HandleMessage(ctx, json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	b, err := json.Marshal(resp)
	g.Expect(err).NotTo(HaveOccurred())
	var envelope struct {
		Result struct {
			Tools json.RawMessage `json:"tools"`
		} `json:"result"`
	}
	g.Expect(json.Unmarshal(b, &envelope)).To(Succeed())

	// mcp-go has no Tool.title / icons: the title travels in annotations.
	// mcp-go v0.37's Tool.MarshalJSON also drops _meta on the wire (the
	// adapter still sets Tool.Meta for newer mcp-go versions).
	got, err := json.Marshal(listedTool(g, envelope.Result.Tools, "delete_job"))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(got).To(MatchJSON(`{
	  "name": "delete_job",
	  "description": "Permanently delete a job posting.",
	  "annotations": {"title": "Delete job", "readOnlyHint": false, "destructiveHint": true, "idempotentHint": true, "openWorldHint": false}
	}`))
}
