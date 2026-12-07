package docker

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Checkmarx/kics/v2/pkg/detector"
	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/rs/zerolog"
)

// DetectKindLine defines a kindDetectLine type
type DetectKindLine struct {
}

const (
	undetectedVulnerabilityLine = -1
)

var (
	nameRegexDockerFileML = regexp.MustCompile(`.+\s+\\$`)
	commentRegex          = regexp.MustCompile(`^\s*#.*`)
)

// DetectLine searches vulnerability line in docker files
func (d DetectKindLine) DetectLine(file *model.FileMetadata, searchKey string,
	outputLines int, logwithfields *zerolog.Logger) model.VulnerabilityLines {
	det := &detector.DefaultDetectLineResponse{
		CurrentLine:     0,
		IsBreak:         false,
		FoundAtLeastOne: false,
		ResolvedFile:    file.FilePath,
		ResolvedFiles:   make(map[string]model.ResolvedFileSplit),
	}

	searchKey, startLine := extractLineHint(searchKey)
	if startLine > 0 {
		det.CurrentLine = startLine
	}

	var extractedString [][]string
	extractedString = detector.GetBracketValues(searchKey, extractedString, "")
	sKey := searchKey
	for idx, str := range extractedString {
		sKey = strings.ReplaceAll(sKey, str[0], `{{`+strconv.Itoa(idx)+`}}`)
	}

	extractedString[0][1], _, _ = strings.Cut(extractedString[0][1], "(")

	unchangedText := make([]string, len(*file.LinesOriginalData))
	copy(unchangedText, *file.LinesOriginalData)

	// workingText is a private copy for prepareDockerFileLines to mutate. It must not alias
	// file.LinesOriginalDatas since that slice is shared by every query scanning this file, and
	// concurrent queries call DetectLine for the same file in parallel, so mutating it in
	// place races across goroutines.
	workingText := make([]string, len(*file.LinesOriginalData))
	copy(workingText, *file.LinesOriginalData)

	preparedText := prepareDockerFileLines(workingText)
	// search keys built from parsed values hold ARG and ENV references already resolved, which do not
	// appear verbatim in the file, so the instructions are also matched against their resolved text
	resolvedText := resolveDockerFileLines(file.Document, preparedText)

	for _, key := range strings.Split(sKey, ".") {
		substr1, substr2 := detector.GenerateSubstrings(key, extractedString)

		// an instruction that is exactly the searched one wins over a line that only contains it,
		// such as a resolved value also written inside an earlier instruction
		if line, found := exactInstructionLine(substr1, substr2, det.CurrentLine, preparedText, resolvedText); found {
			det.CurrentLine, det.IsBreak, det.FoundAtLeastOne = line, false, true
			continue
		}

		det, _ = det.DetectCurrentLine(substr1, substr2, 0, preparedText)

		if det.IsBreak {
			det, _ = det.DetectCurrentLine(substr1, substr2, 0, resolvedText)
		}

		if det.IsBreak {
			break
		}
	}

	if det.FoundAtLeastOne {
		return model.VulnerabilityLines{
			Line:         det.CurrentLine + 1,
			VulnLines:    detector.GetAdjacentVulnLines(det.CurrentLine, outputLines, unchangedText),
			ResolvedFile: file.FilePath,
		}
	}

	logwithfields.Warn().Msgf("Failed to detect Docker line, query response %s", sKey)

	return model.VulnerabilityLines{
		Line:         undetectedVulnerabilityLine,
		VulnLines:    &[]model.CodeLine{},
		ResolvedFile: file.FilePath,
	}
}

// exactInstructionLine returns the first line, from start on, whose instruction is exactly the keyword and value of
// the search key part, looking at each text in order so the file as written wins over its resolved form
func exactInstructionLine(substr1, substr2 string, start int, texts ...[]string) (int, bool) {
	want := strings.TrimSpace(substr1 + " " + substr2)
	if substr1 == "" || start < 0 {
		return 0, false
	}

	for _, text := range texts {
		for idx := start; idx < len(text); idx++ {
			if strings.TrimSpace(text[idx]) == want {
				return idx, true
			}
		}
	}

	return 0, false
}

func extractLineHint(value string) (trimmedValue string, endLine int) {
	idx := strings.LastIndex(value, "^")
	if n, err := strconv.Atoi(value[idx+len("^"):]); err == nil {
		return value[:idx], n
	}
	return value, 0
}

func prepareDockerFileLines(text []string) []string {
	for idx, key := range text {
		if !commentRegex.MatchString(key) {
			text[idx] = multiLineSpliter(text, key, idx)
		}
	}
	return text
}

func multiLineSpliter(textSplit []string, key string, idx int) string {
	if nameRegexDockerFileML.MatchString(key) {
		i := idx + 1
		if i >= len(textSplit) {
			return textSplit[idx]
		}
		for textSplit[i] == "" {
			i++
			if i >= len(textSplit) {
				return textSplit[idx]
			}
		}
		if commentRegex.MatchString(textSplit[i]) {
			textSplit[i] += " \\"
		}
		textSplit[idx] = textSplit[idx][:len(textSplit[idx])-1] + textSplit[i]
		textSplit[i] = ""
		textSplit[idx] = multiLineSpliter(textSplit, textSplit[idx], idx)
	}
	return textSplit[idx]
}

// resolveDockerFileLines returns a copy of the prepared lines where the line of each instruction is replaced by its
// keyword followed by the values the parser resolved, keeping line indexes aligned with the original file
func resolveDockerFileLines(document model.Document, preparedText []string) []string {
	resolved := make([]string, len(preparedText))
	copy(resolved, preparedText)

	stages, ok := document["command"].(map[string]interface{})
	if !ok {
		return resolved
	}

	for _, stage := range stages {
		commands, ok := stage.([]interface{})
		if !ok {
			continue
		}
		for _, command := range commands {
			if idx, line, ok := resolvedInstruction(command); ok && idx >= 0 && idx < len(resolved) {
				resolved[idx] = line
			}
		}
	}

	return resolved
}

// resolvedInstruction builds the resolved text of a parsed instruction and the index of the line it starts at
func resolvedInstruction(command interface{}) (idx int, line string, ok bool) {
	cmd, ok := command.(map[string]interface{})
	if !ok {
		return 0, "", false
	}

	startLine, ok := cmd["_kics_line"].(float64)
	if !ok {
		return 0, "", false
	}

	original, _ := cmd["Original"].(string)
	keyword := strings.Fields(original)
	values, _ := cmd["Value"].([]interface{})
	if len(keyword) == 0 || len(values) == 0 {
		return 0, "", false
	}

	parts := make([]string, 0, len(values)+1)
	parts = append(parts, keyword[0])
	for _, value := range values {
		if str, isString := value.(string); isString {
			parts = append(parts, str)
		}
	}

	return int(startLine) - 1, strings.Join(parts, " "), true
}

// GetLineBySearchLine returns the line of the instruction a search line points to. Docker search lines are built as
// command.<stage>.<instruction index>, and each parsed instruction keeps the line it starts at
func GetLineBySearchLine(document model.Document, searchLine []string) (int, bool) {
	const searchLineParts = 3
	if len(searchLine) != searchLineParts || searchLine[0] != "command" {
		return 0, false
	}

	stages, ok := document["command"].(map[string]interface{})
	if !ok {
		return 0, false
	}

	commands, ok := stages[searchLine[1]].([]interface{})
	if !ok {
		return 0, false
	}

	idx, err := strconv.Atoi(searchLine[2])
	if err != nil || idx < 0 || idx >= len(commands) {
		return 0, false
	}

	command, ok := commands[idx].(map[string]interface{})
	if !ok {
		return 0, false
	}

	line, ok := command["_kics_line"].(float64)
	if !ok {
		return 0, false
	}

	return int(line), true
}
