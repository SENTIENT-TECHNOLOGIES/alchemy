package internal

type Expression struct {
	Column   string
	Operator string
	Value    any
}

type CompositeExpression struct {
	Logical     string
	Expressions []FilterExpression
}

type FilterExpression interface {
	IsFilterExpression()
}

// Creates a relation between Expression and FilterExpression
func (*Expression) IsFilterExpression() {}

// Create a relation between CompositeExpression and FilterExpression
func (*CompositeExpression) IsFilterExpression() {}
