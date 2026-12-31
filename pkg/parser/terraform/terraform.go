package terraform

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	ctyjson "github.com/zclconf/go-cty/cty/json"

	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/Checkmarx/kics/v2/pkg/parser/terraform/comment"
	"github.com/Checkmarx/kics/v2/pkg/parser/terraform/converter"
	"github.com/Checkmarx/kics/v2/pkg/parser/utils"
	masterUtils "github.com/Checkmarx/kics/v2/pkg/utils"
)

// RetriesDefaultValue is default number of times a parser will retry to execute
const RetriesDefaultValue = 50

// Converter returns content json, error line, error
type Converter func(file *hcl.File, inputVariables converter.VariableMap) (model.Document, error)

// Parser struct that contains the function to parse file and the number of retries if something goes wrong
type Parser struct {
	convertFunc          Converter
	numOfRetries         int
	terraformVarsPath    string
	scanSourcePaths      []string
	strictSourceResolver bool
}

// NewDefault initializes a parser with Parser default values
func NewDefault() *Parser {
	return &Parser{
		numOfRetries: RetriesDefaultValue,
		convertFunc:  converter.DefaultConverted,
	}
}

// NewDefaultWithVarsPath initializes a parser with the default values using a variables path
func NewDefaultWithVarsPath(terraformVarsPath string, scanSourcePaths []string, secureResolver bool) *Parser {
	parser := NewDefault()
	parser.terraformVarsPath = terraformVarsPath
	parser.scanSourcePaths = scanSourcePaths
	parser.strictSourceResolver = secureResolver
	return parser
}

// Resolve - replace or modifies in-memory content before parsing
func (p *Parser) Resolve(fileContent []byte, filename string, _ bool, _ int) ([]byte, error) {
	// handle panic during resolve process
	defer func() {
		if r := recover(); r != nil {
			errMessage := "Recovered from panic during resolve of file " + filename
			masterUtils.HandlePanic(r, errMessage)
		}
	}()
	getInputVariables(filepath.Dir(filename), string(fileContent), p.terraformVarsPath, p.scanSourcePaths, p.strictSourceResolver)
	getDataSourcePolicy(filepath.Dir(filename))
	return fileContent, nil
}

func processContent(elements model.Document, content, path string, validBases []string, strictSourceResolution bool) {
	var certInfo map[string]interface{}
	if content != "" {
		certInfo = utils.AddCertificateInfo(path, content, validBases, strictSourceResolution)
		if certInfo != nil {
			elements["certificate_body"] = certInfo
		}
	}
}

func processElements(elements model.Document, path string, validBases []string, strictSourceResolution bool) {
	for k, v3 := range elements { // resource elements
		if k != "certificate_body" {
			continue
		}
		switch value := v3.(type) {
		case string:
			content := utils.CheckCertificate(value)
			processContent(elements, content, path, validBases, strictSourceResolution)
		case ctyjson.SimpleJSONValue:
			content := utils.CheckCertificate(value.AsString())
			processContent(elements, content, path, validBases, strictSourceResolution)
		}
	}
}

func processResourcesElements(resourcesElements model.Document, path string, validBases []string, strictSourceResolution bool) error {
	for _, v2 := range resourcesElements {
		switch t := v2.(type) {
		case []interface{}:
			return errors.New("failed to process resources")
		case interface{}:
			if elements, ok := t.(model.Document); ok {
				processElements(elements, path, validBases, strictSourceResolution)
			}
		}
	}
	return nil
}

func processResources(doc model.Document, path string, validBases []string, strictSourceResolution bool) error {
	var resourcesElements model.Document

	defer func() {
		if r := recover(); r != nil {
			errMessage := "Recovered from panic during process of resources in file " + path
			masterUtils.HandlePanic(r, errMessage)
		}
	}()

	for _, resources := range doc {
		switch t := resources.(type) {
		case []interface{}: // support the case of nameless resources - where we get a list of resources
			for _, value := range t {
				resourcesElements = value.(model.Document)
				err := processResourcesElements(resourcesElements, path, validBases, strictSourceResolution)
				if err != nil {
					return err
				}
			}

		case interface{}:
			resourcesElements = t.(model.Document)
			err := processResourcesElements(resourcesElements, path, validBases, strictSourceResolution)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func addExtraInfo(json []model.Document, path string, validBases []string, strictSourceResolution bool) ([]model.Document, error) {
	// handle panic during resource processing
	defer func() {
		if r := recover(); r != nil {
			errMessage := "Recovered from panic during resource processing for file " + path
			masterUtils.HandlePanic(r, errMessage)
		}
	}()
	for _, documents := range json { // iterate over documents
		if resources, ok := documents["resource"].(model.Document); ok {
			err := processResources(resources, path, validBases, strictSourceResolution)
			if err != nil {
				return []model.Document{}, err
			}
		}
	}

	return json, nil
}

func parseFile(filename string, shouldReplaceDataSource bool) (*hcl.File, error) {
	file, err := os.ReadFile(filepath.Clean(filename))
	if err != nil {
		return nil, err
	}
	if shouldReplaceDataSource {
		replaceDataIdentifiers := regexp.MustCompile(`(data\.[A-Za-z0-9._-]+)`)
		file = []byte(replaceDataIdentifiers.ReplaceAllString(string(file), "\"$1\""))
	}
	parsedFile, _ := hclsyntax.ParseConfig(file, filename, hcl.Pos{Line: 1, Column: 1})

	return parsedFile, nil
}

// Parse execute parser for the content in a file
func (p *Parser) Parse(path string, content []byte) ([]model.Document, []int, error) {
	file, diagnostics := hclsyntax.ParseConfig(content, filepath.Base(path), hcl.Pos{Byte: 0, Line: 1, Column: 1})
	defer func() {
		if r := recover(); r != nil {
			errMessage := "Recovered from panic during parsing of file " + path
			masterUtils.HandlePanic(r, errMessage)
		}
	}()
	if diagnostics != nil && diagnostics.HasErrors() && len(diagnostics.Errs()) > 0 {
		err := diagnostics.Errs()[0]
		return nil, []int{}, err
	}

	ignore, err := comment.ParseComments(content, path)
	if err != nil {
		log.Err(err).Msg("failed to parse comments")
	}

	linesToIgnore := comment.GetIgnoreLines(ignore, file.Body.(*hclsyntax.Body))

	fc, parseErr := p.convertFunc(file, inputVariableMap)
	json, err := addExtraInfo([]model.Document{fc}, path, p.scanSourcePaths, p.strictSourceResolver)
	if err != nil {
		return json, []int{}, errors.Wrap(err, "failed terraform parse")
	}

	return json, linesToIgnore, errors.Wrap(parseErr, "failed terraform parse")
}

// ParseQueryIgnoreLines returns the lines to ignore per query ID from Terraform
// disable-block and disable-line comments.
func (p *Parser) ParseQueryIgnoreLines(path string, content []byte) (map[string][]int, error) {
	file, diagnostics := hclsyntax.ParseConfig(content, filepath.Base(path), hcl.Pos{Byte: 0, Line: 1, Column: 1})
	if diagnostics != nil && diagnostics.HasErrors() && len(diagnostics.Errs()) > 0 {
		return nil, diagnostics.Errs()[0]
	}

	ignore, err := comment.ParseComments(content, path)
	if err != nil {
		return nil, err
	}

	body, ok := file.Body.(*hclsyntax.Body)
	if !ok {
		return map[string][]int{}, nil
	}
	return comment.GetQueryIgnoreLines(ignore, body), nil
}

// SupportedExtensions returns Terraform extensions
func (p *Parser) SupportedExtensions() []string {
	return []string{".tf", ".tfvars"}
}

// SupportedTypes returns types supported by this parser, which are terraform
func (p *Parser) SupportedTypes() map[string]bool {
	return map[string]bool{"terraform": true}
}

// GetKind returns Terraform kind parser
func (p *Parser) GetKind() model.FileKind {
	return model.KindTerraform
}

// GetCommentToken return the comment token of Terraform - #
func (p *Parser) GetCommentToken() string {
	return "#"
}

// StringifyContent converts original content into string formatted version
func (p *Parser) StringifyContent(content []byte) (string, error) {
	return string(content), nil
}

// GetResolvedFiles returns the files that are resolved
func (p *Parser) GetResolvedFiles() map[string]model.ResolvedFile {
	return make(map[string]model.ResolvedFile)
}
