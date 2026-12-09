package terraform

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

const optionalVariableDeclarations = `
variable "settings" {
  type = object({
    required = string
    enabled  = optional(bool, true)
    note     = optional(string)
    nested   = optional(object({
      path = optional(string, "index.html")
    }), {})
    entries = optional(list(object({
      name = string
      mode = optional(string, "default")
    })), [])
  })
  default = {
    required = "default"
    enabled = null
    nested = null
    entries = [{name = "primary"}, {name = "secondary", mode = "configured"}]
  }
  validation {
    condition     = length(var.settings.required) > 0
    error_message = "Provide a required value."
  }
}

variable "missing" {
  type = object({ field = optional(string, "fallback") })
}

variable "invalid_required" {
  type = object({
    required = string
    optional = optional(string, "fallback")
  })
  default = {}
}

variable "invalid_type" {
  type = object({enabled = optional(bool, "invalid-bool")})
  default = {}
}

variable "optional_only" {
  type    = object({ note = optional(string) })
  default = {}
}

variable "required_nonnull" {
  type     = object({ enabled = optional(bool, true) })
  nullable = false
}

variable "nonnull" {
  type     = object({ enabled = optional(bool, true) })
  default  = {}
  nullable = false
}

variable "quoted_nonnull" {
  type     = object({ enabled = optional(bool, true) })
  default  = {}
  nullable = "false"
}

variable "mapped_objects" {
  type = object({
    presets = map(object({port = optional(number, 443)}))
  })
  default = {
    presets = { alpha = {}, beta = { port = 8443 } }
  }
}

variable "tuple_objects" {
  type = object({
    selections = tuple([object({label = optional(string, "default")})])
  })
  default = {
    selections = [{}]
  }
}

variable "plain" {
  type    = string
  default = 42
}
`

func TestOptionalTerraformVariableDefaults(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "variables.tf"), []byte(optionalVariableDeclarations), 0o600))

	t.Run("default values and nested objects", func(t *testing.T) {
		values, err := buildVariablesForDirectory(dir, "")
		require.NoError(t, err)
		settings := values["settings"]
		require.Equal(t, cty.True, settings.GetAttr("enabled"))
		require.True(t, settings.Type().HasAttribute("note"))
		require.Equal(t, cty.NullVal(cty.String), settings.GetAttr("note"))
		require.Equal(t, cty.StringVal("index.html"), settings.GetAttr("nested").GetAttr("path"))
		items := settings.GetAttr("entries").AsValueSlice()
		require.Len(t, items, 2)
		require.Equal(t, cty.StringVal("default"), items[0].GetAttr("mode"))
		require.Equal(t, cty.StringVal("configured"), items[1].GetAttr("mode"))
		require.NotContains(t, values, "missing")
		require.Equal(t, cty.EmptyObjectVal, values["invalid_required"])
		require.Equal(t, cty.EmptyObjectVal, values["invalid_type"])
		require.True(t, values["optional_only"].Type().HasAttribute("note"))
		require.Equal(t, cty.NullVal(cty.String), values["optional_only"].GetAttr("note"))
		require.True(t, cty.NumberIntVal(42).RawEquals(values["plain"]))
		presets := values["mapped_objects"].GetAttr("presets").AsValueMap()
		require.True(t, cty.NumberIntVal(443).RawEquals(presets["alpha"].GetAttr("port")))
		require.True(t, cty.NumberIntVal(8443).RawEquals(presets["beta"].GetAttr("port")))
		require.Equal(t, cty.StringVal("default"), values["tuple_objects"].GetAttr("selections").AsValueSlice()[0].GetAttr("label"))
		require.NotContains(t, values, "required_nonnull")
	})

	t.Run("existing precedence and invalid inputs", func(t *testing.T) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.auto.tfvars"), []byte(
			`settings = { required = "automatic", enabled = true }`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "terraform.tfvars"), []byte(
			`settings = { required = "tfvars", enabled = false, nested = { path = "home.html" } }`), 0o600))
		custom := filepath.Join(dir, "custom.tfvars")
		require.NoError(t, os.WriteFile(custom, []byte(`
settings = { required = "custom", enabled = null }
invalid_required = { required = [1] }
`), 0o600))

		values, err := buildVariablesForDirectory(dir, "")
		require.NoError(t, err)
		settings := values["settings"]
		require.Equal(t, cty.StringVal("tfvars"), settings.GetAttr("required"))
		require.Equal(t, cty.False, settings.GetAttr("enabled"))
		require.Equal(t, cty.StringVal("home.html"), settings.GetAttr("nested").GetAttr("path"))

		values, err = buildVariablesForDirectory(dir, custom)
		require.NoError(t, err)
		settings = values["settings"]
		require.Equal(t, cty.StringVal("custom"), settings.GetAttr("required"))
		require.Equal(t, cty.True, settings.GetAttr("enabled"))
		require.Equal(t, cty.StringVal("index.html"), settings.GetAttr("nested").GetAttr("path"))
		require.False(t, values["invalid_required"].Type().HasAttribute("optional"))
	})

	t.Run("explicit null follows the whole variable declaration", func(t *testing.T) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "terraform.tfvars"), []byte(`
settings = null
nonnull = null
required_nonnull = null
quoted_nonnull = null
`), 0o600))
		values, err := buildVariablesForDirectory(dir, "")
		require.NoError(t, err)
		require.True(t, values["settings"].IsNull())
		require.True(t, values["required_nonnull"].IsNull())
		require.False(t, values["nonnull"].IsNull())
		require.Equal(t, cty.True, values["nonnull"].GetAttr("enabled"))
		require.Equal(t, cty.True, values["quoted_nonnull"].GetAttr("enabled"))
	})
}

func BenchmarkLoadOptionalTerraformVariables(b *testing.B) {
	dir := b.TempDir()
	require.NoError(b, os.WriteFile(filepath.Join(dir, "variables.tf"), []byte(optionalVariableDeclarations), 0o600))
	require.NoError(b, os.WriteFile(filepath.Join(dir, "terraform.tfvars"), nil, 0o600))
	b.ReportAllocs()
	for b.Loop() {
		values, err := buildVariablesForDirectory(dir, "")
		if err != nil || !cty.True.RawEquals(values["settings"].GetAttr("enabled")) {
			b.Fatalf("unexpected variable result: %v", err)
		}
	}
}
