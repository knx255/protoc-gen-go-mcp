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
	"errors"
	"fmt"
	"maps"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	mcpv1 "github.com/redpanda-data/protoc-gen-go-mcp/pkg/mcpv1"
	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/runtime"
)

// MethodToolOptions returns the (mcp.v1.tool) option on the method, or nil.
func MethodToolOptions(method protoreflect.MethodDescriptor) *mcpv1.ToolOptions {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil || !proto.HasExtension(opts, mcpv1.E_Tool) {
		return nil
	}
	v, _ := proto.GetExtension(opts, mcpv1.E_Tool).(*mcpv1.ToolOptions)
	return v
}

// ServiceToolDefaults returns the (mcp.v1.tool_defaults) option on the
// service, or nil.
func ServiceToolDefaults(service protoreflect.ServiceDescriptor) *mcpv1.ToolDefaults {
	opts, ok := service.Options().(*descriptorpb.ServiceOptions)
	if !ok || opts == nil || !proto.HasExtension(opts, mcpv1.E_ToolDefaults) {
		return nil
	}
	v, _ := proto.GetExtension(opts, mcpv1.E_ToolDefaults).(*mcpv1.ToolDefaults)
	return v
}

// ApplyToolOptions merges the service's (mcp.v1.tool_defaults) and the
// method's (mcp.v1.tool) into tool: title, description override,
// annotations, icons and _meta.
//
// Merge rules: each annotation hint set on the method overrides the
// service default; non-empty method icons replace the default icons;
// _meta keys are shallow-merged with the method winning.
//
// Invalid values (a meta_json that is not a JSON object, an icon
// without src or with an unknown theme) are skipped and reported in the
// returned error, so the dynamic registration path can still publish
// the tool while the generator fails the build.
func ApplyToolOptions(tool *runtime.Tool, method protoreflect.MethodDescriptor) error {
	var defaults *mcpv1.ToolDefaults
	if svc, ok := method.Parent().(protoreflect.ServiceDescriptor); ok {
		defaults = ServiceToolDefaults(svc)
	}
	opts := MethodToolOptions(method)
	if defaults == nil && opts == nil {
		return nil
	}

	var errs []error

	if t := strings.TrimSpace(opts.GetTitle()); t != "" {
		tool.Title = t
	}
	if d := strings.TrimSpace(opts.GetDescription()); d != "" {
		tool.Description = d
	}

	tool.Annotations = mergeAnnotations(defaults.GetAnnotations(), opts.GetAnnotations())

	icons := opts.GetIcons()
	if len(icons) == 0 {
		icons = defaults.GetIcons()
	}
	for i, icon := range icons {
		if err := validateIcon(icon); err != nil {
			errs = append(errs, fmt.Errorf("icons[%d]: %w", i, err))
			continue
		}
		tool.Icons = append(tool.Icons, runtime.Icon{
			Src:      icon.GetSrc(),
			MIMEType: icon.GetMimeType(),
			Sizes:    append([]string(nil), icon.GetSizes()...),
			Theme:    icon.GetTheme(),
		})
	}

	meta := map[string]any{}
	for _, src := range []struct {
		where, raw string
	}{
		{"tool_defaults.meta_json", defaults.GetMetaJson()},
		{"tool.meta_json", opts.GetMetaJson()},
	} {
		m, err := parseMetaJSON(src.raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", src.where, err))
			continue
		}
		maps.Copy(meta, m)
	}
	if len(meta) > 0 {
		// json.Marshal sorts map keys, so generated output is deterministic.
		raw, err := json.Marshal(meta)
		if err != nil {
			errs = append(errs, fmt.Errorf("meta_json: %w", err))
		} else {
			tool.RawMeta = raw
		}
	}

	return errors.Join(errs...)
}

// ValidateToolOptions reports invalid (mcp.v1.tool) / (mcp.v1.tool_defaults)
// values that affect the given method.
func ValidateToolOptions(method protoreflect.MethodDescriptor) error {
	var scratch runtime.Tool
	return ApplyToolOptions(&scratch, method)
}

func mergeAnnotations(base, override *mcpv1.ToolAnnotations) *runtime.ToolAnnotations {
	pick := func(has func(*mcpv1.ToolAnnotations) bool, get func(*mcpv1.ToolAnnotations) bool) *bool {
		for _, a := range []*mcpv1.ToolAnnotations{override, base} {
			if a != nil && has(a) {
				return new(get(a))
			}
		}
		return nil
	}
	out := &runtime.ToolAnnotations{
		ReadOnlyHint: pick(
			func(a *mcpv1.ToolAnnotations) bool { return a.ReadOnlyHint != nil },
			(*mcpv1.ToolAnnotations).GetReadOnlyHint),
		DestructiveHint: pick(
			func(a *mcpv1.ToolAnnotations) bool { return a.DestructiveHint != nil },
			(*mcpv1.ToolAnnotations).GetDestructiveHint),
		IdempotentHint: pick(
			func(a *mcpv1.ToolAnnotations) bool { return a.IdempotentHint != nil },
			(*mcpv1.ToolAnnotations).GetIdempotentHint),
		OpenWorldHint: pick(
			func(a *mcpv1.ToolAnnotations) bool { return a.OpenWorldHint != nil },
			(*mcpv1.ToolAnnotations).GetOpenWorldHint),
	}
	if *out == (runtime.ToolAnnotations{}) {
		return nil
	}
	return out
}

func validateIcon(icon *mcpv1.Icon) error {
	if strings.TrimSpace(icon.GetSrc()) == "" {
		return errors.New("src is required")
	}
	switch icon.GetTheme() {
	case "", "light", "dark":
	default:
		return fmt.Errorf("theme %q must be \"light\" or \"dark\"", icon.GetTheme())
	}
	return nil
}

func parseMetaJSON(raw string) (map[string]any, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil || m == nil {
		return nil, fmt.Errorf("must be a JSON object, got %q", raw)
	}
	return m, nil
}
