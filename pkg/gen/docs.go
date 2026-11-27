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
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// descriptorComment returns the cleaned leading comment of a descriptor,
// falling back to its trailing comment. It is empty when the descriptor has
// no source info (e.g. descriptors built at runtime without source_code_info).
func descriptorComment(d protoreflect.Descriptor) string {
	file := d.ParentFile()
	if file == nil {
		return ""
	}
	loc := file.SourceLocations().ByDescriptor(d)
	comment := strings.TrimSpace(CleanComment(loc.LeadingComments))
	if comment == "" {
		comment = strings.TrimSpace(CleanComment(loc.TrailingComments))
	}
	return comment
}

// enumValuesDoc renders "Allowed values" documentation for the given enum
// values, one per line with the value comment when present. It returns an
// empty string when none of the values carries a comment: the bare names are
// already listed in the schema "enum" keyword.
func enumValuesDoc(values []protoreflect.EnumValueDescriptor) string {
	lines := make([]string, 0, len(values))
	documented := false
	for _, v := range values {
		comment := strings.Join(strings.Fields(descriptorComment(v)), " ")
		if comment == "" {
			lines = append(lines, "- "+string(v.Name()))
			continue
		}
		documented = true
		lines = append(lines, "- "+string(v.Name())+": "+comment)
	}
	if !documented {
		return ""
	}
	return "Allowed values:\n" + strings.Join(lines, "\n")
}

// joinDescriptions joins non-empty description parts with a blank line.
func joinDescriptions(parts ...string) string {
	nonEmpty := parts[:0:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, "\n\n")
}

// withDescription prepends doc to the schema's existing description (if any).
func withDescription(schema map[string]any, doc string) {
	if doc == "" {
		return
	}
	existing, _ := schema["description"].(string)
	schema["description"] = joinDescriptions(doc, existing)
}
