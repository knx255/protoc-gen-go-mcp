package gen

import (
	"context"
	"encoding/json"
	"testing"

	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	mcpv1 "github.com/redpanda-data/protoc-gen-go-mcp/pkg/mcpv1"
	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/runtime"
	testdata "github.com/redpanda-data/protoc-gen-go-mcp/pkg/testdata/gen/go/testdata"
)

func toolOptionsMethod(svc, method string) protoreflect.MethodDescriptor {
	return testdata.File_testdata_tool_options_proto.Services().ByName(protoreflect.Name(svc)).Methods().ByName(protoreflect.Name(method))
}

func TestToolForMethod_ToolOptions(t *testing.T) {
	t.Run("inherits service defaults", func(t *testing.T) {
		g := NewWithT(t)
		tool := ToolForMethod(toolOptionsMethod("ToolOptionsService", "GetJob"), "Fetch a job.")
		g.Expect(tool.Name).To(Equal("get_job"))
		g.Expect(tool.Title).To(Equal("Get job"))
		g.Expect(tool.Description).To(Equal("Fetch a job."))
		g.Expect(tool.Annotations).To(Equal(&runtime.ToolAnnotations{
			ReadOnlyHint:  runtime.Bool(true),
			OpenWorldHint: runtime.Bool(false),
		}))
		g.Expect(tool.Icons).To(Equal([]runtime.Icon{{Src: "https://example.com/jobs.svg", MIMEType: "image/svg+xml", Sizes: []string{"any"}}}))
		g.Expect(string(tool.RawMeta)).To(MatchJSON(`{"vendor/category":"jobs","vendor/tier":"free"}`))
	})

	t.Run("method overrides per field", func(t *testing.T) {
		g := NewWithT(t)
		tool := ToolForMethod(toolOptionsMethod("ToolOptionsService", "DeleteJob"), "Internal note.")
		g.Expect(tool.Description).To(Equal("Permanently delete a job posting."))
		g.Expect(tool.Annotations).To(Equal(&runtime.ToolAnnotations{
			ReadOnlyHint:    runtime.Bool(false),
			DestructiveHint: runtime.Bool(true),
			IdempotentHint:  runtime.Bool(true),
			OpenWorldHint:   runtime.Bool(false), // inherited
		}))
		g.Expect(tool.Icons).To(HaveLen(1))
		g.Expect(tool.Icons[0].Theme).To(Equal("dark"))
		g.Expect(string(tool.RawMeta)).To(MatchJSON(`{"vendor/category":"jobs","vendor/tier":"pro","ui":{"resourceUri":"ui://jobs/delete.html"}}`))
	})

	t.Run("no options leaves tool untouched", func(t *testing.T) {
		g := NewWithT(t)
		tool := ToolForMethod(toolOptionsMethod("ToolOptionsPlainService", "Ping"), "Plain.")
		g.Expect(tool.Title).To(BeEmpty())
		g.Expect(tool.Annotations).To(BeNil())
		g.Expect(tool.Icons).To(BeNil())
		g.Expect(tool.RawMeta).To(BeNil())
	})
}

func TestRegisterService_ToolOptions(t *testing.T) {
	g := NewWithT(t)
	s := &collectingServer{}
	sd := testdata.File_testdata_tool_options_proto.Services().ByName("ToolOptionsService")
	RegisterService(s, sd, func(context.Context, protoreflect.MethodDescriptor, proto.Message) (proto.Message, error) {
		return nil, nil
	}, RegisterServiceOptions{})
	g.Expect(s.tools).To(HaveLen(2))
	for _, tool := range s.tools {
		g.Expect(tool.Annotations).NotTo(BeNil(), tool.Name)
		g.Expect(tool.RawMeta).NotTo(BeEmpty(), tool.Name)
	}
}

// invalidOptionsMethod builds a service whose options carry the given
// defaults and method options.
func invalidOptionsMethod(t *testing.T, defaults *mcpv1.ToolDefaults, opts *mcpv1.ToolOptions) protoreflect.MethodDescriptor {
	t.Helper()
	svcOpts := &descriptorpb.ServiceOptions{}
	if defaults != nil {
		proto.SetExtension(svcOpts, mcpv1.E_ToolDefaults, defaults)
	}
	methOpts := &descriptorpb.MethodOptions{}
	if opts != nil {
		proto.SetExtension(methOpts, mcpv1.E_Tool, opts)
	}
	fdp := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("invalid_tool_options.proto"),
		Package: proto.String("invalidopts"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("Req")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name:    proto.String("Svc"),
			Options: svcOpts,
			Method: []*descriptorpb.MethodDescriptorProto{{
				Name:       proto.String("Do"),
				InputType:  proto.String(".invalidopts.Req"),
				OutputType: proto.String(".invalidopts.Req"),
				Options:    methOpts,
			}},
		}},
	}
	fd, err := protodesc.NewFile(fdp, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatal(err)
	}
	return fd.Services().Get(0).Methods().Get(0)
}

func TestApplyToolOptions_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		defaults *mcpv1.ToolDefaults
		opts     *mcpv1.ToolOptions
		wantErr  string
	}{
		{"meta not json", nil, &mcpv1.ToolOptions{MetaJson: "{nope"}, "tool.meta_json"},
		{"meta not object", nil, &mcpv1.ToolOptions{MetaJson: `["a"]`}, "must be a JSON object"},
		{"default meta null", &mcpv1.ToolDefaults{MetaJson: "null"}, nil, "tool_defaults.meta_json"},
		{"icon without src", nil, &mcpv1.ToolOptions{Icons: []*mcpv1.Icon{{MimeType: "image/png"}}}, "src is required"},
		{"bad theme", nil, &mcpv1.ToolOptions{Icons: []*mcpv1.Icon{{Src: "x.png", Theme: "blue"}}}, "theme"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			md := invalidOptionsMethod(t, tt.defaults, tt.opts)
			err := ValidateToolOptions(md)
			g.Expect(err).To(MatchError(ContainSubstring(tt.wantErr)))

			// The tool is still built; invalid parts are just skipped.
			tool := ToolForMethod(md, "")
			g.Expect(tool.RawMeta).To(BeNil())
			g.Expect(tool.Icons).To(BeEmpty())
		})
	}

	t.Run("valid meta merged despite invalid default", func(t *testing.T) {
		g := NewWithT(t)
		md := invalidOptionsMethod(t, &mcpv1.ToolDefaults{MetaJson: "oops"}, &mcpv1.ToolOptions{MetaJson: `{"k":1}`})
		var tool runtime.Tool
		g.Expect(ApplyToolOptions(&tool, md)).To(HaveOccurred())
		var meta map[string]any
		g.Expect(json.Unmarshal(tool.RawMeta, &meta)).To(Succeed())
		g.Expect(meta).To(Equal(map[string]any{"k": float64(1)}))
	})
}
