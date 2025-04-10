package alchemy

import (
	"fmt"

	lexer "github.com/SOLUCIONESSYCOM/alchemy/pkg/lexer"
	parser "github.com/SOLUCIONESSYCOM/alchemy/pkg/parser"
)


func ParseExpression(input string) ([]parser.FilterExpression, error) {
    l := lexer.New(input)
    p := parser.NewParser(l)
    
    if len(p.Errors()) > 0 {
        errorString := fmt.Sprintf("parsing errors: %v", p.Errors())

        return nil, fmt.Errorf(errorString)
    }

    return p.Parse(), nil
}