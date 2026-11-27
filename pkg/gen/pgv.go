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
	pgv "github.com/envoyproxy/protoc-gen-validate/validate"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// pgvFieldRules returns the protoc-gen-validate (envoyproxy, `validate.rules`)
// rules of a field, or nil. When the options were parsed without the PGV
// extension registered (it then sits in unknown fields), they are re-parsed
// with the global type registry, which includes PGV via this package's import.
func pgvFieldRules(fd protoreflect.FieldDescriptor) *pgv.FieldRules {
	opts, ok := fd.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return nil
	}
	if !proto.HasExtension(opts, pgv.E_Rules) {
		if len(opts.ProtoReflect().GetUnknown()) == 0 {
			return nil
		}
		raw, err := proto.Marshal(opts)
		if err != nil {
			return nil
		}
		reparsed := &descriptorpb.FieldOptions{}
		if err := (proto.UnmarshalOptions{Resolver: protoregistry.GlobalTypes}).Unmarshal(raw, reparsed); err != nil {
			return nil
		}
		if !proto.HasExtension(reparsed, pgv.E_Rules) {
			return nil
		}
		opts = reparsed
	}
	rules, _ := proto.GetExtension(opts, pgv.E_Rules).(*pgv.FieldRules)
	return rules
}

// pgvConstraints maps scalar PGV rules (string length / pattern / format,
// numeric ranges) to JSON Schema keywords, mirroring ExtractValidateConstraints
// for buf.validate. With ignore_empty the zero value is always accepted, so
// lower bounds that would reject it are not emitted.
func pgvConstraints(rules *pgv.FieldRules) map[string]any {
	c := map[string]any{}
	if rules == nil {
		return c
	}
	if s := rules.GetString_(); s != nil {
		ignoreEmpty := s.GetIgnoreEmpty()
		switch {
		case s.Len != nil:
			if !ignoreEmpty {
				c["minLength"] = int(s.GetLen())
			}
			c["maxLength"] = int(s.GetLen())
		default:
			if s.MinLen != nil && !ignoreEmpty {
				c["minLength"] = int(s.GetMinLen())
			}
			if s.MaxLen != nil {
				c["maxLength"] = int(s.GetMaxLen())
			}
		}
		if s.Pattern != nil && !ignoreEmpty {
			c["pattern"] = s.GetPattern()
		}
		switch {
		case s.GetEmail():
			c["format"] = "email"
		case s.GetUuid():
			c["format"] = "uuid"
		case s.GetUri():
			c["format"] = "uri"
		}
	}
	type bounds struct {
		gt, gte, lt, lte *float64
		ignoreEmpty      bool
	}
	f := func(v *int64) *float64 {
		if v == nil {
			return nil
		}
		x := float64(*v)
		return &x
	}
	var b *bounds
	if r := rules.GetInt32(); r != nil {
		b = &bounds{gt: f(i32(r.Gt)), gte: f(i32(r.Gte)), lt: f(i32(r.Lt)), lte: f(i32(r.Lte)), ignoreEmpty: r.GetIgnoreEmpty()}
	} else if r := rules.GetInt64(); r != nil {
		b = &bounds{gt: f(r.Gt), gte: f(r.Gte), lt: f(r.Lt), lte: f(r.Lte), ignoreEmpty: r.GetIgnoreEmpty()}
	} else if r := rules.GetUint32(); r != nil {
		b = &bounds{gt: f(u32(r.Gt)), gte: f(u32(r.Gte)), lt: f(u32(r.Lt)), lte: f(u32(r.Lte)), ignoreEmpty: r.GetIgnoreEmpty()}
	} else if r := rules.GetUint64(); r != nil {
		b = &bounds{gt: f(u64(r.Gt)), gte: f(u64(r.Gte)), lt: f(u64(r.Lt)), lte: f(u64(r.Lte)), ignoreEmpty: r.GetIgnoreEmpty()}
	} else if r := rules.GetSint32(); r != nil {
		b = &bounds{gt: f(i32(r.Gt)), gte: f(i32(r.Gte)), lt: f(i32(r.Lt)), lte: f(i32(r.Lte)), ignoreEmpty: r.GetIgnoreEmpty()}
	} else if r := rules.GetSint64(); r != nil {
		b = &bounds{gt: f(r.Gt), gte: f(r.Gte), lt: f(r.Lt), lte: f(r.Lte), ignoreEmpty: r.GetIgnoreEmpty()}
	}
	if b != nil {
		// Integers: express exclusive bounds as inclusive ones (same as the
		// buf.validate mapping). Skip lower bounds above 0 under ignore_empty.
		switch {
		case b.gt != nil:
			c["minimum"] = int(*b.gt) + 1
		case b.gte != nil:
			c["minimum"] = int(*b.gte)
		}
		if b.ignoreEmpty {
			if m, ok := c["minimum"].(int); ok && m > 0 {
				delete(c, "minimum")
			}
		}
		switch {
		case b.lt != nil:
			c["maximum"] = int(*b.lt) - 1
		case b.lte != nil:
			c["maximum"] = int(*b.lte)
		}
	}
	if r := rules.GetDouble(); r != nil {
		floatBounds(c, r.Gt, r.Gte, r.Lt, r.Lte)
	}
	if r := rules.GetFloat(); r != nil {
		floatBounds(c, f32(r.Gt), f32(r.Gte), f32(r.Lt), f32(r.Lte))
	}
	return c
}

func floatBounds(c map[string]any, gt, gte, lt, lte *float64) {
	switch {
	case gt != nil:
		c["exclusiveMinimum"] = *gt
	case gte != nil:
		c["minimum"] = *gte
	}
	switch {
	case lt != nil:
		c["exclusiveMaximum"] = *lt
	case lte != nil:
		c["maximum"] = *lte
	}
}

// pgvRepeatedConstraints maps PGV repeated rules to array keywords and
// returns the per-item rules.
func pgvRepeatedConstraints(rules *pgv.FieldRules) (map[string]any, *pgv.FieldRules) {
	c := map[string]any{}
	r := rules.GetRepeated()
	if r == nil {
		return c, nil
	}
	if r.MinItems != nil && !r.GetIgnoreEmpty() {
		c["minItems"] = int(r.GetMinItems())
	}
	if r.MaxItems != nil {
		c["maxItems"] = int(r.GetMaxItems())
	}
	if r.GetUnique() {
		c["uniqueItems"] = true
	}
	return c, r.GetItems()
}

func i32(v *int32) *int64 {
	if v == nil {
		return nil
	}
	x := int64(*v)
	return &x
}

func u32(v *uint32) *int64 {
	if v == nil {
		return nil
	}
	x := int64(*v)
	return &x
}

func u64(v *uint64) *int64 {
	if v == nil {
		return nil
	}
	x := int64(*v)
	return &x
}

func f32(v *float32) *float64 {
	if v == nil {
		return nil
	}
	x := float64(*v)
	return &x
}
