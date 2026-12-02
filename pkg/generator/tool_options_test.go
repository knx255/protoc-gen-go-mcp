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
	"testing"

	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	mcpv1 "github.com/redpanda-data/protoc-gen-go-mcp/pkg/mcpv1"
)

// generateWithToolOptions runs the generator over a synthetic file whose
// single method carries the given (mcp.v1.tool) option.
func generateWithToolOptions(g Gomega, opts *mcpv1.ToolOptions) *pluginpb.CodeGeneratorResponse {
	methOpts := &descriptorpb.MethodOptions{}
	proto.SetExtension(methOpts, mcpv1.E_ToolName, "do_it")
	proto.SetExtension(methOpts, mcpv1.E_Tool, opts)
	file := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("synthetic/opts.proto"),
		Package:    proto.String("synthetic"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"mcp/v1/annotations.proto"},
		Options:    &descriptorpb.FileOptions{GoPackage: proto.String("example.com/synthetic;synthetic")},
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("Req")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("Svc"),
			Method: []*descriptorpb.MethodDescriptorProto{{
				Name:       proto.String("Do"),
				InputType:  proto.String(".synthetic.Req"),
				OutputType: proto.String(".synthetic.Req"),
				Options:    methOpts,
			}},
		}},
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{file.GetName()},
		ProtoFile: []*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto),
			protodesc.ToFileDescriptorProto(mcpv1.File_mcp_v1_annotations_proto),
			file,
		},
	}
	plugin, err := protogen.Options{}.New(req)
	g.Expect(err).NotTo(HaveOccurred())
	for _, f := range plugin.Files {
		if f.Generate {
			NewFileGenerator(f, plugin).RequireToolName(true).Generate("mcp")
		}
	}
	return plugin.Response()
}

func TestToolOptions_Generator(t *testing.T) {
	t.Run("valid options are rendered", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateWithToolOptions(g, &mcpv1.ToolOptions{
			Title:       "Do it",
			Annotations: &mcpv1.ToolAnnotations{ReadOnlyHint: proto.Bool(true)},
			MetaJson:    `{"b":1,"a":2}`,
		})
		g.Expect(resp.GetError()).To(BeEmpty())
		g.Expect(resp.File).To(HaveLen(1))
		content := resp.File[0].GetContent()
		g.Expect(content).To(MatchRegexp(`Title:\s*"Do it"`))
		g.Expect(content).To(MatchRegexp(`Annotations:\s*&runtime\.ToolAnnotations\{ReadOnlyHint:\s*runtime\.Bool\(true\)\}`))
		// Keys are sorted for deterministic output.
		g.Expect(content).To(MatchRegexp(`RawMeta:\s*json\.RawMessage\("\{\\"a\\":2,\\"b\\":1\}"\)`))
	})

	t.Run("invalid meta_json fails generation", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateWithToolOptions(g, &mcpv1.ToolOptions{MetaJson: "not json"})
		g.Expect(resp.GetError()).To(ContainSubstring("synthetic.Svc.Do: (mcp.v1.tool)"))
		g.Expect(resp.GetError()).To(ContainSubstring("must be a JSON object"))
	})

	t.Run("icon without src fails generation", func(t *testing.T) {
		g := NewWithT(t)
		resp := generateWithToolOptions(g, &mcpv1.ToolOptions{Icons: []*mcpv1.Icon{{MimeType: "image/png"}}})
		g.Expect(resp.GetError()).To(ContainSubstring("src is required"))
	})
}
