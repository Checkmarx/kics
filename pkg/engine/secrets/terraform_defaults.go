package secrets

import (
	"context"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"

	"github.com/Checkmarx/kics/v2/pkg/engine"
	"github.com/Checkmarx/kics/v2/pkg/model"
)

const (
	genericQueryID            = "3e2d3b2f-c22a-4df1-9cc6-a7a0aebb0c99"
	terraformSecretKey        = "secret_key"
	terraformDefaultAttribute = "default"
)

type terraformVariable struct {
	directory string
	name      string
}

type terraformDefault struct {
	variable terraformVariable
	file     *model.FileMetadata
	source   hcl.Range
	value    string
}

func terraformDefaultQuery(queries []RegexQuery, includesBuiltInSecrets bool) *RegexQuery {
	if includesBuiltInSecrets {
		for i := range queries {
			if queries[i].ID == genericQueryID {
				return &queries[i]
			}
		}
	}
	return nil
}

func terraformSecretBlocks(file *model.FileMetadata, queryID string) []*hclsyntax.Block {
	if file.Kind != model.KindTerraform || filepath.Ext(file.FilePath) != ".tf" ||
		engine.ShouldSkipVulnerability(file.Commands, queryID) {
		return nil
	}
	if _, ignored := file.Commands["ignore"]; ignored {
		return nil
	}
	if !strings.Contains(file.OriginalData, terraformSecretKey) && !strings.Contains(file.OriginalData, terraformDefaultAttribute) {
		return nil
	}
	parsed, diags := hclsyntax.ParseConfig([]byte(file.OriginalData), file.FilePath, hcl.InitialPos)
	if diags.HasErrors() {
		return nil
	}
	return parsed.Body.(*hclsyntax.Body).Blocks
}

func collectTerraformSecretDefaults(ctx context.Context, files model.FileMetadatas, queryID string,
) ([]terraformDefault, map[terraformVariable]bool, error) {
	var defaults []terraformDefault
	used := make(map[terraformVariable]bool)
	for i := range files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		file := &files[i]
		directory := filepath.Dir(file.FilePath)
		for _, block := range terraformSecretBlocks(file, queryID) {
			if len(block.Labels) != 1 {
				continue
			}
			switch {
			case block.Type == "provider" && block.Labels[0] == "aws":
				if name := terraformSecretVariable(block.Body.Attributes[terraformSecretKey]); name != "" {
					used[terraformVariable{directory, name}] = true
				}
			case block.Type == "variable":
				if value, source, ok := terraformLiteralDefault(block.Body.Attributes[terraformDefaultAttribute]); ok {
					defaults = append(defaults, terraformDefault{
						variable: terraformVariable{directory, block.Labels[0]},
						file:     file,
						source:   source,
						value:    value,
					})
				}
			}
		}
	}
	return defaults, used, nil
}

// Inspect defaults after the regular secret queries so a literal already
// reported and masked at its definition does not get a duplicate finding.
func (c *Inspector) inspectTerraformSecretDefaults(ctx context.Context, basePaths []string, files model.FileMetadatas) error {
	defaults, used, err := collectTerraformSecretDefaults(ctx, files, c.terraformSecretQuery.ID)
	if err != nil {
		return err
	}
	type location struct {
		path string
		line int
	}
	maskedLines := make(map[location]string)
	for _, secret := range c.SecretTracker {
		maskedLines[location{secret.ResolvedFilePath, secret.Line}] = secret.MaskedContent
	}
	for _, candidate := range defaults {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !used[candidate.variable] || candidate.file.LinesOriginalData == nil ||
			!c.matchesTerraformSecret(candidate.value) {
			continue
		}
		literal := candidate.file.OriginalData[candidate.source.Start.Byte:candidate.source.End.Byte]
		line := candidate.source.Start.Line
		if masked, ok := maskedLines[location{candidate.file.FilePath, line}]; ok &&
			!strings.Contains(masked, literal) && !strings.Contains(masked, candidate.value) {
			continue
		}
		lines := *candidate.file.LinesOriginalData
		if line > len(lines) {
			continue
		}
		// Mask the exact source literal, even if a trailing comment contains
		// another assignment on this line.
		query := *c.terraformSecretQuery
		query.RegexStr = regexp.QuoteMeta(literal)
		query.SpecialMask = ""
		c.addVulnerability(basePaths, candidate.file, &query, line-1, lines[line-1])
	}
	return nil
}

func terraformSecretVariable(attribute *hclsyntax.Attribute) string {
	if attribute == nil {
		return ""
	}
	traversal, diags := hcl.AbsTraversalForExpr(attribute.Expr)
	if diags.HasErrors() || len(traversal) != 2 || traversal.RootName() != "var" {
		return ""
	}
	if name, ok := traversal[1].(hcl.TraverseAttr); ok {
		return name.Name
	}
	return ""
}

func terraformLiteralDefault(attribute *hclsyntax.Attribute) (string, hcl.Range, bool) {
	if attribute == nil {
		return "", hcl.Range{}, false
	}
	expr, ok := attribute.Expr.(*hclsyntax.TemplateExpr)
	if !ok || !expr.IsStringLiteral() {
		return "", hcl.Range{}, false
	}
	source := expr.Range()
	if source.Start.Line != source.End.Line {
		return "", hcl.Range{}, false
	}
	value, _ := expr.Value(nil)
	return value.AsString(), source, true
}

func (c *Inspector) matchesTerraformSecret(value string) bool {
	query := c.terraformSecretQuery
	// Use the existing secret matcher and entropy checks in the context
	// established by the Terraform provider reference.
	matched, groups := c.isSecret(terraformSecretKey+" = "+strconv.Quote(value), query)
	if !matched {
		return false
	}
	if len(query.Entropies) == 0 {
		return true
	}
	for _, entropy := range query.Entropies {
		if entropy.Group >= len(groups[0]) {
			return false
		}
		if accepted, _ := CheckEntropyInterval(entropy, groups[0][entropy.Group]); accepted {
			return true
		}
	}
	return false
}
