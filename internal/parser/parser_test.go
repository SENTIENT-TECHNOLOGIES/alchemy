package internal_test

//
import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	lexer "github.com/SOLUCIONESSYCOM/alchemy/internal/lexer"
	parser "github.com/SOLUCIONESSYCOM/alchemy/internal/parser"
)

func TestOr(t *testing.T) {
    input := "or(age:gte:18)"
    lex := lexer.New(input)
    parse := parser.NewParser(lex)
    result := parse.Parse()

    if len(parse.Errors()) > 0 {
        t.Errorf("Parsing errors: %v\n", parse.Errors())
    }
    
    composite, ok := result[0].(*parser.CompositeExpression)
    if !ok {
        t.Errorf("Expected *parser.CompositeExpression, got %T", result[0])
        return
    }

    if composite.Logical != lexer.OR.Value {
        t.Errorf("Expected Logical 'or', got '%s'", composite.Logical)
    }

    if len(composite.Expressions) != 1 {
        t.Errorf("Expected 1 expression, got %d", len(composite.Expressions))
    }

    expression, ok := composite.Expressions[0].(*parser.Expression)
    if !ok {
        t.Errorf("Expected *parser.Expression, got %T", composite.Expressions[0])
        return
    }

    if expression.Column != "age" {
        t.Errorf("Expected Column 'age', got '%s'", expression.Column)
    }
    if expression.Operator != lexer.GTE.Value {
        t.Errorf("Expected Operator 'gte', got '%s'", expression.Operator)
    }
    if expression.Value != "18" {
        t.Errorf("Expected Value '18', got '%v'", expression.Value)
    }
}

func TestAnd(t *testing.T) {
    input := "and(age:gte:18)"
    lex := lexer.New(input)
    parse := parser.NewParser(lex)
    result := parse.Parse()

    if len(parse.Errors()) > 0 {
        t.Errorf("Parsing errors: %v\n", parse.Errors())
    }

    composite, ok := result[0].(*parser.CompositeExpression)
    if !ok {
        t.Errorf("Expected *parser.CompositeExpression, got %T", result[0])
        return
    }

    if composite.Logical != lexer.AND.Value {
        t.Errorf("Expected Logical 'and', got '%s'", composite.Logical)
    }

    if len(composite.Expressions) != 1 {
        t.Errorf("Expected 1 expression, got %d", len(composite.Expressions))
    }

    expression, ok := composite.Expressions[0].(*parser.Expression)
    if !ok {
        t.Errorf("Expected *parser.Expression, got %T", composite.Expressions[0])
        return
    }

    if expression.Column != "age" {
        t.Errorf("Expected Column 'age', got '%s'", expression.Column)
    }
    if expression.Operator != lexer.GTE.Value {
        t.Errorf("Expected Operator 'gte', got '%s'", expression.Operator)
    }
    if expression.Value != "18" {
        t.Errorf("Expected Value '18', got '%v'", expression.Value)
    }
}


func TestOrSpeed(t *testing.T) {
    input := "or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18),or(age:gte:18)"
    
    start := time.Now()

    lexer := lexer.New(input)
    parser := parser.NewParser(lexer)
    
    parse := parser.Parse()

    j, _ := json.Marshal(parse)

    fmt.Printf("%v",string(j))


    if len(parser.Errors()) > 0 {
        t.Error("Bad syntax")
    }

    fmt.Printf("Executed time: %d", time.Since(start).Milliseconds())
}