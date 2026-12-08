package handlers

import (
	"encoding/json"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"
)

// IsRegistrationRequest разрешает без токена только одну мутацию register.
func IsRegistrationRequest(body []byte) bool {
	var request struct {
		Query         string `json:"query"`
		OperationName string `json:"operationName"`
	}
	if json.Unmarshal(body, &request) != nil {
		return false
	}

	doc, err := parser.ParseQuery(&ast.Source{Input: request.Query})
	if err != nil || len(doc.Operations) != 1 {
		return false
	}

	op := doc.Operations[0]
	if op.Operation != ast.Mutation || len(op.SelectionSet) != 1 {
		return false
	}
	if request.OperationName != "" && request.OperationName != op.Name {
		return false
	}

	field, ok := op.SelectionSet[0].(*ast.Field)
	return ok && (field.Name == "register" || field.Name == "registerApp")
}
