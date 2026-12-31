package comment

import (
	"sort"
	"strings"

	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// comment is a comment token
type comment hclsyntax.Token

// position returns the position of the comment
func (c *comment) position() hcl.Pos {
	return hcl.Pos{Line: c.Range.End.Line + 1, Column: c.Range.End.Column, Byte: c.Range.End.Byte}
}

// value returns the value of a comment
func (c *comment) value() (value model.CommentCommand) {
	comment := strings.ToLower(string(c.Bytes))
	// check if we are working with kics command
	if model.KICSCommentRgxp.MatchString(comment) {
		comment = model.KICSCommentRgxp.ReplaceAllString(comment, "")
		comment = strings.Trim(comment, "\n")
		commands := strings.Split(strings.Trim(comment, "\r"), " ")
		value = model.ProcessCommands(commands)
		return
	}
	return model.CommentCommand(comment)
}

// queryIgnore returns a query-scoped ignore directive and its query IDs.
func (c *comment) queryIgnore() (model.CommentCommand, []string, bool) {
	parts := strings.SplitN(string(c.value()), "=", 2)
	if len(parts) != 2 {
		return "", nil, false
	}

	directive := model.CommentCommand(parts[0])
	if directive != model.DisableBlock && directive != model.DisableLine {
		return "", nil, false
	}

	queryIDs := make([]string, 0)
	seen := make(map[string]struct{})
	for _, queryID := range strings.Split(parts[1], ",") {
		queryID = strings.ToLower(strings.TrimSpace(queryID))
		if queryID == "" {
			continue
		}
		if _, ok := seen[queryID]; ok {
			continue
		}
		seen[queryID] = struct{}{}
		queryIDs = append(queryIDs, queryID)
	}
	if len(queryIDs) == 0 {
		return "", nil, false
	}

	return directive, queryIDs, true
}

// Ignore is a map of commands to ignore
type Ignore map[model.CommentCommand][]hcl.Pos

// Build builds the Ignore map
func (i *Ignore) build(ignoreLine, ignoreBlock, ignoreComment []hcl.Pos) {
	ignoreStruct := map[model.CommentCommand][]hcl.Pos{
		model.IgnoreLine:    ignoreLine,
		model.IgnoreBlock:   ignoreBlock,
		model.IgnoreComment: ignoreComment,
	}

	*i = ignoreStruct
}

// ///////////////////////////
//     LINES TO IGNORE      //
// ///////////////////////////

// GetIgnoreLines returns the lines to ignore from a comment
func GetIgnoreLines(ignore Ignore, body *hclsyntax.Body) (lines []int) {
	lines = make([]int, 0)
	for _, position := range ignore[model.IgnoreBlock] {
		lines = append(lines, checkBlock(body, position)...)
	}
	lines = append(lines, getLinesFromPos(ignore[model.IgnoreLine])...)
	lines = append(lines, getLinesFromPos(ignore[model.IgnoreComment])...)
	return
}

// GetQueryIgnoreLines returns the lines to ignore per query ID from disable-block
// and disable-line comments.
func GetQueryIgnoreLines(ignore Ignore, body *hclsyntax.Body) map[string][]int {
	queryLines := make(map[string][]int)
	blockPrefix := string(model.DisableBlock) + "="
	linePrefix := string(model.DisableLine) + "="

	for command, positions := range ignore {
		directive := string(command)
		var (
			queryID string
			lines   []int
		)
		switch {
		case strings.HasPrefix(directive, blockPrefix):
			queryID = strings.TrimPrefix(directive, blockPrefix)
			for _, position := range positions {
				lines = append(lines, checkBlock(body, position)...)
			}
		case strings.HasPrefix(directive, linePrefix):
			queryID = strings.TrimPrefix(directive, linePrefix)
			lines = getLinesFromPos(positions)
		default:
			continue
		}

		queryID = strings.ToLower(strings.TrimSpace(queryID))
		if queryID == "" || len(lines) == 0 {
			continue
		}
		queryLines[queryID] = append(queryLines[queryID], lines...)
	}

	for queryID, lines := range queryLines {
		lines = model.RemoveDuplicates(lines)
		sort.Ints(lines)
		queryLines[queryID] = lines
	}
	return queryLines
}

// getLinesFromPos will return a list of lines from a list of positions
func getLinesFromPos(positions []hcl.Pos) (lines []int) {
	lines = make([]int, 0)
	for _, position := range positions {
		lines = append(lines, position.Line)
	}
	return
}

// checkBlock checks if the position is inside a block and returns the lines to ignore
func checkBlock(body *hclsyntax.Body, position hcl.Pos) (lines []int) {
	lines = make([]int, 0)
	blocks := body.BlocksAtPos(position)

	for _, block := range blocks {
		lines = append(lines, getLinesFromBlock(block, position)...)
	}
	return
}

// getLinesFromBlock returns the lines to ignore from a block
func getLinesFromBlock(block *hcl.Block, position hcl.Pos) (lines []int) {
	lines = make([]int, 0)
	if checkBlockRange(block, position) {
		rangeBlock := block.Body.(*hclsyntax.Body).Range()
		lines = append(lines, model.Range(rangeBlock.Start.Line, rangeBlock.End.Line)...)
	} else {
		// check in attributes
		attribute := block.Body.(*hclsyntax.Body).AttributeAtPos(position)
		lines = append(lines, getLinesFromAttr(attribute)...)
	}
	return
}

// getLinesFromAttr returns the lines to ignore from an attribute
func getLinesFromAttr(atr *hcl.Attribute) (lines []int) {
	lines = make([]int, 0)
	if atr == nil {
		return
	}

	lines = append(lines, model.Range(atr.Range.Start.Line, atr.Range.End.Line)...)
	return
}

// checkBlockRange checks if the position is inside a block
func checkBlockRange(block *hcl.Block, position hcl.Pos) bool {
	return block.TypeRange.End == position
}

// ///////////////////////////
//     COMMENT PARSER       //
// ///////////////////////////

// ParseComments parses the comments and returns the kics commands
func ParseComments(src []byte, filename string) (Ignore, error) {
	comments, diags := hclsyntax.LexConfig(src, filename, hcl.Pos{Line: 0, Column: 0})
	if diags != nil && diags.HasErrors() {
		return Ignore{}, diags.Errs()[0]
	}

	ig := processTokens(comments)

	return ig, nil
}

// processTokens goes over the tokens and returns the kics commands
func processTokens(tokens hclsyntax.Tokens) (ig Ignore) {
	ignoreLines := make([]hcl.Pos, 0)
	ignoreBlocks := make([]hcl.Pos, 0)
	ignoreComments := make([]hcl.Pos, 0)
	queryIgnores := make(map[model.CommentCommand][]hcl.Pos)
	for i := range tokens {
		// token is not a comment
		if tokens[i].Type != hclsyntax.TokenComment || i+1 >= len(tokens) {
			continue
		}
		// case: CONFIGURATION = X # comment
		if i > 0 && tokens[i-1].Range.Start.Line == tokens[i].Range.Start.Line {
			continue
		}
		if directive, queryIDs, ok := ((*comment)(&tokens[i])).queryIgnore(); ok {
			nextIndex := nextMeaningfulToken(tokens, i)
			if nextIndex == -1 {
				continue
			}
			commentPosition := (*comment)(&tokens[i]).position()
			targetPosition := (*comment)(&tokens[nextIndex]).position()
			for _, queryID := range queryIDs {
				key := model.CommentCommand(string(directive) + "=" + queryID)
				queryIgnores[key] = append(queryIgnores[key],
					hcl.Pos{Line: commentPosition.Line - 1}, targetPosition)
			}
			continue
		}
		ignoreLines, ignoreBlocks, ignoreComments = processComment((*comment)(&tokens[i]),
			(*comment)(&tokens[i+1]), ignoreLines, ignoreBlocks, ignoreComments)
	}
	ig = make(map[model.CommentCommand][]hcl.Pos)
	ig.build(ignoreLines, ignoreBlocks, ignoreComments)
	for command, positions := range queryIgnores {
		ig[command] = positions
	}
	return ig
}

// nextMeaningfulToken returns the index of the first token after i that can
// start a block or attribute, skipping comments and newlines.
func nextMeaningfulToken(tokens hclsyntax.Tokens, i int) int {
	for j := i + 1; j < len(tokens); j++ {
		switch tokens[j].Type {
		case hclsyntax.TokenComment, hclsyntax.TokenNewline, hclsyntax.TokenEOF:
			continue
		default:
			return j
		}
	}
	return -1
}

// processComment analyzes the comment to determine which type of kics command the comment is
func processComment(comment *comment, tokenToIgnore *comment,
	ignoreLine, ignoreBlock, ignoreComments []hcl.Pos) (ignoreLineR, ignoreBlockR, ignoreCommentsR []hcl.Pos) {
	ignoreLineR = ignoreLine
	ignoreBlockR = ignoreBlock
	ignoreCommentsR = ignoreComments

	switch comment.value() {
	case model.IgnoreLine:
		// comment is of type kics ignore-line
		ignoreLineR = append(ignoreLineR, tokenToIgnore.position(), hcl.Pos{Line: comment.position().Line - 1})
	case model.IgnoreBlock:
		// comment is of type kics ignore-block
		ignoreBlockR = append(ignoreBlockR, tokenToIgnore.position(), hcl.Pos{Line: comment.position().Line - 1})
	default:
		// comment is not of type kics ignore
		ignoreCommentsR = append(ignoreCommentsR, hcl.Pos{Line: comment.position().Line - 1})
		return
	}

	return
}
