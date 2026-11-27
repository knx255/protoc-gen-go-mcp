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

package gen

import (
	"encoding/json"
	"testing"

	pgv "github.com/envoyproxy/protoc-gen-validate/validate"
	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

func u64p(v uint64) *uint64 { return &v }
func i64p(v int64) *int64   { return &v }
func bp(v bool) *bool       { return &v }

// pgvOptions builds FieldOptions carrying PGV rules. With asUnknown the
// extension is left in unknown fields, as when the options were parsed without
// the PGV extension registered (e.g. PGV imported under another proto path).
func pgvOptions(t *testing.T, rules *pgv.FieldRules, asUnknown bool) *descriptorpb.FieldOptions {
	t.Helper()
	opts := &descriptorpb.FieldOptions{}
	proto.SetExtension(opts, pgv.E_Rules, rules)
	if !asUnknown {
		return opts
	}
	raw, err := proto.Marshal(opts)
	if err != nil {
		t.Fatal(err)
	}
	unknown := &descriptorpb.FieldOptions{}
	if err := (proto.UnmarshalOptions{Resolver: new(protoregistry.Types)}).Unmarshal(raw, unknown); err != nil {
		t.Fatal(err)
	}
	if proto.HasExtension(unknown, pgv.E_Rules) || len(unknown.ProtoReflect().GetUnknown()) == 0 {
		t.Fatal("expected PGV rules to be kept as unknown fields")
	}
	return unknown
}

func loc(path []int32, leading, trailing string) *descriptorpb.SourceCodeInfo_Location {
	l := &descriptorpb.SourceCodeInfo_Location{Path: path, Span: []int32{0, 0, 0}}
	if leading != "" {
		l.LeadingComments = sp(leading)
	}
	if trailing != "" {
		l.TrailingComments = sp(trailing)
	}
	return l
}

// buildDocsMessage builds:
//
//	enum Color {
//	  COLOR_UNSPECIFIED = 0;
//	  // Warm color.
//	  COLOR_RED = 1;
//	  COLOR_BLUE = 2;
//	}
//	message Req {
//	  // Free-text keywords.
//	  string query = 1 [(validate.rules).string = {ignore_empty: true, max_len: 200, min_len: 2}];
//	  string code = 2 [(validate.rules).string.len = 2];
//	  // Page size.
//	  int32 page_size = 3 [(validate.rules).int32 = {gte: 0, lte: 20}];
//	  int64 job_id = 4 [(validate.rules).int64.gt = 0];
//	  // Colors to include.
//	  repeated Color colors = 5 [(validate.rules).repeated = {max_items: 3, unique: true, items: {enum: {not_in: [0]}}}];
//	  Color color = 6 [(validate.rules).enum = {not_in: [0]}];           // (rules left as unknown fields)
//	  repeated string names = 7 [(validate.rules).repeated = {min_items: 1, items: {string: {min_len: 1, max_len: 10}}}];
//	  Color any_color = 8; // Any color, trailing comment.
//	  oneof target { string url = 9; }  // url: "Target URL."
//	  int32 offset = 10 [(validate.rules).int32 = {gt: 5, ignore_empty: true}];
//	}
func buildDocsMessage(t *testing.T, withSourceInfo bool) protoreflect.MessageDescriptor {
	t.Helper()
	optional := flp(descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL)
	repeated := flp(descriptorpb.FieldDescriptorProto_LABEL_REPEATED)
	str := ftp(descriptorpb.FieldDescriptorProto_TYPE_STRING)
	enum := ftp(descriptorpb.FieldDescriptorProto_TYPE_ENUM)
	field := func(name string, num int32, typ *descriptorpb.FieldDescriptorProto_Type, label *descriptorpb.FieldDescriptorProto_Label, opts *descriptorpb.FieldOptions) *descriptorpb.FieldDescriptorProto {
		f := &descriptorpb.FieldDescriptorProto{Name: sp(name), Number: i32p(num), Type: typ, Label: label, JsonName: sp(name), Options: opts}
		if *typ == descriptorpb.FieldDescriptorProto_TYPE_ENUM {
			f.TypeName = sp(".doctest.Color")
		}
		return f
	}
	notUnspecified := &pgv.FieldRules{Type: &pgv.FieldRules_Enum{Enum: &pgv.EnumRules{NotIn: []int32{0}}}}
	url := field("url", 9, str, optional, nil)
	url.OneofIndex = i32p(0)
	fdp := &descriptorpb.FileDescriptorProto{
		Name:    sp("doctest.proto"),
		Package: sp("doctest"),
		Syntax:  sp("proto3"),
		EnumType: []*descriptorpb.EnumDescriptorProto{{
			Name: sp("Color"),
			Value: []*descriptorpb.EnumValueDescriptorProto{
				{Name: sp("COLOR_UNSPECIFIED"), Number: i32p(0)},
				{Name: sp("COLOR_RED"), Number: i32p(1)},
				{Name: sp("COLOR_BLUE"), Number: i32p(2)},
			},
		}},
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: sp("Req"),
			Field: []*descriptorpb.FieldDescriptorProto{
				field("query", 1, str, optional, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_String_{String_: &pgv.StringRules{
					IgnoreEmpty: bp(true), MaxLen: u64p(200), MinLen: u64p(2),
				}}}, false)),
				field("code", 2, str, optional, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_String_{String_: &pgv.StringRules{Len: u64p(2)}}}, false)),
				field("page_size", 3, ftp(descriptorpb.FieldDescriptorProto_TYPE_INT32), optional, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_Int32{Int32: &pgv.Int32Rules{
					Gte: i32p(0), Lte: i32p(20),
				}}}, false)),
				field("job_id", 4, ftp(descriptorpb.FieldDescriptorProto_TYPE_INT64), optional, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_Int64{Int64: &pgv.Int64Rules{Gt: i64p(0)}}}, false)),
				field("colors", 5, enum, repeated, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_Repeated{Repeated: &pgv.RepeatedRules{
					MaxItems: u64p(3), Unique: bp(true), Items: notUnspecified,
				}}}, false)),
				field("color", 6, enum, optional, pgvOptions(t, notUnspecified, true)),
				field("names", 7, str, repeated, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_Repeated{Repeated: &pgv.RepeatedRules{
					MinItems: u64p(1), Items: &pgv.FieldRules{Type: &pgv.FieldRules_String_{String_: &pgv.StringRules{MinLen: u64p(1), MaxLen: u64p(10)}}},
				}}}, false)),
				field("any_color", 8, enum, optional, nil),
				url,
				field("offset", 10, ftp(descriptorpb.FieldDescriptorProto_TYPE_INT32), optional, pgvOptions(t, &pgv.FieldRules{Type: &pgv.FieldRules_Int32{Int32: &pgv.Int32Rules{
					Gt: i32p(5), IgnoreEmpty: bp(true),
				}}}, false)),
			},
			OneofDecl: []*descriptorpb.OneofDescriptorProto{{Name: sp("target")}},
		}},
	}
	if withSourceInfo {
		// Paths: 4 = message_type, 2 = field; 5 = enum_type, 2 = value.
		fdp.SourceCodeInfo = &descriptorpb.SourceCodeInfo{Location: []*descriptorpb.SourceCodeInfo_Location{
			loc([]int32{5, 0, 2, 1}, " Warm color.\n", ""),
			loc([]int32{4, 0, 2, 0}, " Free-text keywords.\n buf:lint:ignore FIELD_LOWER_SNAKE_CASE\n", ""),
			loc([]int32{4, 0, 2, 2}, " Page size.\n", ""),
			loc([]int32{4, 0, 2, 4}, " Colors to include.\n", ""),
			loc([]int32{4, 0, 2, 7}, "", " Any color, trailing comment.\n"),
			loc([]int32{4, 0, 2, 8}, " Target URL.\n", ""),
		}}
	}
	file, err := protodesc.NewFile(fdp, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("failed to create file descriptor: %v", err)
	}
	return file.Messages().Get(0)
}

func schemaJSON(t *testing.T, md protoreflect.MessageDescriptor) map[string]any {
	t.Helper()
	raw, err := json.Marshal(MessageSchema(md, SchemaOptions{}))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out["properties"].(map[string]any)
}

func TestFieldDescriptionsFromComments(t *testing.T) {
	g := NewWithT(t)
	props := schemaJSON(t, buildDocsMessage(t, true))

	g.Expect(props["query"]).To(HaveKeyWithValue("description", "Free-text keywords."), "leading comment, buf:lint lines stripped")
	g.Expect(props["page_size"]).To(HaveKeyWithValue("description", "Page size."))
	g.Expect(props["code"]).NotTo(HaveKey("description"), "no comment, no description")

	// Repeated field: description on the array, not on items.
	colors := props["colors"].(map[string]any)
	g.Expect(colors["description"]).To(Equal("Colors to include.\n\nAllowed values:\n- COLOR_RED: Warm color.\n- COLOR_BLUE"))
	g.Expect(colors["items"]).NotTo(HaveKey("description"))

	// Trailing comment fallback; no in/not_in rules, so UNSPECIFIED stays listed.
	g.Expect(props["any_color"]).To(HaveKeyWithValue("description",
		"Any color, trailing comment.\n\nAllowed values:\n- COLOR_UNSPECIFIED\n- COLOR_RED: Warm color.\n- COLOR_BLUE"))

	// Enum value docs are emitted even without a field comment.
	g.Expect(props["color"]).To(HaveKeyWithValue("description", "Allowed values:\n- COLOR_RED: Warm color.\n- COLOR_BLUE"))

	// Oneof member: field comment first, then the discriminator hint.
	target := props["target"].(map[string]any)["properties"].(map[string]any)
	g.Expect(target["url"]).To(HaveKeyWithValue("description", "Target URL.\n\nThe value when which=\"url\"."))
}

func TestFieldDescriptionsWithoutSourceInfo(t *testing.T) {
	g := NewWithT(t)
	props := schemaJSON(t, buildDocsMessage(t, false))
	for _, name := range []string{"query", "page_size", "colors", "any_color", "color"} {
		g.Expect(props[name]).NotTo(HaveKey("description"), name)
	}
	target := props["target"].(map[string]any)["properties"].(map[string]any)
	g.Expect(target["url"]).To(HaveKeyWithValue("description", "The value when which=\"url\"."))
}

func TestPGVConstraints(t *testing.T) {
	g := NewWithT(t)
	props := schemaJSON(t, buildDocsMessage(t, false))

	// ignore_empty: the empty string must stay valid, so no minLength.
	g.Expect(props["query"]).To(Equal(map[string]any{"type": "string", "maxLength": float64(200)}))
	g.Expect(props["code"]).To(Equal(map[string]any{"type": "string", "minLength": float64(2), "maxLength": float64(2)}))
	g.Expect(props["page_size"]).To(Equal(map[string]any{"type": "integer", "minimum": float64(0), "maximum": float64(20)}))
	g.Expect(props["job_id"]).To(Equal(map[string]any{"type": "string", "minimum": float64(1)}))
	// ignore_empty with a positive lower bound: 0 stays valid, so no minimum.
	g.Expect(props["offset"]).To(Equal(map[string]any{"type": "integer"}))

	// Repeated: array keywords on the array, item rules (enum not_in) on items.
	g.Expect(props["colors"]).To(Equal(map[string]any{
		"type": "array", "maxItems": float64(3), "uniqueItems": true,
		"items": map[string]any{"type": "string", "enum": []any{"COLOR_RED", "COLOR_BLUE"}},
	}))
	g.Expect(props["names"]).To(Equal(map[string]any{
		"type": "array", "minItems": float64(1),
		"items": map[string]any{"type": "string", "minLength": float64(1), "maxLength": float64(10)},
	}))

	// Rules parsed as unknown fields are recovered; not_in [0] drops UNSPECIFIED.
	g.Expect(props["color"]).To(Equal(map[string]any{"type": "string", "enum": []any{"COLOR_RED", "COLOR_BLUE"}}))
	// No rules: every value.
	g.Expect(props["any_color"]).To(Equal(map[string]any{"type": "string", "enum": []any{"COLOR_UNSPECIFIED", "COLOR_RED", "COLOR_BLUE"}}))
}
