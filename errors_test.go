package rendobar

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The "Codes the API sends" constants are the API's error table, x-rendobar-errors on
// ErrorResponse in the spec. A code added or dropped there fails here, so run `go generate`
// with the newer spec and this test shows which constants to change.
func TestAPICodeConstantsMatchTheSpecsErrorTable(t *testing.T) {
	raw, err := os.ReadFile("fern/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				ErrorResponse struct {
					Errors []struct {
						Code string `json:"code"`
					} `json:"x-rendobar-errors"`
				} `json:"ErrorResponse"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	table := spec.Components.Schemas.ErrorResponse.Errors
	if len(table) == 0 {
		t.Skip("fern/openapi.json predates x-rendobar-errors: the check starts when the spec is refreshed")
	}
	want := map[string]bool{}
	for _, e := range table {
		want[e.Code] = true
	}

	file, err := parser.ParseFile(token.NewFileSet(), "errors.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST || gen.Doc == nil || !strings.HasPrefix(gen.Doc.Text(), "Codes the API sends") {
			continue
		}
		for _, spec := range gen.Specs {
			for _, v := range spec.(*ast.ValueSpec).Values {
				code, err := strconv.Unquote(v.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				got[code] = true
			}
		}
	}

	var missing, stale []string
	for code := range want {
		if !got[code] {
			missing = append(missing, code)
		}
	}
	for code := range got {
		if !want[code] {
			stale = append(stale, code)
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	if len(missing) > 0 || len(stale) > 0 {
		t.Errorf("errors.go and x-rendobar-errors differ: no constant for %v, constant for a code the API no longer lists: %v", missing, stale)
	}
}
