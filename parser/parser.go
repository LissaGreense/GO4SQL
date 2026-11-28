package parser

import (
	"errors"
	"github.com/LissaGreense/GO4SQL/ast"
	"github.com/LissaGreense/GO4SQL/lexer"
	"github.com/LissaGreense/GO4SQL/token"
	"strconv"
	"strings"
)

// Parser - Contain token that is currently analyzed by parser and the next one. Lexer is used to tokenize the client
// text input.
type Parser struct {
	lexer          lexer.Lexer
	currentToken   token.Token
	peekToken      token.Token
	consumedTokens int
}

// New - Return new Parser struct
func New(lexer *lexer.Lexer) *Parser {
	p := &Parser{lexer: *lexer}

	// Read two tokens, so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()

	return p
}

// nextToken - Move pointer to the next token
func (parser *Parser) nextToken() {
	parser.currentToken = parser.peekToken
	parser.peekToken = parser.lexer.NextToken()
	parser.consumedTokens++
}

// isStatementStart - Check if token type begins a standalone command (clauses like WHERE or ORDER BY don't count)
func isStatementStart(tokenType token.Type) bool {
	switch tokenType {
	case token.CREATE, token.INSERT, token.UPDATE, token.SELECT, token.DELETE, token.DROP:
		return true
	}
	return false
}

// skipToNextStatement - Recover from a syntax error by moving past the rest of the broken statement.
// Stops after the next token.SEMICOLON, or before the next command keyword, or at token.EOF.
func (parser *Parser) skipToNextStatement(statementStart int) {
	// Guarantee progress when the error was raised before anything was consumed
	if parser.consumedTokens == statementStart && parser.currentToken.Type != token.EOF {
		parser.nextToken()
	}

	for parser.currentToken.Type != token.EOF &&
		parser.currentToken.Type != token.SEMICOLON &&
		!isStatementStart(parser.currentToken.Type) {
		parser.nextToken()
	}

	parser.skipIfCurrentTokenIsSemicolon()
}

// validateTokenAndSkip - Check if current token type is appearing in provided expectedTokens array then move to the next token
func validateTokenAndSkip(parser *Parser, expectedTokens []token.Type) error {
	err := validateToken(parser.currentToken.Type, expectedTokens)

	if err != nil {
		return err
	}

	// Ignore validated token
	parser.nextToken()
	return nil
}

// validateToken - Check if current token type is appearing in provided expectedTokens array
func validateToken(tokenType token.Type, expectedTokens []token.Type) error {
	var contains = false
	expectedTokensStrings := make([]string, 0)
	for _, x := range expectedTokens {
		expectedTokensStrings = append(expectedTokensStrings, string(x))

		if x == tokenType {
			contains = true
			break
		}
	}
	if !contains {
		return &SyntaxError{expectedTokensStrings, string(tokenType)}
	}
	return nil
}

// parseCreateCommand - Return ast.CreateCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.CreateCommand:
// create table tbl( one TEXT , two INT );
// CREATE TABLE IF NOT EXISTS tbl( one TEXT , two INT );
func (parser *Parser) parseCreateCommand() (ast.Command, error) {
	// token.CREATE already at current position in parser
	createCommand := &ast.CreateCommand{Token: parser.currentToken}

	// Skip token.CREATE
	parser.nextToken()

	if parser.currentToken.Type == token.DATABASE {
		return parser.parseCreateDatabaseCommand(createCommand.Token)
	}

	// DATABASE was handled above; it is listed only so the error names both expected keywords
	err := validateTokenAndSkip(parser, []token.Type{token.TABLE, token.DATABASE})
	if err != nil {
		return nil, err
	}

	if parser.currentToken.Type == token.IF {
		parser.nextToken()

		err = validateTokenAndSkip(parser, []token.Type{token.NOT})
		if err != nil {
			return nil, err
		}

		err = validateTokenAndSkip(parser, []token.Type{token.EXISTS})
		if err != nil {
			return nil, err
		}
		createCommand.IfNotExists = true
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}

	if strings.Contains(parser.currentToken.Literal, ".") {
		return nil, &IllegalPeriodInIdentParserError{name: parser.currentToken.Literal}
	}
	createCommand.Name = ast.Identifier{Token: parser.currentToken}

	// Skip token.IDENT
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.LPAREN})
	if err != nil {
		return nil, err
	}

	// Begin of inside Paren
	for parser.currentToken.Type == token.IDENT {
		err = validateToken(parser.peekToken.Type, []token.Type{token.TEXT, token.INT})
		if err != nil {
			return nil, err
		}

		if strings.Contains(parser.currentToken.Literal, ".") {
			return nil, &IllegalPeriodInIdentParserError{name: parser.currentToken.Literal}
		}

		columnDefinition := ast.ColumnDefinition{Name: parser.currentToken.Literal, Type: parser.peekToken}

		// Skip token.IDENT
		parser.nextToken()
		// Skip token.TEXT or token.INT
		parser.nextToken()

		if parser.currentToken.Type == token.NOT {
			// Skip token.NOT
			parser.nextToken()
			err = validateTokenAndSkip(parser, []token.Type{token.NULL})
			if err != nil {
				return nil, err
			}
			columnDefinition.IsNotNull = true
		}

		createCommand.Columns = append(createCommand.Columns, columnDefinition)

		if parser.currentToken.Type != token.COMMA {
			break
		}

		// Skip token.COMMA
		parser.nextToken()

		// A comma must be followed by another column definition
		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
		if err != nil {
			return nil, err
		}
	}
	// End of inside Paren

	err = validateTokenAndSkip(parser, []token.Type{token.RPAREN})
	if err != nil {
		return nil, err
	}
	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})
	if err != nil {
		return nil, err
	}

	return createCommand, nil
}

func (parser *Parser) skipIfCurrentTokenIsApostrophe() bool {
	if parser.currentToken.Type == token.APOSTROPHE {
		parser.nextToken()
		return true
	}
	return false
}

func (parser *Parser) skipIfCurrentTokenIsSemicolon() {
	if parser.currentToken.Type == token.SEMICOLON {
		parser.nextToken()
	}
}

// parseInsertCommand - Return ast.InsertCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.InsertCommand:
// insert into tbl values( 'hello',	 10 );
func (parser *Parser) parseInsertCommand() (ast.Command, error) {
	// token.INSERT already at current position in parser
	insertCommand := &ast.InsertCommand{Token: parser.currentToken}

	// Ignore token.INSERT
	parser.nextToken()

	err := validateTokenAndSkip(parser, []token.Type{token.INTO})
	if err != nil {
		return nil, err
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}
	insertCommand.Name = ast.Identifier{Token: parser.currentToken}
	// Ignore token.INDENT
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.VALUES})
	if err != nil {
		return nil, err
	}
	err = validateTokenAndSkip(parser, []token.Type{token.LPAREN})
	if err != nil {
		return nil, err
	}

	for parser.currentToken.Type == token.IDENT || parser.currentToken.Type == token.LITERAL || parser.currentToken.Type == token.NULL || parser.currentToken.Type == token.APOSTROPHE {
		startedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT, token.LITERAL, token.NULL})
		if err != nil {
			return nil, err
		}
		value := parser.currentToken
		insertCommand.Values = append(insertCommand.Values, value)
		// Ignore token.IDENT, token.LITERAL or token.NULL
		parser.nextToken()

		finishedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err = validateApostropheWrapping(startedWithApostrophe, finishedWithApostrophe, value)

		if err != nil {
			return nil, err
		}

		if parser.currentToken.Type != token.COMMA {
			break
		}

		// Ignore token.COMMA
		parser.nextToken()
	}

	err = validateTokenAndSkip(parser, []token.Type{token.RPAREN})
	if err != nil {
		return nil, err
	}

	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})
	if err != nil {
		return nil, err
	}

	return insertCommand, nil
}

func validateApostropheWrapping(startedWithApostrophe bool, finishedWithApostrophe bool, value token.Token) error {
	if startedWithApostrophe && !finishedWithApostrophe {
		return &NoApostropheOnRightParserError{ident: value.Literal}
	} else if !startedWithApostrophe && finishedWithApostrophe {
		return &NoApostropheOnLeftParserError{ident: value.Literal}
	}
	return nil
}

// parseSelectCommand - Return ast.SelectCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.SelectCommand:
// SELECT col1, col2, col3 FROM tbl;
func (parser *Parser) parseSelectCommand() (ast.Command, error) {
	// token.SELECT already at current position in parser
	selectCommand := &ast.SelectCommand{Token: parser.currentToken}

	// Ignore token.SELECT
	parser.nextToken()

	// optional DISTINCT
	if parser.currentToken.Type == token.DISTINCT {
		selectCommand.HasDistinct = true

		// Ignore token.DISTINCT
		parser.nextToken()
	}

	err := validateToken(parser.currentToken.Type, []token.Type{token.ASTERISK, token.IDENT, token.MAX, token.MIN, token.SUM, token.AVG, token.COUNT})
	if err != nil {
		return nil, err
	}

	if parser.currentToken.Type == token.ASTERISK {
		selectCommand.Space = append(selectCommand.Space, ast.Space{ColumnName: parser.currentToken})
		parser.nextToken()
	} else {
		command, err := parser.parseSelectSpace(selectCommand)
		if err != nil {
			return command, err
		}
	}

	err = validateTokenAndSkip(parser, []token.Type{token.FROM})
	if err != nil {
		return nil, err
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}

	selectCommand.Name = ast.Identifier{Token: parser.currentToken}
	// Ignore token.IDENT
	parser.nextToken()

	// expect SEMICOLON or other keywords expected in SELECT statement
	err = validateToken(parser.currentToken.Type, []token.Type{token.SEMICOLON, token.WHERE, token.ORDER, token.LIMIT, token.OFFSET, token.JOIN, token.LEFT, token.RIGHT, token.INNER, token.FULL})
	if err != nil {
		return nil, err
	}

	if parser.currentToken.Type == token.SEMICOLON {
		parser.nextToken()
	}

	return selectCommand, nil
}

func (parser *Parser) parseSelectSpace(selectCommand *ast.SelectCommand) (ast.Command, error) {
	for parser.currentToken.Type == token.IDENT || isAggregateFunction(parser.currentToken.Type) {
		if parser.currentToken.Type != token.IDENT {
			err := parser.parseAggregateFunction(selectCommand)
			if err != nil {
				return nil, err
			}
		} else {
			// Get column name
			err := validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
			if err != nil {
				return nil, err
			}
			selectCommand.Space = append(selectCommand.Space, ast.Space{ColumnName: parser.currentToken})
			parser.nextToken()
		}

		if parser.currentToken.Type != token.COMMA {
			break
		}
		// Ignore token.COMMA
		parser.nextToken()
	}
	return nil, nil
}

func (parser *Parser) parseAggregateFunction(selectCommand *ast.SelectCommand) error {
	aggregateFunction := parser.currentToken
	parser.nextToken()
	err := validateTokenAndSkip(parser, []token.Type{token.LPAREN})
	if err != nil {
		return err
	}
	if aggregateFunction.Type == token.COUNT {
		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT, token.ASTERISK})
	} else {
		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	}
	if err != nil {
		return err
	}
	selectCommand.Space = append(selectCommand.Space, ast.Space{ColumnName: parser.currentToken, AggregateFunc: &aggregateFunction})
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.RPAREN})
	return err
}

func (parser *Parser) getColumnName(err error, selectCommand *ast.SelectCommand, aggregateFunction token.Token) error {
	// Get column name
	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT, token.ASTERISK})
	if err != nil {
		return err
	}
	selectCommand.Space = append(selectCommand.Space, ast.Space{ColumnName: parser.currentToken, AggregateFunc: &aggregateFunction})
	parser.nextToken()
	return nil
}

func isAggregateFunction(t token.Type) bool {
	return t == token.MIN || t == token.MAX || t == token.COUNT || t == token.SUM || t == token.AVG
}

// parseWhereCommand - Return ast.WhereCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.WhereCommand:
// WHERE colName EQUAL 'potato'
func (parser *Parser) parseWhereCommand() (ast.Command, error) {
	// token.WHERE already at current position in parser
	whereCommand := &ast.WhereCommand{Token: parser.currentToken}

	// Ignore token.WHERE
	parser.nextToken()
	var err error
	whereCommand.Expression, err = parser.getExpression()
	if err != nil {
		return nil, err
	}

	if whereCommand.Expression == nil {
		return nil, &LogicalExpressionParsingError{}
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.SEMICOLON, token.ORDER})
	if err != nil {
		return nil, err
	}

	parser.skipIfCurrentTokenIsSemicolon()

	return whereCommand, nil
}

// parseDeleteCommand - Return ast.DeleteCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.DeleteCommand:
// DELETE FROM table;
func (parser *Parser) parseDeleteCommand() (ast.Command, error) {
	// token.DELETE already at current position in parser
	deleteCommand := &ast.DeleteCommand{Token: parser.currentToken}

	// token.DELETE no longer needed
	parser.nextToken()

	err := validateTokenAndSkip(parser, []token.Type{token.FROM})
	if err != nil {
		return nil, err
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}
	deleteCommand.Name = ast.Identifier{Token: parser.currentToken}

	// token.IDENT no longer needed
	parser.nextToken()

	// expect WHERE
	err = validateToken(parser.currentToken.Type, []token.Type{token.WHERE})

	return deleteCommand, err
}

// parseDropCommand - Return ast.DropCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.DropCommand:
// DROP TABLE table;
// DROP TABLE IF EXISTS table;
func (parser *Parser) parseDropCommand() (ast.Command, error) {
	// token.DROP already at current position in parser
	dropCommand := &ast.DropCommand{Token: parser.currentToken}

	// token.DROP no longer needed
	parser.nextToken()

	if parser.currentToken.Type == token.DATABASE {
		return parser.parseDropDatabaseCommand(dropCommand.Token)
	}

	// DATABASE was handled above; it is listed only so the error names both expected keywords
	err := validateTokenAndSkip(parser, []token.Type{token.TABLE, token.DATABASE})
	if err != nil {
		return nil, err
	}

	if parser.currentToken.Type == token.IF {
		parser.nextToken()

		err = validateTokenAndSkip(parser, []token.Type{token.EXISTS})
		if err != nil {
			return nil, err
		}
		dropCommand.IfExists = true
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}
	dropCommand.Name = ast.Identifier{Token: parser.currentToken}

	// token.IDENT no longer needed
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})

	return dropCommand, err
}

// parseOrderByCommand - Return ast.OrderByCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.OrderByCommand:
// ORDER BY colName ASC
func (parser *Parser) parseOrderByCommand() (ast.Command, error) {
	// token.ORDER already at current position in parser
	orderCommand := &ast.OrderByCommand{Token: parser.currentToken}

	// token.ORDER no longer needed
	parser.nextToken()

	err := validateTokenAndSkip(parser, []token.Type{token.BY})
	if err != nil {
		return nil, err
	}

	// ensure that loop below will execute at least once
	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}

	// array of SortPattern
	for parser.currentToken.Type == token.IDENT {
		// Get column name
		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
		if err != nil {
			return nil, err
		}
		columnName := parser.currentToken
		parser.nextToken()

		// Get ASC or DESC
		err = validateToken(parser.currentToken.Type, []token.Type{token.ASC, token.DESC})
		if err != nil {
			return nil, err
		}
		order := parser.currentToken
		parser.nextToken()

		// append sortPattern
		orderCommand.SortPatterns = append(orderCommand.SortPatterns, ast.SortPattern{ColumnName: columnName, Order: order})

		if parser.currentToken.Type != token.COMMA {
			break
		}
		// Ignore token.COMMA
		parser.nextToken()
	}

	parser.skipIfCurrentTokenIsSemicolon()

	return orderCommand, nil
}

// parseLimitCommand - Return ast.LimitCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.LimitCommand:
// LIMIT 10
func (parser *Parser) parseLimitCommand() (ast.Command, error) {
	// token.LIMIT already at current position in parser
	limitCommand := &ast.LimitCommand{Token: parser.currentToken}

	// token.LIMIT no longer needed
	parser.nextToken()

	err := validateToken(parser.currentToken.Type, []token.Type{token.LITERAL})
	if err != nil {
		return nil, err
	}

	// convert count number to int
	count, err := strconv.Atoi(parser.currentToken.Literal)
	if err != nil {
		return nil, err
	}

	if count < 0 {
		return nil, &ArithmeticLessThanZeroParserError{variable: "limit"}
	}

	limitCommand.Count = count

	// Skip token.IDENT
	parser.nextToken()

	parser.skipIfCurrentTokenIsSemicolon()

	return limitCommand, nil
}

// parseOffsetCommand - Return ast.OffsetCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.LimitCommand:
// OFFSET 10
func (parser *Parser) parseOffsetCommand() (ast.Command, error) {
	// token.OFFSET already at current position in parser
	offsetCommand := &ast.OffsetCommand{Token: parser.currentToken}

	// token.OFFSET no longer needed
	parser.nextToken()

	err := validateToken(parser.currentToken.Type, []token.Type{token.LITERAL})
	if err != nil {
		return nil, err
	}

	count, err := strconv.Atoi(parser.currentToken.Literal)
	if err != nil {
		return nil, err
	}
	if count < 0 {
		return nil, &ArithmeticLessThanZeroParserError{variable: "offset"}
	}

	offsetCommand.Count = count

	// Skip token.IDENT
	parser.nextToken()

	parser.skipIfCurrentTokenIsSemicolon()

	return offsetCommand, nil
}

// parseJoinCommand - Return ast.JoinCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.JoinCommand:
// JOIN table on table.one EQUAL table2.one;
func (parser *Parser) parseJoinCommand() (ast.Command, error) {
	// parser has either token.JOIN, token.LEFT, token.RIGHT, token.INNER or token.FULL
	var joinCommand *ast.JoinCommand

	if parser.currentToken.Type == token.JOIN {
		joinCommand = &ast.JoinCommand{Token: parser.currentToken}
		joinCommand.JoinType = token.Token{Type: token.INNER, Literal: token.INNER}
	} else {
		joinTypeTokenType := parser.currentToken
		parser.nextToken()
		err := validateToken(parser.currentToken.Type, []token.Type{token.JOIN})
		if err != nil {
			return nil, err
		}
		joinCommand = &ast.JoinCommand{Token: parser.currentToken}
		joinCommand.JoinType = joinTypeTokenType
	}

	// token.JOIN no longer needed
	parser.nextToken()

	err := validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}

	joinCommand.Name = ast.Identifier{Token: parser.currentToken}
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.ON})
	if err != nil {
		return nil, err
	}

	joinCommand.Expression, err = parser.getExpression()
	if err != nil {
		return nil, err
	}

	if joinCommand.Expression == nil {
		return nil, &LogicalExpressionParsingError{}
	}

	parser.skipIfCurrentTokenIsSemicolon()

	return joinCommand, nil
}

// parseUpdateCommand - Return ast.parseUpdateCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.parseUpdateCommand:
// UPDATE table SET col1 TO 'value' WHERE col2 EQUAL 10;
func (parser *Parser) parseUpdateCommand() (ast.Command, error) {
	// token.UPDATE already at current position in parser
	updateCommand := &ast.UpdateCommand{Token: parser.currentToken}

	// Ignore token.UPDATE
	parser.nextToken()

	// Get table name
	err := validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}
	updateCommand.Name = ast.Identifier{Token: parser.currentToken}

	// Ignore token.IDENT
	parser.nextToken()

	err = validateTokenAndSkip(parser, []token.Type{token.SET})
	if err != nil {
		return nil, err
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return nil, err
	}

	updateCommand.Changes = make(map[token.Token]ast.Anonymitifier)
	for parser.currentToken.Type == token.IDENT {
		// Get column name
		err := validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
		if err != nil {
			return nil, err
		}
		colKey := parser.currentToken

		// skip column name
		parser.nextToken()

		err = validateToken(parser.currentToken.Type, []token.Type{token.TO})
		if err != nil {
			return nil, err
		}
		// skip token.TO
		parser.nextToken()

		startedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()
		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT, token.LITERAL, token.NULL})
		if err != nil {
			return nil, err
		}
		updateCommand.Changes[colKey] = ast.Anonymitifier{Token: parser.currentToken}

		// skip token.IDENT, token.LITERAL or token.NULL
		parser.nextToken()
		finishedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err = validateApostropheWrapping(startedWithApostrophe, finishedWithApostrophe, updateCommand.Changes[colKey].GetToken())

		if err != nil {
			return nil, err
		}

		if parser.currentToken.Type != token.COMMA {
			break
		}

		// Skip token.COMMA
		parser.nextToken()
	}

	err = validateToken(parser.currentToken.Type, []token.Type{token.SEMICOLON, token.WHERE})
	if err != nil {
		return nil, err
	}
	parser.skipIfCurrentTokenIsSemicolon()
	return updateCommand, nil
}

// getExpression - Return proper structure of ast.Expression and validate the syntax
//
// Available expressions:
// - ast.OperationExpression
// - ast.BooleanExpression
// - ast.ConditionExpression
// - ast.ContainExpression
func (parser *Parser) getExpression() (ast.Expression, error) {

	if parser.currentToken.Type == token.IDENT ||
		parser.currentToken.Type == token.LITERAL ||
		parser.currentToken.Type == token.NULL ||
		parser.currentToken.Type == token.APOSTROPHE ||
		parser.currentToken.Type == token.TRUE ||
		parser.currentToken.Type == token.FALSE {

		leftSide, isAnonymitifier, err := parser.getExpressionLeftSideValue()
		if err != nil {
			return nil, err
		}

		expression, err := parser.getExpressionLeaf(leftSide, isAnonymitifier)

		if err != nil {
			return nil, err
		}

		if (parser.currentToken.Type == token.AND || parser.currentToken.Type == token.OR) && expression != nil {
			expression, err = parser.getOperationExpression(expression)
		}

		if err != nil {
			return nil, err
		}

		if expression != nil {
			return expression, nil
		}
	}
	return nil, nil
}

func (parser *Parser) getExpressionLeaf(leftSide token.Token, isAnonymitifier bool) (ast.Expression, error) {
	if parser.currentToken.Type == token.NOT && parser.peekToken.Type == token.LIKE {
		// NOT LIKE is two tokens, unlike single-word NOTIN, so consume NOT and mark negated.
		parser.nextToken()
		return parser.getConditionalExpression(leftSide, isAnonymitifier, true)
	} else if parser.currentToken.Type == token.EQUAL || parser.currentToken.Type == token.NOT || parser.currentToken.Type == token.LIKE {
		return parser.getConditionalExpression(leftSide, isAnonymitifier, false)
	} else if parser.currentToken.Type == token.IN || parser.currentToken.Type == token.NOTIN {
		return parser.getContainExpression(leftSide, isAnonymitifier)
	} else if leftSide.Type == token.TRUE || leftSide.Type == token.FALSE {
		return &ast.BooleanExpression{Boolean: leftSide}, nil
	}
	return nil, nil
}

func (parser *Parser) getExpressionLeftSideValue() (token.Token, bool, error) {
	var leftSide token.Token
	isAnonymitifier := false
	startedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

	if startedWithApostrophe {
		isAnonymitifier = true
		value := ""
		for parser.currentToken.Type != token.EOF && parser.currentToken.Type != token.APOSTROPHE {
			value += parser.currentToken.Literal
			parser.nextToken()
		}

		leftSide = token.Token{Type: token.IDENT, Literal: value}

		finishedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err := validateApostropheWrapping(startedWithApostrophe, finishedWithApostrophe, leftSide)

		if err != nil {
			return token.Token{}, isAnonymitifier, err
		}
	} else {
		leftSide = parser.currentToken
		parser.nextToken()
	}
	return leftSide, isAnonymitifier, nil
}

// getOperationExpression - Return ast.OperationExpression created from tokens and validate the syntax
func (parser *Parser) getOperationExpression(expression ast.Expression) (*ast.OperationExpression, error) {
	operationExpression := &ast.OperationExpression{}
	operationExpression.Left = expression

	operationExpression.Operation = parser.currentToken
	parser.nextToken()

	expression, err := parser.getExpression()

	if err != nil {
		return nil, err
	}

	if expression == nil {
		return nil, &LogicalExpressionParsingError{afterToken: &operationExpression.Operation.Literal}
	}

	operationExpression.Right = expression

	return operationExpression, nil
}

// getConditionalExpression - Return ast.ConditionExpression created from tokens and validate the syntax
//
// isNotLike indicates that currentToken is LIKE, but with a leading NOT already consumed by the
// caller (the two-token "NOT LIKE" sequence); Condition.Type stays token.LIKE and the negation is
// recorded via Negated instead of a separate synthesized token type.
func (parser *Parser) getConditionalExpression(leftSide token.Token, isAnonymitifier bool, isNotLike bool) (*ast.ConditionExpression, error) {
	conditionToken := parser.currentToken
	if isNotLike {
		conditionToken.Literal = token.NOT + " " + token.LIKE
	}
	conditionalExpression := &ast.ConditionExpression{Condition: conditionToken, Negated: isNotLike}

	if isAnonymitifier {
		conditionalExpression.Left = ast.Anonymitifier{Token: leftSide}
	} else {
		conditionalExpression.Left = ast.Identifier{Token: leftSide}
	}

	// skip EQUAL, NOT or LIKE
	parser.nextToken()

	if parser.currentToken.Type == token.IDENT || parser.currentToken.Type == token.LITERAL ||
		parser.currentToken.Type == token.NULL || parser.currentToken.Type == token.APOSTROPHE {
		startedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		if !startedWithApostrophe && parser.currentToken.Type == token.IDENT {
			conditionalExpression.Right = ast.Identifier{Token: parser.currentToken}
		} else {
			conditionalExpression.Right = ast.Anonymitifier{Token: parser.currentToken}
		}
		parser.nextToken()

		finishedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()
		err := validateApostropheWrapping(startedWithApostrophe, finishedWithApostrophe, conditionalExpression.Right.GetToken())
		if err != nil {
			return nil, err
		}
	} else {
		return nil, &SyntaxError{expecting: []string{token.APOSTROPHE, token.IDENT, token.LITERAL, token.NULL}, got: parser.currentToken.Literal}
	}

	return conditionalExpression, nil
}

// getContainExpression - Return ast.ContainExpression created from tokens and validate the syntax
func (parser *Parser) getContainExpression(leftSide token.Token, isAnonymitifier bool) (*ast.ContainExpression, error) {
	containExpression := &ast.ContainExpression{}

	if isAnonymitifier {
		return nil, &SyntaxError{expecting: []string{token.IDENT}, got: "'" + leftSide.Literal + "'"}
	}

	containExpression.Left = ast.Identifier{Token: leftSide}

	if parser.currentToken.Type == token.IN {
		containExpression.Contains = true
	} else {
		containExpression.Contains = false
	}

	// skip IN or NOTIN
	parser.nextToken()

	err := validateTokenAndSkip(parser, []token.Type{token.LPAREN})
	if err != nil {
		return nil, err
	}

	for parser.currentToken.Type == token.IDENT || parser.currentToken.Type == token.LITERAL || parser.currentToken.Type == token.NULL || parser.currentToken.Type == token.APOSTROPHE {
		startedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err = validateToken(parser.currentToken.Type, []token.Type{token.IDENT, token.LITERAL, token.NULL})
		if err != nil {
			return nil, err
		}
		currentAnonymitifier := ast.Anonymitifier{Token: parser.currentToken}
		containExpression.Right = append(containExpression.Right, currentAnonymitifier)
		// Ignore token.IDENT, token.LITERAL or token.NULL
		parser.nextToken()

		finishedWithApostrophe := parser.skipIfCurrentTokenIsApostrophe()

		err = validateApostropheWrapping(startedWithApostrophe, finishedWithApostrophe, currentAnonymitifier.GetToken())
		if err != nil {
			return nil, err
		}

		if parser.currentToken.Type != token.COMMA {
			if parser.currentToken.Type != token.RPAREN {
				return nil, &SyntaxError{expecting: []string{token.COMMA, token.RPAREN}, got: string(parser.currentToken.Type)}
			}
			break
		}

		// Ignore token.COMMA
		parser.nextToken()
	}

	err = validateTokenAndSkip(parser, []token.Type{token.RPAREN})
	if err != nil {
		return nil, err
	}

	return containExpression, err
}

// parseCreateDatabaseCommand - Return ast.CreateDatabaseCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.CreateDatabaseCommand:
// CREATE DATABASE db1;
// CREATE DATABASE IF NOT EXISTS db1;
func (parser *Parser) parseCreateDatabaseCommand(createToken token.Token) (ast.Command, error) {
	// token.CREATE already skipped, token.DATABASE at current position in parser
	createDatabaseCommand := &ast.CreateDatabaseCommand{Token: createToken}

	// Skip token.DATABASE
	parser.nextToken()

	if parser.currentToken.Type == token.IF {
		parser.nextToken()

		err := validateTokenAndSkip(parser, []token.Type{token.NOT})
		if err != nil {
			return nil, err
		}

		err = validateTokenAndSkip(parser, []token.Type{token.EXISTS})
		if err != nil {
			return nil, err
		}
		createDatabaseCommand.IfNotExists = true
	}

	name, err := parser.parseDatabaseName()
	if err != nil {
		return nil, err
	}
	createDatabaseCommand.Name = name

	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})
	if err != nil {
		return nil, err
	}

	return createDatabaseCommand, nil
}

// parseDropDatabaseCommand - Return ast.DropDatabaseCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.DropDatabaseCommand:
// DROP DATABASE db1;
// DROP DATABASE IF EXISTS db1;
func (parser *Parser) parseDropDatabaseCommand(dropToken token.Token) (ast.Command, error) {
	// token.DROP already skipped, token.DATABASE at current position in parser
	dropDatabaseCommand := &ast.DropDatabaseCommand{Token: dropToken}

	// Skip token.DATABASE
	parser.nextToken()

	if parser.currentToken.Type == token.IF {
		parser.nextToken()

		err := validateTokenAndSkip(parser, []token.Type{token.EXISTS})
		if err != nil {
			return nil, err
		}
		dropDatabaseCommand.IfExists = true
	}

	name, err := parser.parseDatabaseName()
	if err != nil {
		return nil, err
	}
	dropDatabaseCommand.Name = name

	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})
	if err != nil {
		return nil, err
	}

	return dropDatabaseCommand, nil
}

// parseUseCommand - Return ast.UseCommand created from tokens and validate the syntax
//
// Example of input parsable to the ast.UseCommand:
// USE db1;
func (parser *Parser) parseUseCommand() (ast.Command, error) {
	// token.USE already at current position in parser
	useCommand := &ast.UseCommand{Token: parser.currentToken}

	// Skip token.USE
	parser.nextToken()

	name, err := parser.parseDatabaseName()
	if err != nil {
		return nil, err
	}
	useCommand.Name = name

	err = validateTokenAndSkip(parser, []token.Type{token.SEMICOLON})
	if err != nil {
		return nil, err
	}

	return useCommand, nil
}

// parseDatabaseName - Return ast.Identifier of the database name at current position and skip it
func (parser *Parser) parseDatabaseName() (ast.Identifier, error) {
	err := validateToken(parser.currentToken.Type, []token.Type{token.IDENT})
	if err != nil {
		return ast.Identifier{}, err
	}

	if strings.Contains(parser.currentToken.Literal, ".") {
		return ast.Identifier{}, &IllegalPeriodInIdentParserError{name: parser.currentToken.Literal}
	}
	name := ast.Identifier{Token: parser.currentToken}

	// Skip token.IDENT
	parser.nextToken()

	return name, nil
}

// ParseSequence - Return ast.Sequence (sequence of commands) created from client input after tokenization
//
// Parse tokens returned by lexer to structures defines in ast package, and it's responsible for syntax validation.
// Parsing continues after a syntax error so that every broken statement is reported. All errors are returned
// together via errors.Join (one message per line), and the sequence is nil if any error was found.
func (parser *Parser) ParseSequence() (*ast.Sequence, error) {
	// Create variable holding sequence/commands
	sequence := &ast.Sequence{}
	var errs []error

	for parser.currentToken.Type != token.EOF {
		var command ast.Command
		var err error
		statementStart := parser.consumedTokens
		switch parser.currentToken.Type {
		case token.CREATE:
			command, err = parser.parseCreateCommand()
		case token.INSERT:
			command, err = parser.parseInsertCommand()
		case token.UPDATE:
			command, err = parser.parseUpdateCommand()
		case token.SELECT:
			command, err = parser.parseSelectCommand()
		case token.DELETE:
			command, err = parser.parseDeleteCommand()
		case token.DROP:
			command, err = parser.parseDropCommand()
		case token.USE:
			command, err = parser.parseUseCommand()
		case token.WHERE:
			err = parser.updateLastCommandWithWhereConstraints(sequence)
		case token.ORDER:
			err = parser.updateSelectCommandWithOrderByConstraints(sequence)
		case token.LIMIT:
			err = parser.updateSelectCommandWithLimitConstraints(sequence)
		case token.OFFSET:
			err = parser.updateSelectCommandWithOffsetConstraints(sequence)
		case token.JOIN, token.LEFT, token.RIGHT, token.INNER, token.FULL:
			err = parser.updateSelectCommandWithJoinConstraints(sequence)
		default:
			err = &SyntaxInvalidCommandError{invalidCommand: parser.currentToken.Literal}
		}

		if err != nil {
			errs = append(errs, err)
			parser.skipToNextStatement(statementStart)
			continue
		}

		// Add command to the list of parsed commands
		if command != nil {
			sequence.Commands = append(sequence.Commands, command)
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return sequence, nil
}

func (parser *Parser) updateSelectCommandWithJoinConstraints(sequence *ast.Sequence) error {
	lastCommand, parserError := parser.getLastCommand(sequence, token.JOIN)
	if parserError != nil {
		return parserError
	}
	if lastCommand.TokenLiteral() != token.SELECT {
		return &SyntaxCommandExpectedError{command: "JOIN", neededCommands: []string{"SELECT"}}
	}
	selectCommand := lastCommand.(*ast.SelectCommand)
	newCommand, err := parser.parseJoinCommand()
	if err != nil {
		return err
	}
	selectCommand.JoinCommand = newCommand.(*ast.JoinCommand)
	return nil
}

func (parser *Parser) updateSelectCommandWithOffsetConstraints(sequence *ast.Sequence) error {
	lastCommand, parserError := parser.getLastCommand(sequence, token.OFFSET)
	if parserError != nil {
		return parserError
	}
	if lastCommand.TokenLiteral() != token.SELECT {
		return &SyntaxCommandExpectedError{command: "OFFSET", neededCommands: []string{"SELECT"}}
	}
	selectCommand := lastCommand.(*ast.SelectCommand)
	newCommand, err := parser.parseOffsetCommand()
	if err != nil {
		return err
	}
	selectCommand.OffsetCommand = newCommand.(*ast.OffsetCommand)
	return nil
}

func (parser *Parser) updateSelectCommandWithLimitConstraints(sequence *ast.Sequence) error {
	lastCommand, parserError := parser.getLastCommand(sequence, token.LIMIT)
	if parserError != nil {
		return parserError
	}
	if lastCommand.TokenLiteral() != token.SELECT {
		return &SyntaxCommandExpectedError{command: "LIMIT", neededCommands: []string{"SELECT"}}
	}
	selectCommand := lastCommand.(*ast.SelectCommand)
	newCommand, err := parser.parseLimitCommand()
	if err != nil {
		return err
	}
	selectCommand.LimitCommand = newCommand.(*ast.LimitCommand)
	return nil
}

func (parser *Parser) updateSelectCommandWithOrderByConstraints(sequence *ast.Sequence) error {
	lastCommand, parserError := parser.getLastCommand(sequence, token.ORDER)
	if parserError != nil {
		return parserError
	}

	if lastCommand.TokenLiteral() != token.SELECT {
		return &SyntaxCommandExpectedError{command: "ORDER BY", neededCommands: []string{"SELECT"}}
	}

	selectCommand := lastCommand.(*ast.SelectCommand)
	newCommand, err := parser.parseOrderByCommand()
	if err != nil {
		return err
	}
	selectCommand.OrderByCommand = newCommand.(*ast.OrderByCommand)
	return nil
}

func (parser *Parser) updateLastCommandWithWhereConstraints(sequence *ast.Sequence) error {
	lastCommand, parserError := parser.getLastCommand(sequence, token.WHERE)
	if parserError != nil {
		return parserError
	}

	if lastCommand.TokenLiteral() == token.SELECT {
		newCommand, err := parser.parseWhereCommand()
		if err != nil {
			return err
		}
		lastCommand.(*ast.SelectCommand).WhereCommand = newCommand.(*ast.WhereCommand)
	} else if lastCommand.TokenLiteral() == token.DELETE {
		newCommand, err := parser.parseWhereCommand()
		if err != nil {
			return err
		}
		lastCommand.(*ast.DeleteCommand).WhereCommand = newCommand.(*ast.WhereCommand)
	} else if lastCommand.TokenLiteral() == token.UPDATE {
		newCommand, err := parser.parseWhereCommand()
		if err != nil {
			return err
		}
		lastCommand.(*ast.UpdateCommand).WhereCommand = newCommand.(*ast.WhereCommand)
	} else {
		return &SyntaxCommandExpectedError{command: "WHERE", neededCommands: []string{"SELECT", "DELETE", "UPDATE"}}
	}
	return nil
}

func (parser *Parser) getLastCommand(sequence *ast.Sequence, currentToken string) (ast.Command, error) {
	if len(sequence.Commands) == 0 {
		return nil, &NoPredecessorParserError{command: currentToken}
	}
	lastCommand := sequence.Commands[len(sequence.Commands)-1]
	return lastCommand, nil
}
