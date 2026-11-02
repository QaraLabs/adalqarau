package apperror_test

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const frontendDir = "../../../../frontend"

// declaredReasons reads the Reason constants from the source, so a new constant
// joins the catalog check without anyone having to list it.
func declaredReasons(t *testing.T) []string {
	t.Helper()
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "error.go", nil, 0)
	require.NoError(t, err)

	var reasons []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		typeName, isIdent := spec.Type.(*ast.Ident)
		if !isIdent || typeName.Name != "Reason" {
			return true
		}
		for _, value := range spec.Values {
			literal, isLiteral := value.(*ast.BasicLit)
			require.True(t, isLiteral, "Reason constants must be string literals")
			reasons = append(reasons, constant.StringVal(constant.MakeFromLiteral(literal.Value, literal.Kind, 0)))
		}
		return true
	})
	require.NotEmpty(t, reasons)
	return reasons
}

func TestEveryReasonHasALocalizedMessage(t *testing.T) {
	t.Parallel()

	reasons := declaredReasons(t)
	for _, locale := range []string{"ru", "kk", "en"} {
		t.Run(locale, func(t *testing.T) {
			t.Parallel()

			content, err := os.ReadFile(filepath.Join(frontendDir, "messages", locale+".json"))
			require.NoError(t, err)
			var messages map[string]any
			require.NoError(t, json.Unmarshal(content, &messages))

			for _, reason := range reasons {
				text, _ := messages["error_reason_"+reason].(string)
				assert.NotEmptyf(t, text, "%s.json has no message for reason %q", locale, reason)
			}
		})
	}
}

func TestEveryReasonIsMappedByTheFrontend(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile(filepath.Join(frontendDir, "src/lib/api/error-reasons.ts"))
	require.NoError(t, err)

	mapped := make(map[string]bool)
	for _, match := range regexp.MustCompile(`(\w+):\s+m\.error_reason_(\w+),`).FindAllStringSubmatch(string(content), -1) {
		assert.Equalf(t, match[1], match[2], "reason %q uses the message of another reason", match[1])
		mapped[match[1]] = true
	}

	reasons := declaredReasons(t)
	declared := make(map[string]bool, len(reasons))
	for _, reason := range reasons {
		declared[reason] = true
		assert.Truef(t, mapped[reason], "error-reasons.ts has no entry for reason %q", reason)
	}
	for reason := range mapped {
		assert.Truef(t, declared[reason], "error-reasons.ts maps reason %q that the backend no longer declares", reason)
	}
}
