package internal

import (
	"fmt"
	"sort"
	"strings"

	lexer "github.com/SOLUCIONESSYCOM/alchemy/internal/lexer"
)

type Parser struct {
    l *lexer.Lexer
    curToken  lexer.Token
    peekToken lexer.Token
    errors    []string
}

func NewParser(l *lexer.Lexer) *Parser {
    p := &Parser{
        l: l,
    }
    
    p.nextToken() //initialize current token
    p.nextToken() //initialize peek token
    
    return p
}

func (p *Parser) nextToken() {
    p.curToken = p.peekToken
    p.peekToken = p.l.NextToken()
}

func (p *Parser) Parse() []FilterExpression {
    expressions := make([]FilterExpression, 0)
    
    for p.curToken.Type != lexer.EOF {
        expr := p.parseExpression()
        if expr != nil {
            optimized := optimizeFilterExpression(expr)

            if optimized != nil {
                expressions = append(expressions, expr)
            }
        }
        
        // Check if we have more expressions
        if p.peekToken.Type == lexer.COMMA {
            p.nextToken() // consume comma
            if p.peekToken.Type != lexer.EOF {
                p.nextToken() // move to next expression start
            }
        } else if p.curToken.Type != lexer.EOF {
            p.nextToken()
        }
    }
    
    return expressions
}

func (p *Parser) parseExpression() FilterExpression {
    switch p.curToken.Type {
    case lexer.AND, lexer.OR:
        return p.parseCompositeExpression()
    case lexer.IDENT:
        return p.parseSimpleExpression()
    default:
        p.addError(fmt.Sprintf("unexpected token: %s", p.curToken.Type.Value))
        return nil
    }
}

func (p *Parser) parseCompositeExpression() FilterExpression {
    logical := p.curToken.Literal
    
    if !p.expectPeek(lexer.LPAREN) {
        return nil
    }
    
    composite := &CompositeExpression{
        Logical: logical,
        Expressions: make([]FilterExpression, 0),
    }
    
    p.nextToken() // move past '('
    
    // Parse first expression
    expr := p.parseExpression()
    if expr != nil {
        composite.Expressions = append(composite.Expressions, expr)
    }
    
    // Parse additional expressions separated by commas
    for p.peekToken.Type == lexer.COMMA {
        p.nextToken() // consume comma
        p.nextToken() // move to next expression
        
        expr := p.parseExpression()
        if expr != nil {
            composite.Expressions = append(composite.Expressions, expr)
        }
    }
    
    if !p.expectPeek(lexer.RPAREN) {
        return nil
    }
    
    // Don't advance token here, let the caller handle it
    return composite
}

func (p *Parser) parseSimpleExpression() FilterExpression {
    if p.curToken.Type != lexer.IDENT {
        p.addError(fmt.Sprintf("expected identifier, got %s", p.curToken.Type.Value))
        return nil
    }
    
    column := p.curToken.Literal
    
    if !p.expectPeek(lexer.COLON) {
        return nil
    }
    
    p.nextToken() // move to operator
    if p.curToken.Type != lexer.IDENT {
        p.addError(fmt.Sprintf("expected operator, got %s", p.curToken.Type.Value))
        return nil
    }
    operator := p.curToken.Literal
    
    if !p.expectPeek(lexer.COLON) {
        return nil
    }
    
    p.nextToken() // move past colon to value
    value := p.parseValue()
    if value == "" {
        return nil
    }
    
    return &Expression{
        Column:   column,
        Operator: operator,
        Value:    value,
    }
}

func (p *Parser) parseValue() any {
    switch p.curToken.Type {
    case lexer.LBRACKET:
        return p.parseArray()
    case lexer.IDENT, lexer.NUMBER:
        value := p.curToken.Literal
        
        // Check if this is a between operation with pipe
        if p.peekToken.Type == lexer.PIPE {
            p.nextToken() // consume pipe
            value += "|"
            
            p.nextToken() // move to second value
            if p.curToken.Type != lexer.IDENT && p.curToken.Type != lexer.NUMBER {
                p.addError("expected value after pipe")
                return ""
            }
            
            value += p.curToken.Literal
            
            // Handle additional tokens for complex values (e.g., "now - 1 days")
            for p.peekToken.Type == lexer.IDENT || p.peekToken.Type == lexer.NUMBER {
                p.nextToken()
                value += " " + p.curToken.Literal
            }
        }
        
        return value
    default:
        p.addError(fmt.Sprintf("unexpected token while parsing value: %s", p.curToken.Type.Value))
        return ""
    }
}

func (p *Parser) parseArray() []string {
    values := make([]string, 0)
    
    // Handle empty array
    if p.peekToken.Type == lexer.RBRACKET {
        p.nextToken()
        return []string{}
    }
    
    // Parse first value
    if !p.expectPeek(lexer.IDENT) && !p.expectPeek(lexer.NUMBER) {
        p.addError("expected value in array")
        return nil
    }
    values = append(values, p.curToken.Literal)
    
    // Parse additional values
    for p.peekToken.Type == lexer.COMMA {
        p.nextToken() // consume comma
        
        if !p.expectPeek(lexer.IDENT) && !p.expectPeek(lexer.NUMBER) {
            p.addError("expected value after comma in array")
            return nil
        }
        values = append(values, p.curToken.Literal)
    }
    
    if !p.expectPeek(lexer.RBRACKET) {
        return nil
    }
    
    return values
}

func (p *Parser) parseDateRange() string {
    var result string
    
    p.nextToken() // consume pipe
    result = "|"
    
    if p.peekToken.Type != lexer.IDENT && p.peekToken.Type != lexer.NUMBER {
        p.addError("expected value after pipe")
        return ""
    }
    p.nextToken()
    result += p.curToken.Literal
    
    // Continue parsing the rest of the date expression
    for p.peekToken.Type == lexer.IDENT || p.peekToken.Type == lexer.NUMBER {
        p.nextToken()
        result += " " + p.curToken.Literal
    }
    
    return result
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
    if p.peekToken.Type == t || (p.peekToken.Type.Value == lexer.EOF.Value && t.Value == lexer.RPAREN.Value) {
        p.nextToken()
        return true
    }
    p.addError(fmt.Sprintf("expected next token to be %s, got %s instead", t.Value, p.peekToken.Type.String()))
    return false
}

func (p *Parser) addError(msg string) {
    // Change this line in your error messages
    p.errors = append(p.errors, fmt.Sprintf("expected next token to be \"%s\" got \"%s\" instead", p.peekToken.Type.Value, p.curToken.Type.Value))
}

func (p *Parser) Errors() []string {
    return p.errors
}

func optimizeFilterExpression(expr FilterExpression) FilterExpression {
    switch e := expr.(type) {
    case *CompositeExpression:
        return optimizeComposite(e)
    // case *Expression:
    //     return optimizeSimple(e)
    default:
        return expr
    }
}

func optimizeComposite(expr *CompositeExpression) FilterExpression {
    // First optimize all child expressions
    optimizedExpressions := make([]FilterExpression, 0, len(expr.Expressions))
    for _, child := range expr.Expressions {
        optimized := optimizeFilterExpression(child)
        if optimized != nil {
            optimizedExpressions = append(optimizedExpressions, optimized)
        }
    }

    // Apply optimization rules
    
    // 1. Flatten nested same-type logical operators
    // e.g., OR(a, OR(b, c)) => OR(a, b, c)
    flattened := flattenSameLogical(expr.Logical, optimizedExpressions)
    
    // 2. Remove redundant expressions
    // e.g., OR(a, a) => OR(a)
    deduped := removeDuplicates(flattened)
    
    // 3. Handle special cases
    if len(deduped) == 0 {
        return nil
    }
    if len(deduped) == 1 {
        return deduped[0] // No need for a composite with single expression
    }


    expr.Expressions = deduped
    return expr
}

func removeDuplicates(expressions []FilterExpression) []FilterExpression {
    seen := make(map[string]bool)
    result := make([]FilterExpression, 0)
    
    for _, expr := range expressions {
        // Create a hash/key for the expression
        key := expressionHash(expr)
        if !seen[key] {
            seen[key] = true
            result = append(result, expr)
        }
    }
    
    return result
}

func flattenSameLogical(logical string, expressions []FilterExpression) []FilterExpression {
    result := make([]FilterExpression, 0)
    
    for _, expr := range expressions {
        if composite, ok := expr.(*CompositeExpression); ok && composite.Logical == logical {
            // Flatten nested same-type operator
            result = append(result, composite.Expressions...)
        } else {
            result = append(result, expr)
        }
    }
    
    return result
}

func expressionHash(expr FilterExpression) string {
    // Create a unique string representation of the expression
    // This is a simplified version - you might want to make it more robust
    switch e := expr.(type) {
    case *Expression:
        return fmt.Sprintf("%s:%s:%v", e.Column, e.Operator, e.Value)
    case *CompositeExpression:
        parts := make([]string, len(e.Expressions))
        for i, expr := range e.Expressions {
            parts[i] = expressionHash(expr)
        }
        sort.Strings(parts) // Sort to ensure consistent ordering
        return fmt.Sprintf("%s(%s)", e.Logical, strings.Join(parts, ","))
    default:
        return ""
    }
}