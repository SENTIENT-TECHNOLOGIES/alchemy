package alchemy

import (
	lexer "github.com/SOLUCIONESSYCOM/alchemy/internal/lexer"
	parser "github.com/SOLUCIONESSYCOM/alchemy/internal/parser"
)


func ParseExpression(input string) []parser.FilterExpression {
    l := lexer.New(input)
    p := parser.NewParser(l)
    
    return p.Parse()
}