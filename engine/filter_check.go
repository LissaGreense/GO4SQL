package engine

import (
	"fmt"

	"github.com/LissaGreense/GO4SQL/ast"
	"github.com/LissaGreense/GO4SQL/token"
)

// checkFilter validates against the schema before the scan, because row evaluation skips
// empty tables and short-circuits AND/OR. Columns are resolved first so checkTypes can
// assume every identifier exists.
func checkFilter(expression ast.Expression, table *Table, tableName string, commandName string) error {
	for _, identifier := range expression.GetIdentifiers() {
		if findColumn(identifier.Token.Literal, table) == nil {
			return &ColumnDoesNotExistError{tableName: tableName, columnName: identifier.Token.Literal}
		}
	}
	return checkTypes(expression, table, commandName)
}

func checkTypes(expression ast.Expression, table *Table, commandName string) error {
	switch expr := expression.(type) {
	case *ast.BooleanExpression:
		return nil
	case *ast.OperationExpression:
		if expr.Operation.Type != token.AND && expr.Operation.Type != token.OR {
			return &UnsupportedOperationTokenError{expr.Operation.Literal}
		}
		if err := checkTypes(expr.Left, table, commandName); err != nil {
			return err
		}
		return checkTypes(expr.Right, table, commandName)
	case *ast.ConditionExpression:
		return checkCondition(expr, table, commandName)
	case *ast.ContainExpression:
		column := findColumn(expr.Left.Token.Literal, table)
		for _, item := range expr.Right {
			if err := checkLiteralFitsColumn(item.Token, column, commandName); err != nil {
				return err
			}
		}
		return nil
	default:
		return &UnsupportedExpressionTypeError{commandName: commandName, variable: fmt.Sprintf("%T", expr)}
	}
}

// NOT LIKE arrives as Type=LIKE with Negated set.
func checkCondition(condition *ast.ConditionExpression, table *Table, commandName string) error {
	switch condition.Condition.Type {
	case token.EQUAL, token.NOT:
		return checkComparable(condition.Left, condition.Right, table, commandName)
	case token.LIKE:
		if err := checkLikeOperand(condition.Left, table, commandName); err != nil {
			return err
		}
		return checkLikeOperand(condition.Right, table, commandName)
	default:
		return &UnsupportedConditionalTokenError{variable: condition.Condition.Literal, commandName: commandName}
	}
}

func checkComparable(left ast.Tifier, right ast.Tifier, table *Table, commandName string) error {
	leftColumn := operandColumn(left, table)
	rightColumn := operandColumn(right, table)

	switch {
	case leftColumn != nil && rightColumn != nil:
		if leftColumn.Type.Type != rightColumn.Type.Type {
			return &InvalidValueTypeError{
				expectedType: string(leftColumn.Type.Type),
				actualValue:  string(rightColumn.Type.Type),
				commandName:  commandName,
			}
		}
		return nil
	case leftColumn != nil:
		return checkLiteralFitsColumn(right.GetToken(), leftColumn, commandName)
	case rightColumn != nil:
		return checkLiteralFitsColumn(left.GetToken(), rightColumn, commandName)
	default:
		return checkLiteralsComparable(left.GetToken(), right.GetToken(), commandName)
	}
}

func checkLiteralFitsColumn(literal token.Token, column *Column, commandName string) error {
	if _, ok := coerce(literal, declaredTarget(column.Type.Type)); !ok {
		return &InvalidValueTypeError{
			expectedType: string(column.Type.Type),
			actualValue:  displayValue(literal),
			commandName:  commandName,
		}
	}
	return nil
}

func checkLiteralsComparable(left token.Token, right token.Token, commandName string) error {
	leftType, rightType := inferTarget(left), inferTarget(right)
	if leftType == NullType || rightType == NullType || leftType == rightType {
		return nil
	}
	return &InvalidValueTypeError{
		expectedType: leftType.String(),
		actualValue:  displayValue(right),
		commandName:  commandName,
	}
}

func checkLikeOperand(operand ast.Tifier, table *Table, commandName string) error {
	if column := operandColumn(operand, table); column != nil {
		if column.Type.Type != token.TEXT {
			return &InvalidLikeOperandError{actualType: string(column.Type.Type), commandName: commandName}
		}
		return nil
	}

	operandType := inferTarget(operand.GetToken())
	if operandType != StringType && operandType != NullType {
		return &InvalidLikeOperandError{actualType: operandType.String(), commandName: commandName}
	}
	return nil
}

// operandColumn returns nil for a literal.
func operandColumn(operand ast.Tifier, table *Table) *Column {
	if !operand.IsIdentifier() {
		return nil
	}
	return findColumn(operand.GetToken().Literal, table)
}

// checkColumnsExist reports the first name, in order, that table has no column for.
func checkColumnsExist(columnNames []string, table *Table, tableName string) error {
	for _, columnName := range columnNames {
		if findColumn(columnName, table) == nil {
			return &ColumnDoesNotExistError{tableName: tableName, columnName: columnName}
		}
	}
	return nil
}

func findColumn(name string, table *Table) *Column {
	for _, column := range table.Columns {
		if column.Name == name {
			return column
		}
	}
	return nil
}
