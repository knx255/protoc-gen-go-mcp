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
	"go/parser"
	"go/token"
	"testing"

	. "github.com/onsi/gomega"
)

// TestRequireToolName pins the opt-in mode used by the protoc plugin by
// default (require_tool_name=true): only methods with an explicit
// (mcp.v1.tool_name) option become tools.
func TestRequireToolName(t *testing.T) {
	t.Run("only configured methods are emitted", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateInProcess(g, []string{"testdata/tool_naming.proto"}, true)
		g.Expect(resp.GetError()).To(BeEmpty())
		g.Expect(resp.File).To(HaveLen(1))

		content := resp.File[0].GetContent()
		// Configured method GetDashboard is a tool named exactly "get_dashboard".
		g.Expect(content).To(ContainSubstring("ToolNamingService_GetDashboardTool"))
		g.Expect(content).To(MatchRegexp(`Name:\s*"get_dashboard"`))
		g.Expect(content).To(ContainSubstring("GetDashboard(ctx context.Context"))
		// Methods relying on derived names are not generated at all, neither
		// as tools nor in the server interface.
		g.Expect(content).NotTo(ContainSubstring("GetWidget"))
		g.Expect(content).NotTo(ContainSubstring("GetEquityResearchReport"))

		// The trimmed file is still valid Go.
		_, err := parser.ParseFile(token.NewFileSet(), resp.File[0].GetName(), content, parser.AllErrors)
		g.Expect(err).NotTo(HaveOccurred())
	})

	t.Run("files without configured methods produce no output", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateInProcess(g, []string{"testdata/test_service.proto", "testdata/edge_cases.proto"}, true)
		g.Expect(resp.GetError()).To(BeEmpty())
		g.Expect(resp.File).To(BeEmpty())
	})

	t.Run("disabled keeps every unary method", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateInProcess(g, []string{"testdata/tool_naming.proto"}, false)
		g.Expect(resp.GetError()).To(BeEmpty())
		g.Expect(resp.File).To(HaveLen(1))
		content := resp.File[0].GetContent()
		g.Expect(content).To(ContainSubstring("ToolNamingService_GetDashboardTool"))
		g.Expect(content).To(ContainSubstring("ToolNamingService_GetWidgetTool"))
	})
}
