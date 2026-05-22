// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package tfsdk

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/internal/fwschema"
	"github.com/hashicorp/terraform-plugin-framework/internal/fwschemadata"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Config represents a Terraform config.
type Config struct {
	Raw    tftypes.Value
	Schema fwschema.Schema
}

// Get populates the struct passed as `target` with the entire config.
func (c Config) Get(ctx context.Context, target interface{}) diag.Diagnostics {
	return c.data().Get(ctx, target)
}

// GetAttribute retrieves the attribute or block found at `path` and populates
// the `target` with the value. This method is intended for top level schema
// attributes or blocks. Use `types` package methods or custom types to step
// into collections.
//
// Attributes or elements under null or unknown collections return null
// values, however this behavior is not protected by compatibility promises.
func (c Config) GetAttribute(ctx context.Context, path path.Path, target interface{}) diag.Diagnostics {
	return c.data().GetAtPath(ctx, path, target)
}

// PathMatches returns all matching path.Paths from the given path.Expression.
//
// If a parent path is null or unknown, which would prevent a full expression
// from matching, the parent path is returned rather than no match to prevent
// false positives.
func (c Config) PathMatches(ctx context.Context, pathExpr path.Expression) (path.Paths, diag.Diagnostics) {
	return c.data().PathMatches(ctx, pathExpr)
}

// ApplyDefaults returns a copy of the configuration with schema-defined default
// values applied to any Computed attribute that is null in the configuration.
//
// This is an explicit, provider-invoked operation. The framework never mutates
// Config itself, so the returned Config is the only place defaults appear. This
// keeps protocol-provided configuration data (Config) distinct from
// framework-applied default data (the return value), avoiding any ambiguity
// about the source of a value.
//
// Defaults are only ever applied to Computed attributes; the schema's
// ValidateImplementation rejects a Default on a non-Computed attribute.
func (c Config) ApplyDefaults(ctx context.Context) (Config, diag.Diagnostics) {
	var diags diag.Diagnostics

	// A null configuration has no attributes to walk; return it unchanged.
	if c.Raw.IsNull() {
		return c, diags
	}

	data := fwschemadata.Data{
		Description:    fwschemadata.DataDescriptionConfiguration,
		Schema:         c.Schema,
		TerraformValue: c.Raw.Copy(),
	}

	diags.Append(data.TransformDefaults(ctx, c.Raw)...)

	return Config{
		Schema: c.Schema,
		Raw:    data.TerraformValue,
	}, diags
}

func (c Config) data() fwschemadata.Data {
	return fwschemadata.Data{
		Description:    fwschemadata.DataDescriptionConfiguration,
		Schema:         c.Schema,
		TerraformValue: c.Raw,
	}
}
