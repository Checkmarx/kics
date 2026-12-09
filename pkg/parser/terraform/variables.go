package terraform

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/rs/zerolog/log"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"

	"github.com/Checkmarx/kics/v2/pkg/parser/terraform/converter"
	"github.com/Checkmarx/kics/v2/pkg/parser/utils"
)

var inputVariableMap = make(converter.VariableMap)

// Cache for directory-level variable resolution
var (
	variableCache      = make(map[string]converter.VariableMap)
	variableCacheMutex sync.RWMutex
)

func mergeMaps(baseMap, newItems converter.VariableMap) {
	for key, value := range newItems {
		baseMap[key] = value
	}
}

type optionalVariableConstraint struct {
	typ         cty.Type
	defaults    *typeexpr.Defaults
	nullDefault cty.Value
}

func readInputVariableDeclarations(filename string) (converter.VariableMap, map[string]optionalVariableConstraint, error) {
	parsedFile, err := parseFile(filename, false)
	if err != nil || parsedFile == nil {
		return nil, nil, err
	}
	content, _, _ := parsedFile.Body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{
				Type:       "variable",
				LabelNames: []string{"name"},
			},
		},
	})

	defaultValuesMap := make(converter.VariableMap)
	constraints := make(map[string]optionalVariableConstraint)
	for _, block := range content.Blocks {
		if len(block.Labels) == 0 || block.Labels[0] == "" {
			continue
		}
		name := block.Labels[0]
		attr, _ := block.Body.JustAttributes()
		if defaultValue, exists := attr["default"]; exists {
			defaultVar, _ := defaultValue.Expr.Value(nil)
			defaultValuesMap[name] = defaultVar
		}
		if typeAttribute, exists := attr["type"]; exists {
			typ, defaults, diagnostics := typeexpr.TypeConstraintWithDefaults(typeAttribute.Expr)
			if !diagnostics.HasErrors() && hasOptionalAttributes(typ) {
				constraint := optionalVariableConstraint{typ: typ, defaults: defaults}
				if attribute, exists := attr["nullable"]; exists {
					value, diagnostics := attribute.Expr.Value(nil)
					nullable, err := convert.Convert(value, cty.Bool)
					if !diagnostics.HasErrors() && err == nil && nullable.RawEquals(cty.False) {
						constraint.nullDefault = defaultValuesMap[name]
					}
				}
				constraints[name] = constraint
			}
		}
	}
	return defaultValuesMap, constraints, nil
}

func hasOptionalAttributes(typ cty.Type) bool {
	switch {
	case typ.IsObjectType():
		if len(typ.OptionalAttributes()) > 0 {
			return true
		}
		for _, child := range typ.AttributeTypes() {
			if hasOptionalAttributes(child) {
				return true
			}
		}
	case typ.IsTupleType():
		for _, child := range typ.TupleElementTypes() {
			if hasOptionalAttributes(child) {
				return true
			}
		}
	case typ.IsCollectionType():
		return hasOptionalAttributes(typ.ElementType())
	}
	return false
}

func applyOptionalVariableDefaults(values converter.VariableMap, constraints map[string]optionalVariableConstraint) {
	for name, constraint := range constraints {
		value, found := values[name]
		if !found || value == cty.NilVal {
			continue
		}
		if value.IsNull() && constraint.nullDefault != cty.NilVal {
			value = constraint.nullDefault
		}
		if !value.IsKnown() || value.IsNull() {
			continue
		}
		withDefaults := value
		if constraint.defaults != nil {
			withDefaults = constraint.defaults.Apply(value)
		}
		// Do not assign inferred defaults when the complete input is invalid.
		if converted, err := convert.Convert(withDefaults, constraint.typ); err == nil {
			values[name] = converted
		}
	}
}

func checkTfvarsValid(f *hcl.File, filename string) error {
	content, _, _ := f.Body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{
				Type:       "variable",
				LabelNames: []string{"name"},
			},
		},
	})
	if len(content.Blocks) > 0 {
		return fmt.Errorf("failed to get variables from %s, .tfvars file is used to assing values not to declare new variables", filename)
	}
	return nil
}

func getInputVariablesFromFile(filename string) (converter.VariableMap, error) {
	parsedFile, err := parseFile(filename, false)
	if err != nil || parsedFile == nil {
		return nil, err
	}
	err = checkTfvarsValid(parsedFile, filename)
	if err != nil {
		return nil, err
	}

	attrs := parsedFile.Body.(*hclsyntax.Body).Attributes
	variables := make(converter.VariableMap)
	for name, attr := range attrs {
		value, _ := attr.Expr.Value(&hcl.EvalContext{})
		variables[name] = value
	}
	return variables, nil
}

// buildVariablesForDirectory scans a directory once and builds the complete variable map
func buildVariablesForDirectory(currentPath, terraformVarsPath string) (converter.VariableMap, error) {
	variablesMap := make(converter.VariableMap)
	constraints := make(map[string]optionalVariableConstraint)

	// Get all .tf files
	tfFiles, err := filepath.Glob(filepath.Join(currentPath, "*.tf"))
	if err != nil {
		log.Error().Msg("Error getting .tf files")
		return variablesMap, err
	}

	// Process all .tf files for default values
	for _, tfFile := range tfFiles {
		variables, fileConstraints, errDefaultValues := readInputVariableDeclarations(tfFile)
		if errDefaultValues != nil {
			log.Error().Msgf("Error getting default values from %s", tfFile)
			log.Err(errDefaultValues)
			continue
		}
		mergeMaps(variablesMap, variables)
		for name, constraint := range fileConstraints {
			constraints[name] = constraint
		}
	}
	tfVarsFiles, err := filepath.Glob(filepath.Join(currentPath, "*.auto.tfvars"))
	if err != nil {
		log.Error().Msg("Error getting .auto.tfvars files")
	}

	_, err = os.Stat(filepath.Join(currentPath, "terraform.tfvars"))
	if err != nil {
		log.Trace().Msgf("terraform.tfvars not found on %s", currentPath)
	} else {
		tfVarsFiles = append(tfVarsFiles, filepath.Join(currentPath, "terraform.tfvars"))
	}

	for _, tfVarsFile := range tfVarsFiles {
		variables, errInputVariables := getInputVariablesFromFile(tfVarsFile)
		if errInputVariables != nil {
			log.Error().Msgf("Error getting values from %s", tfVarsFile)
			log.Err(errInputVariables)
			continue
		}
		mergeMaps(variablesMap, variables)
	}

	// Process custom terraform vars path if provided
	if terraformVarsPath != "" {
		_, err = os.Stat(terraformVarsPath)
		if err != nil {
			log.Trace().Msgf("%s file not found", terraformVarsPath)
		} else {
			variables, errInputVariables := getInputVariablesFromFile(terraformVarsPath)
			if errInputVariables != nil {
				log.Error().Msgf("Error getting values from %s", terraformVarsPath)
				log.Err(errInputVariables)
			} else {
				mergeMaps(variablesMap, variables)
			}
		}
	}

	applyOptionalVariableDefaults(variablesMap, constraints)
	return variablesMap, nil
}

// getInputVariables now uses caching to avoid rescanning directories
func getInputVariables(currentPath, fileContent, terraformVarsPath string, secureSourcePaths []string, strictSourceResolver bool) {
	// Extract terraform vars path from file content if not provided
	// If the flag is empty let's look for the value in the first written line of the file
	if terraformVarsPath == "" {
		terraformVarsPathRegex := regexp.MustCompile(`(?m)^\s*// kics_terraform_vars: ([\w/\\.:-]+)\r?\n`)
		terraformVarsPathMatch := terraformVarsPathRegex.FindStringSubmatch(fileContent)
		if terraformVarsPathMatch != nil {
			_, sanitizeErr := utils.SanitizePath(secureSourcePaths, terraformVarsPathMatch[1])
			if !strictSourceResolver || sanitizeErr == nil {
				// There is a path to the variables file in the file so that will be the path to the variables tf file
				terraformVarsPath = terraformVarsPathMatch[1]
				// If the path contains ":" assume it's a global path
				if !strings.Contains(terraformVarsPath, ":") {
					// If not then add the current folder path before so that the comment path can be relative
					terraformVarsPath = filepath.Join(currentPath, terraformVarsPath)
				}
			}
		}
	}
	// Create a cache key that includes the custom vars path if provided
	cacheKey := currentPath
	if terraformVarsPath != "" {
		cacheKey = currentPath + "|" + terraformVarsPath
	}

	// Try to get from cache first
	variableCacheMutex.RLock()
	if cachedVars, exists := variableCache[cacheKey]; exists {
		variableCacheMutex.RUnlock()
		inputVariableMap["var"] = cty.ObjectVal(cachedVars)
		return
	}
	variableCacheMutex.RUnlock()

	// Cache miss - build variables for this directory
	variablesMap, err := buildVariablesForDirectory(currentPath, terraformVarsPath)
	if err != nil {
		log.Error().Msgf("Error building variables for directory %s: %v", currentPath, err)
		return
	}

	// Store in cache
	variableCacheMutex.Lock()
	variableCache[cacheKey] = variablesMap
	variableCacheMutex.Unlock()

	inputVariableMap["var"] = cty.ObjectVal(variablesMap)
}
