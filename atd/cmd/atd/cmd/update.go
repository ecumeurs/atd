package cmd
// @spec-link [[service_atd_update]]

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an ATD atom file's frontmatter or body sections",
	Long: `Update an ATD atom file: its frontmatter, a whole section, or exact passages.

Change part of an atom (a sentence, a clause, a list item) in one call:

  atd update -f docs/rule_x.atom.md --replace 'within 15 minutes' --with 'within 30 minutes'

  atd update -f docs/rule_x.atom.md --edit - <<'EOF'
  @@@ old
  The session expires after 15 minutes.
  @@@ new
  The session expires after 30 minutes of inactivity.
  @@@ old
  - a 401 is returned
  @@@ new
  - a 401 with code ` + "`session_expired`" + ` is returned
  EOF

--replace/--with may be repeated (the first --replace goes with the first
--with). In an --edit script (a file, or - for stdin) the text between the
markers is taken as it is: quotes, backticks, $, line breaks and lines that
start with ## need no escaping, so a quoted heredoc is the safe way to pass
anything awkward. '@@@ old all' replaces every occurrence.

Each passage must occur exactly once in the atom's body. If one is missing or
occurs twice, nothing is written, the exit status is 1, and the message shows
the closest text with its line numbers. Everything outside the replaced
passages stays byte for byte the same. The output shows the lines that changed.

Replace a whole section with --intent, --logic, --interface or --expectation
(use '-' to read the text from stdin); set frontmatter keys with --set.
STABLE BUSINESS atoms need --force for any change.

--spec-link <id> <file>:<declaration> writes a @spec-link tag on a
declaration (same as 'atd links add').`,
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath, _ := cmd.Flags().GetString("file")
		filterArg, _ := cmd.Flags().GetString("filter")
		intentArg, _ := cmd.Flags().GetString("intent")
		logicArg, _ := cmd.Flags().GetString("logic")
		interfaceArg, _ := cmd.Flags().GetString("interface")
		expectationArg, _ := cmd.Flags().GetString("expectation")
		setFlags, _ := cmd.Flags().GetStringArray("set")
		setArgs, err := splitSetArgs(setFlags)
		if err != nil {
			return err
		}
		specLinkArgs, _ := cmd.Flags().GetStringSlice("spec-link")
		force, _ := cmd.Flags().GetBool("force")

		// Both spellings work: "--spec-link <id> <file>" (the file arrives
		// as a positional argument) and "--spec-link <id>,<file>".
		var specLinkID, specLinkFile string
		switch {
		case len(specLinkArgs) == 2 && len(args) == 0:
			specLinkID, specLinkFile = specLinkArgs[0], specLinkArgs[1]
		case len(specLinkArgs) == 1 && len(args) == 1:
			specLinkID, specLinkFile = specLinkArgs[0], args[0]
		case len(specLinkArgs) > 0:
			return fmt.Errorf("--spec-link takes an atom id and a file: --spec-link <id> <file>[:<declaration|line>]")
		case len(args) > 0:
			return fmt.Errorf("unexpected argument %q", args[0])
		}

		replaceArgs, _ := cmd.Flags().GetStringArray("replace")
		withArgs, _ := cmd.Flags().GetStringArray("with")
		editArg, _ := cmd.Flags().GetString("edit")
		edits, err := collectEdits(replaceArgs, withArgs, editArg)
		if err != nil {
			return err
		}
		var given []string
		for _, f := range []string{"intent", "logic", "interface", "expectation"} {
			if cmd.Flags().Changed(f) {
				given = append(given, "--"+f)
			}
		}
		if len(edits) > 0 {
			if filterArg != "" || filePath == "" {
				return fmt.Errorf("--replace/--with and --edit change one atom: name it with --file")
			}
			if len(given) > 0 {
				return fmt.Errorf("%s replaces a whole section; do not combine it with --replace/--with or --edit in one call", given[0])
			}
			text, err := runEdit(filePath, edits, setArgs, force)
			if err != nil {
				return err
			}
			fmt.Println(text)
			return nil
		}
		for _, f := range given {
			if v, _ := cmd.Flags().GetString(strings.TrimPrefix(f, "--")); v == "" {
				return fmt.Errorf("%s was given an empty text: nothing written (a section cannot be emptied; to change part of it use --replace/--with)", f)
			}
		}

		if filterArg != "" {
			if filePath != "" {
				return fmt.Errorf("cannot use both --file and --filter")
			}
			text, err := runBatchUpdate(filterArg, setArgs, intentArg, logicArg, interfaceArg, expectationArg, specLinkID, specLinkFile, force)
			if err != nil {
				return err
			}
			fmt.Println(text)
			return nil
		}

		text, err := runUpdate(filePath, setArgs, intentArg, logicArg, interfaceArg, expectationArg, specLinkID, specLinkFile, force)
		if err != nil {
			return err
		}
		fmt.Println(text)
		return nil
	},
}

// splitSetArgs cuts each --set value into its fields at the commas that are
// not inside a pair of square brackets. A field that starts with a double
// quote is read as in CSV: it ends at the closing quote, and "" is a quote.
// @spec-link [[service_atd_update]]
func splitSetArgs(values []string) ([]string, error) {
	var fields []string
	for _, value := range values {
		for value != "" {
			var field string
			var err error
			if strings.HasPrefix(value, `"`) {
				field, value, err = cutQuoted(value)
			} else {
				field, value = cutOutsideBrackets(value)
			}
			if err != nil {
				return nil, err
			}
			fields = append(fields, field)
		}
	}
	return fields, nil
}

func cutQuoted(value string) (field, rest string, err error) {
	var b strings.Builder
	for i := 1; i < len(value); i++ {
		switch {
		case value[i] != '"':
			b.WriteByte(value[i])
		case i+1 < len(value) && value[i+1] == '"':
			b.WriteByte('"')
			i++
		case i+1 == len(value):
			return b.String(), "", nil
		case value[i+1] == ',':
			return b.String(), value[i+2:], nil
		default:
			return "", "", fmt.Errorf("--set %s: only a comma may follow the closing quote; nothing written", value)
		}
	}
	return "", "", fmt.Errorf("--set %s: the quote that opens the field is not closed; nothing written", value)
}

// cutOutsideBrackets cuts at the first comma that no "[" and "]" enclose. A
// bracket without its pair encloses nothing, so it can't swallow the fields
// after it.
func cutOutsideBrackets(value string) (field, rest string) {
	var open []int
	pairs := map[int]int{}
	for i := 0; i < len(value); i++ {
		switch {
		case value[i] == '[':
			open = append(open, i)
		case value[i] == ']' && len(open) > 0:
			pairs[open[len(open)-1]] = i
			open = open[:len(open)-1]
		}
	}
	for i := 0; i < len(value); i++ {
		if end, paired := pairs[i]; paired {
			i = end
		} else if value[i] == ',' {
			return value[:i], value[i+1:]
		}
	}
	return value, ""
}

// collectEdits gathers the passages to replace from --replace/--with pairs
// and from an --edit script (a file path, or "-" for stdin).
func collectEdits(replaceArgs, withArgs []string, editArg string) ([]atom.Edit, error) {
	if len(replaceArgs) != len(withArgs) {
		return nil, fmt.Errorf("--replace and --with go in pairs: got %d --replace and %d --with", len(replaceArgs), len(withArgs))
	}
	var edits []atom.Edit
	for i := range replaceArgs {
		edits = append(edits, atom.Edit{Old: replaceArgs[i], New: withArgs[i]})
	}
	if editArg != "" {
		var script []byte
		var err error
		if editArg == "-" {
			script, err = io.ReadAll(os.Stdin)
		} else {
			script, err = os.ReadFile(editArg)
		}
		if err != nil {
			return nil, fmt.Errorf("cannot read the edit script: %v", err)
		}
		more, err := atom.ParseEditScript(string(script))
		if err != nil {
			return nil, err
		}
		edits = append(edits, more...)
	}
	return edits, nil
}

// runEdit replaces exact passages in one atom and, when --set is given
// too, applies the frontmatter change after them. Either both happen or
// the file is left as it was.
//
// @spec-link [[service_atd_update_passages]]
func runEdit(filePath string, edits []atom.Edit, setArgs []string, force bool) (string, error) {
	original, readErr := os.ReadFile(filePath)
	text, err := atom.EditFile(filePath, edits, force)
	if err != nil {
		return "", err
	}
	if len(setArgs) == 0 {
		return text, nil
	}
	setText, err := atom.Update(atom.UpdateOptions{FilePath: filePath, SetArgs: setArgs, Force: force})
	if err != nil {
		if readErr == nil {
			os.WriteFile(filePath, original, 0644)
		}
		return "", fmt.Errorf("%v (the passages were not replaced either)", err)
	}
	return text + "\n" + setText, nil
}

// force is variadic so existing callers that don't yet pass an explicit
// confirmation flag keep compiling and default to no-force (guard enforced).
func runBatchUpdate(filter string, setArgs []string, intentArg, logicArg, interfaceArg, expectationArg, specLinkID, specLinkFile string, force ...bool) (string, error) {
	filters := make(map[string]string)
	for _, part := range strings.Split(filter, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			filters[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	if len(filters) == 0 {
		return "", fmt.Errorf("invalid filter format, expected key=value,key2=value2")
	}

	docsDir := config.DocsDir()
	yamlRegex := regexp.MustCompile(`(?s)^---[\r\n]+(.*?)[\r\n]+---`)
	var targetFiles []string

	err := filepath.Walk(docsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(info.Name(), ".atom.md") {
			return nil
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		yamlMatch := yamlRegex.FindStringSubmatch(string(content))
		if len(yamlMatch) > 1 {
			frontmatter := yamlMatch[1]
			matchesAll := true
			for k, v := range filters {
				fieldRegex := regexp.MustCompile(fmt.Sprintf(`(?m)^%s:\s*\[?(.*?)\]?$`, regexp.QuoteMeta(k)))
				fieldMatch := fieldRegex.FindStringSubmatch(frontmatter)
				if len(fieldMatch) > 1 {
					if strings.ToLower(strings.TrimSpace(fieldMatch[1])) != strings.ToLower(v) {
						matchesAll = false
						break
					}
				} else {
					matchesAll = false
					break
				}
			}
			if matchesAll {
				targetFiles = append(targetFiles, path)
			}
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("error finding matching files: %v", err)
	}

	if len(targetFiles) == 0 {
		return "No atoms matched the given filter.", nil
	}

	var results []string
	successCount := 0
	errorCount := 0

	for _, file := range targetFiles {
		res, err := runUpdate(file, setArgs, intentArg, logicArg, interfaceArg, expectationArg, specLinkID, specLinkFile, force...)
		if err != nil {
			results = append(results, fmt.Sprintf("Error updating %s: %v", file, err))
			errorCount++
		} else {
			results = append(results, res)
			successCount++
		}
	}

	summary := fmt.Sprintf("\nBatch complete: %d updated, %d errors out of %d matching atoms.", successCount, errorCount, len(targetFiles))
	return strings.Join(results, "\n") + summary, nil
}

// force is variadic so existing callers that don't yet pass an explicit
// confirmation flag keep compiling and default to no-force (guard enforced).
func runUpdate(filePath string, setArgs []string, intentArg, logicArg, interfaceArg, expectationArg, specLinkID, specLinkFile string, force ...bool) (string, error) {
	forceFlag := false
	if len(force) > 0 {
		forceFlag = force[0]
	}
	// A tag is written by the same code as "atd links add": on a
	// declaration, in the file's comment syntax, for an atom that exists.
	linkMsg := ""
	if specLinkID != "" && specLinkFile != "" {
		msg, err := runLinkAdd(specLinkID, specLinkFile, "spec")
		if err != nil {
			return "", err
		}
		if filePath == "" {
			return msg, nil
		}
		linkMsg = msg + "\n"
	}
	opts := atom.UpdateOptions{
		FilePath:    filePath,
		SetArgs:     setArgs,
		Intent:      intentArg,
		Logic:       logicArg,
		Interface:   interfaceArg,
		Expectation: expectationArg,
		Force:       forceFlag,
	}
	res, err := atom.Update(opts)
	if err != nil {
		return "", err
	}
	return linkMsg + res, nil
}

func init() {
	quiet(updateCmd)
	rootCmd.AddCommand(updateCmd)
	updateCmd.Flags().StringP("file", "f", "", "Path to the ATD file")
	updateCmd.Flags().String("filter", "", "Filter atoms to update instead of a single file (e.g. 'status=DRAFT,type=RULE')")
	updateCmd.Flags().String("intent", "", "New content for ## INTENT section (use '-' for stdin)")
	updateCmd.Flags().String("logic", "", "New content for ## THE RULE / LOGIC section (use '-' for stdin)")
	updateCmd.Flags().String("interface", "", "New content for ## TECHNICAL INTERFACE section (use '-' for stdin)")
	updateCmd.Flags().String("expectation", "", "New content for ## EXPECTATION section (use '-' for stdin)")
	updateCmd.Flags().StringArray("set", nil, "Set frontmatter key=value; several separated by commas, a comma inside [ ] belonging to the value (repeatable)")
	updateCmd.Flags().StringSlice("spec-link", []string{}, "Tag a declaration with an atom: --spec-link <id> <file>[:<declaration|line>] (same as 'atd links add')")
	updateCmd.Flags().StringArray("replace", nil, "Exact passage to replace in the atom's body; pair each with a --with (repeatable)")
	updateCmd.Flags().StringArray("with", nil, "Replacement for the --replace before it (repeatable)")
	updateCmd.Flags().String("edit", "", "Edit script of '@@@ old' / '@@@ new' blocks: a file, or - for stdin")
	updateCmd.Flags().Bool("force", false, "Override the STABLE+BUSINESS governance guard and confirm the modification")
}
