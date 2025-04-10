package internal_test

//
import (
	"fmt"
	"testing"
	"time"

	internal "github.com/SOLUCIONESSYCOM/alchemy/pkg/lexer"
)

func TestLexer(t *testing.T) {
    input := "and(age:gte:18,status:in:[active,pending]),or(date:btwn:now|now - 1 days)"
    
    // Using time.Since for simple measurement
    start := time.Now()
    
    lex := internal.New(input)
    for {
        tok := lex.NextToken()
		fmt.Printf("%v\n", tok)
        if tok.Type == internal.EOF {
            break
        }
    }
    
    elapsed := time.Since(start)
    fmt.Printf("Lexer took: %v ms\n", elapsed)	
}