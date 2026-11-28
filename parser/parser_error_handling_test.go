package parser

import (
	"errors"
	"github.com/LissaGreense/GO4SQL/lexer"
	"github.com/LissaGreense/GO4SQL/token"
	"testing"
)

type errorHandlingTestSuite struct {
	input         string
	expectedError string
}

func TestParseCreateCommandErrorHandling(t *testing.T) {
	ifExistsOnCreate := SyntaxError{[]string{token.NOT}, token.EXISTS}
	ifNotWithoutExists := SyntaxError{[]string{token.EXISTS}, token.IDENT}
	noTableKeyword := SyntaxError{[]string{token.TABLE, token.DATABASE}, token.IDENT}
	noTableName := SyntaxError{[]string{token.IDENT}, token.LPAREN}
	noLeftParen := SyntaxError{[]string{token.LPAREN}, token.IDENT}
	noRightParen := SyntaxError{[]string{token.RPAREN}, token.SEMICOLON}
	noColumnName := SyntaxError{[]string{token.RPAREN}, token.TEXT}
	noColumnType := SyntaxError{[]string{token.TEXT, token.INT}, token.COMMA}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON}, ""}
	notWithoutNull := SyntaxError{[]string{token.NULL}, token.COMMA}
	notNullWithoutType := SyntaxError{[]string{token.TEXT, token.INT}, token.NOT}
	trailingComma := SyntaxError{[]string{token.IDENT}, token.RPAREN}

	tests := []errorHandlingTestSuite{
		{"CREATE TABLE IF EXISTS tbl(one TEXT);", ifExistsOnCreate.Error()},
		{"CREATE TABLE IF NOT tbl(one TEXT);", ifNotWithoutExists.Error()},
		{"CREATE tbl(one TEXT);", noTableKeyword.Error()},
		{"CREATE TABLE (one TEXT);", noTableName.Error()},
		{"CREATE TABLE tbl one TEXT);", noLeftParen.Error()},
		{"CREATE TABLE tbl (one TEXT;", noRightParen.Error()},
		{"CREATE TABLE tbl (TEXT, two INT);", noColumnName.Error()},
		{"CREATE TABLE tbl (one , two INT);", noColumnType.Error()},
		{"CREATE TABLE tbl (one TEXT, two INT)", noSemicolon.Error()},
		{"CREATE TABLE tbl (one TEXT NOT, two INT);", notWithoutNull.Error()},
		{"CREATE TABLE tbl (one NOT NULL, two INT);", notNullWithoutType.Error()},
		{"CREATE TABLE tbl (one TEXT, two INT, );", trailingComma.Error()},
	}

	runParserErrorHandlingSuite(t, tests)

}

func TestParseCreateDatabaseCommandErrorHandling(t *testing.T) {
	ifExistsOnCreate := SyntaxError{[]string{token.NOT}, token.EXISTS}
	ifNotWithoutExists := SyntaxError{[]string{token.EXISTS}, token.IDENT}
	noDatabaseName := SyntaxError{[]string{token.IDENT}, token.SEMICOLON}
	invalidName := SyntaxError{[]string{token.IDENT}, token.LITERAL}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON}, ""}
	extraToken := SyntaxError{[]string{token.SEMICOLON}, token.LPAREN}
	illegalPeriod := IllegalPeriodInIdentParserError{name: "db.one"}

	tests := []errorHandlingTestSuite{
		{"CREATE DATABASE IF EXISTS db1;", ifExistsOnCreate.Error()},
		{"CREATE DATABASE IF NOT db1;", ifNotWithoutExists.Error()},
		{"CREATE DATABASE ;", noDatabaseName.Error()},
		{"CREATE DATABASE 2;", invalidName.Error()},
		{"CREATE DATABASE db1", noSemicolon.Error()},
		{"CREATE DATABASE db1( one TEXT );", extraToken.Error()},
		{"CREATE DATABASE db.one;", illegalPeriod.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseDropDatabaseCommandErrorHandling(t *testing.T) {
	ifNotExistsOnDrop := SyntaxError{[]string{token.EXISTS}, token.NOT}
	ifWithoutExists := SyntaxError{[]string{token.EXISTS}, token.IDENT}
	noDatabaseName := SyntaxError{[]string{token.IDENT}, token.SEMICOLON}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON}, ""}
	illegalPeriod := IllegalPeriodInIdentParserError{name: "db.one"}

	tests := []errorHandlingTestSuite{
		{"DROP DATABASE IF NOT EXISTS db1;", ifNotExistsOnDrop.Error()},
		{"DROP DATABASE IF db1;", ifWithoutExists.Error()},
		{"DROP DATABASE ;", noDatabaseName.Error()},
		{"DROP DATABASE db1", noSemicolon.Error()},
		{"DROP DATABASE db.one;", illegalPeriod.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseUseCommandErrorHandling(t *testing.T) {
	noDatabaseName := SyntaxError{[]string{token.IDENT}, token.SEMICOLON}
	databaseKeywordInsteadOfName := SyntaxError{[]string{token.IDENT}, token.DATABASE}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON}, ""}
	illegalPeriod := IllegalPeriodInIdentParserError{name: "db.one"}

	tests := []errorHandlingTestSuite{
		{"USE ;", noDatabaseName.Error()},
		{"USE DATABASE db1;", databaseKeywordInsteadOfName.Error()},
		{"USE db1", noSemicolon.Error()},
		{"USE db.one;", illegalPeriod.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseDropCommandErrorHandling(t *testing.T) {
	missingTableKeywordError := SyntaxError{expecting: []string{token.TABLE, token.DATABASE}, got: token.IDENT}
	missingDropKeywordError := SyntaxInvalidCommandError{token.TABLE}
	missingSemicolonError := &SyntaxError{expecting: []string{token.SEMICOLON}, got: ""}
	invalidIdentError := &SyntaxError{expecting: []string{token.IDENT}, got: token.LITERAL}
	ifNotExistsOnDrop := &SyntaxError{expecting: []string{token.EXISTS}, got: token.NOT}
	ifWithoutExists := &SyntaxError{expecting: []string{token.EXISTS}, got: token.IDENT}
	tests := []errorHandlingTestSuite{
		{input: "DROP TABLE IF NOT EXISTS tbl;", expectedError: ifNotExistsOnDrop.Error()},
		{input: "DROP TABLE IF tbl;", expectedError: ifWithoutExists.Error()},
		{input: "DROP table;", expectedError: missingTableKeywordError.Error()},
		{input: "TABLE table;", expectedError: missingDropKeywordError.Error()},
		{input: "DROP TABLE table", expectedError: missingSemicolonError.Error()},
		{input: "DROP TABLE 2;", expectedError: invalidIdentError.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseInsertCommandErrorHandling(t *testing.T) {
	noIntoKeyword := SyntaxError{[]string{token.INTO}, token.IDENT}
	noTableName := SyntaxError{[]string{token.IDENT}, token.VALUES}
	noLeftParen := SyntaxError{[]string{token.LPAREN}, token.APOSTROPHE}
	noValue := SyntaxError{[]string{token.IDENT, token.LITERAL, token.NULL}, token.APOSTROPHE}
	noRightParen := SyntaxError{[]string{token.RPAREN}, token.SEMICOLON}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON}, ""}
	noLeftApostrophe := NoApostropheOnLeftParserError{ident: "hello"}
	noRightApostrophe := NoApostropheOnRightParserError{ident: "hello, 10)"}

	tests := []errorHandlingTestSuite{
		{"INSERT tbl VALUES( 'hello', 10);", noIntoKeyword.Error()},
		{"INSERT INTO VALUES( 'hello', 10);", noTableName.Error()},
		{"INSERT INTO tl VALUES 'hello', 10);", noLeftParen.Error()},
		{"INSERT INTO tl VALUES ('', 10);", noValue.Error()},
		{"INSERT INTO tl VALUES ('hello', 10;", noRightParen.Error()},
		{"INSERT INTO tl VALUES ('hello', 10)", noSemicolon.Error()},
		{"INSERT INTO tl VALUES (hello', 10)", noLeftApostrophe.Error()},
		{"INSERT INTO tl VALUES ('hello, 10)", noRightApostrophe.Error()},
	}

	runParserErrorHandlingSuite(t, tests)

}

func TestParseUpdateCommandErrorHandling(t *testing.T) {
	notableName := SyntaxError{expecting: []string{token.IDENT}, got: token.SEMICOLON}
	noSetKeyword := SyntaxError{expecting: []string{token.SET}, got: token.SEMICOLON}
	noColumnName := SyntaxError{expecting: []string{token.IDENT}, got: token.LITERAL}
	noToKeyword := SyntaxError{expecting: []string{token.TO}, got: token.SEMICOLON}
	noSecondIdentOrLiteralForValue := SyntaxError{expecting: []string{token.IDENT, token.LITERAL, token.NULL}, got: token.SEMICOLON}
	noCommaBetweenValues := SyntaxError{expecting: []string{token.SEMICOLON, token.WHERE}, got: token.IDENT}
	noWhereOrSemicolon := SyntaxError{expecting: []string{token.SEMICOLON, token.WHERE}, got: token.SELECT}
	noLeftApostrophe := NoApostropheOnLeftParserError{ident: "new_value_1"}
	noRightApostrophe := NoApostropheOnRightParserError{ident: "new_value_1"}

	tests := []errorHandlingTestSuite{
		{"UPDATE;", notableName.Error()},
		{"UPDATE table;", noSetKeyword.Error()},
		{"UPDATE table SET 2;", noColumnName.Error()},
		{"UPDATE table SET column_name_1;", noToKeyword.Error()},
		{"UPDATE table SET column_name_1 TO;", noSecondIdentOrLiteralForValue.Error()},
		{"UPDATE table SET column_name_1 TO 2 column_name_1 TO 3;", noCommaBetweenValues.Error()},
		{"UPDATE table SET column_name_1 TO 'new_value_1' SELECT * FROM tbl;", noWhereOrSemicolon.Error()},
		{"UPDATE table SET column_name_1 TO new_value_1'", noLeftApostrophe.Error()},
		{"UPDATE table SET column_name_1 TO 'new_value_1", noRightApostrophe.Error()},
	}

	runParserErrorHandlingSuite(t, tests)

}

func TestParseSelectCommandErrorHandling(t *testing.T) {
	noFromKeyword := SyntaxError{[]string{token.FROM}, token.IDENT}
	noColumns := SyntaxError{[]string{token.ASTERISK, token.IDENT, token.MAX, token.MIN, token.SUM, token.AVG, token.COUNT}, token.FROM}
	noTableName := SyntaxError{[]string{token.IDENT}, token.SEMICOLON}
	noSemicolon := SyntaxError{[]string{token.SEMICOLON, token.WHERE, token.ORDER, token.LIMIT, token.OFFSET, token.JOIN, token.LEFT, token.RIGHT, token.INNER, token.FULL}, ""}
	noAggregateFunctionParenClosure := SyntaxError{[]string{token.RPAREN}, ","}
	noAggregateFunctionLeftParen := SyntaxError{[]string{token.LPAREN}, token.IDENT}
	noFromAfterAsterisk := SyntaxError{[]string{token.FROM}, ","}
	noAsteriskInsideMaxArgument := SyntaxError{[]string{token.IDENT}, "*"}

	tests := []errorHandlingTestSuite{
		{"SELECT column1, column2 tbl;", noFromKeyword.Error()},
		{"SELECT FROM table;", noColumns.Error()},
		{"SELECT column1, column2 FROM ;", noTableName.Error()},
		{"SELECT column1, column2 FROM table", noSemicolon.Error()},
		{"SELECT SUM(column1, column2 FROM table", noAggregateFunctionParenClosure.Error()},
		{"SELECT SUM column1 FROM table", noAggregateFunctionLeftParen.Error()},
		{"SELECT *, colName FROM table", noFromAfterAsterisk.Error()},
		{"SELECT MAX(*) FROM table", noAsteriskInsideMaxArgument.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseWhereCommandErrorHandling(t *testing.T) {
	selectCommandPrefix := "SELECT * FROM tbl "
	noPredecessorError := NoPredecessorParserError{command: token.WHERE}
	noColName := LogicalExpressionParsingError{}
	noLeftAphostrophe := LogicalExpressionParsingError{}
	noOperatorInsideWhereStatementException := LogicalExpressionParsingError{}
	valueIsMissing := SyntaxError{expecting: []string{token.APOSTROPHE, token.IDENT, token.LITERAL, token.NULL}, got: token.SEMICOLON}
	tokenAnd := token.AND
	conjunctionIsMissing := SyntaxError{expecting: []string{token.SEMICOLON, token.ORDER}, got: token.IDENT}
	nextLogicalExpressionIsMissing := LogicalExpressionParsingError{afterToken: &tokenAnd}
	noSemicolon := SyntaxError{expecting: []string{token.SEMICOLON, token.ORDER}, got: ""}
	noLeftParGotSemicolon := SyntaxError{expecting: []string{token.LPAREN}, got: ";"}
	noLeftParGotNumber := SyntaxError{expecting: []string{token.LPAREN}, got: token.LITERAL}
	noComma := SyntaxError{expecting: []string{token.COMMA, token.RPAREN}, got: token.LITERAL}
	anonymitifierInContains := SyntaxError{expecting: []string{token.IDENT}, got: "'one'"}
	noInKeywordException := LogicalExpressionParsingError{}
	noLeftApostropheGoodbye := NoApostropheOnLeftParserError{ident: "goodbye"}
	noLeftApostropheFive := NoApostropheOnLeftParserError{ident: "5"}
	noRightApostropheGoodbye := NoApostropheOnRightParserError{ident: "goodbye"}
	noRightApostropheGoodbyeBigger := NoApostropheOnRightParserError{ident: "goodbye EQUAL two"}
	noRightApostropheFive := NoApostropheOnRightParserError{ident: "5"}

	tests := []errorHandlingTestSuite{
		{"WHERE col1 NOT 'goodbye' OR col2 EQUAL 3;", noPredecessorError.Error()},
		{selectCommandPrefix + "WHERE NOT 'goodbye' OR column2 EQUAL 3;", noColName.Error()},
		{selectCommandPrefix + "WHERE one 'goodbye';", noOperatorInsideWhereStatementException.Error()},
		{selectCommandPrefix + "WHERE one EQUAL;", valueIsMissing.Error()},
		{selectCommandPrefix + "WHERE one EQUAL 5 two NOT 1;", conjunctionIsMissing.Error()},
		{selectCommandPrefix + "WHERE one EQUAL 5 AND;", nextLogicalExpressionIsMissing.Error()},
		{selectCommandPrefix + "WHERE one EQUAL 5 AND two NOT 5", noSemicolon.Error()},
		{selectCommandPrefix + "WHERE one IN ;", noLeftParGotSemicolon.Error()},
		{selectCommandPrefix + "WHERE one IN 5;", noLeftParGotNumber.Error()},
		{selectCommandPrefix + "WHERE one IN (5 6);", noComma.Error()},
		{selectCommandPrefix + "WHERE one IN ('5", noRightApostropheFive.Error()},
		{selectCommandPrefix + "WHERE one IN (5');", noLeftApostropheFive.Error()},
		{selectCommandPrefix + "WHERE 'one' IN (5);", anonymitifierInContains.Error()},
		{selectCommandPrefix + "WHERE one (5, 6);", noInKeywordException.Error()},
		{selectCommandPrefix + "WHERE one EQUAL goodbye';", noLeftApostropheGoodbye.Error()},
		{selectCommandPrefix + "WHERE one EQUAL 'goodbye", noRightApostropheGoodbye.Error()},
		{selectCommandPrefix + "WHERE 'goodbye EQUAL two", noRightApostropheGoodbyeBigger.Error()},
		{selectCommandPrefix + "WHERE goodbye' EQUAL two", noLeftAphostrophe.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseWhereCommandWithLikeErrorHandling(t *testing.T) {
	selectCommandPrefix := "SELECT * FROM tbl "
	patternIsMissing := SyntaxError{expecting: []string{token.APOSTROPHE, token.IDENT, token.LITERAL, token.NULL}, got: token.SEMICOLON}
	noRightApostrophe := NoApostropheOnRightParserError{ident: "J%"}

	tests := []errorHandlingTestSuite{
		{selectCommandPrefix + "WHERE name LIKE;", patternIsMissing.Error()},
		{selectCommandPrefix + "WHERE name NOT LIKE;", patternIsMissing.Error()},
		{selectCommandPrefix + "WHERE name LIKE 'J%", noRightApostrophe.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseOrderByCommandErrorHandling(t *testing.T) {
	selectCommandPrefix := "SELECT * FROM tbl "
	noPredecessorError := NoPredecessorParserError{command: token.ORDER}
	noAscDescError := SyntaxError{expecting: []string{token.ASC, token.DESC}, got: token.SEMICOLON}
	noByKeywordError := SyntaxError{expecting: []string{token.BY}, got: token.IDENT}
	noIdentKeywordError := SyntaxError{expecting: []string{token.IDENT}, got: token.ASC}

	tests := []errorHandlingTestSuite{
		{"ORDER BY column1;", noPredecessorError.Error()},
		{selectCommandPrefix + "ORDER BY column1;", noAscDescError.Error()},
		{selectCommandPrefix + "ORDER  column1 ASC;", noByKeywordError.Error()},
		{selectCommandPrefix + "ORDER BY ASC;", noIdentKeywordError.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseLimitCommandErrorHandling(t *testing.T) {
	selectCommandPrefix := "SELECT * FROM tbl "
	noPredecessorError := NoPredecessorParserError{command: token.LIMIT}
	noLiteralError := SyntaxError{expecting: []string{token.LITERAL}, got: token.SEMICOLON}
	lessThanZeroError := ArithmeticLessThanZeroParserError{variable: "limit"}

	tests := []errorHandlingTestSuite{
		{"LIMIT 5;", noPredecessorError.Error()},
		{selectCommandPrefix + "LIMIT;", noLiteralError.Error()},
		{selectCommandPrefix + "LIMIT -10;", lessThanZeroError.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseOffsetCommandErrorHandling(t *testing.T) {
	selectCommandPrefix := "SELECT * FROM tbl "
	noPredecessorError := NoPredecessorParserError{command: token.OFFSET}
	noLiteralError := SyntaxError{expecting: []string{token.LITERAL}, got: token.IDENT}
	lessThanZeroError := ArithmeticLessThanZeroParserError{variable: "offset"}

	tests := []errorHandlingTestSuite{
		{"OFFSET 5;", noPredecessorError.Error()},
		{selectCommandPrefix + "OFFSET hi;", noLiteralError.Error()},
		{selectCommandPrefix + "OFFSET -10;", lessThanZeroError.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseDeleteCommandErrorHandling(t *testing.T) {
	noFromKeyword := SyntaxError{[]string{token.FROM}, token.IDENT}
	noTableName := SyntaxError{[]string{token.IDENT}, token.WHERE}
	noWhereCommand := SyntaxError{[]string{token.WHERE}, ";"}

	tests := []errorHandlingTestSuite{
		{"DELETE table WHERE TRUE", noFromKeyword.Error()},
		{"DELETE FROM WHERE TRUE;", noTableName.Error()},
		{"DELETE FROM table;", noWhereCommand.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestPeriodInIdentWhileCreatingTableErrorHandling(t *testing.T) {
	illegalPeriodInTableName := IllegalPeriodInIdentParserError{"tab.le"}
	illegalPeriodInColumnName := IllegalPeriodInIdentParserError{"col.umn"}

	tests := []errorHandlingTestSuite{
		{"CREATE TABLE tab.le( one TEXT , two INT);", illegalPeriodInTableName.Error()},
		{"CREATE TABLE table1( col.umn TEXT , two INT);", illegalPeriodInColumnName.Error()},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseSequenceMultipleErrorsHandling(t *testing.T) {
	createWithoutTableKeyword := &SyntaxError{[]string{token.TABLE}, token.IDENT}
	createWithTrailingComma := &SyntaxError{[]string{token.IDENT}, token.RPAREN}
	insertWithoutInto := &SyntaxError{[]string{token.INTO}, token.IDENT}
	createWithoutSemicolon := &SyntaxError{[]string{token.SEMICOLON}, token.INSERT}
	selectWithoutColumns := &SyntaxError{[]string{token.ASTERISK, token.IDENT, token.MAX, token.MIN, token.SUM, token.AVG, token.COUNT}, token.FROM}
	dropWithoutTableName := &SyntaxError{[]string{token.IDENT}, token.SEMICOLON}
	invalidCommand := &SyntaxInvalidCommandError{invalidCommand: token.TABLE}
	whereWithoutPredecessor := &NoPredecessorParserError{command: token.WHERE}
	updateWithoutSet := &SyntaxError{[]string{token.SET}, token.IDENT}
	deleteWithoutWhere := &SyntaxError{[]string{token.WHERE}, token.SEMICOLON}
	updateWithoutSemicolon := &SyntaxError{[]string{token.SEMICOLON, token.WHERE}, token.SELECT}
	selectWithoutColumnsAtSemicolon := &SyntaxError{[]string{token.ASTERISK, token.IDENT, token.MAX, token.MIN, token.SUM, token.AVG, token.COUNT}, token.SEMICOLON}

	tests := []errorHandlingTestSuite{
		{
			"CREATE TBLE tbl1( one TEXT ); CREATE TABLE tbl2( two INT ); CREATE TABLE tbl3( three INT, );",
			errors.Join(createWithoutTableKeyword, createWithTrailingComma).Error(),
		},
		{
			"CREATE tbl( one TEXT ); INSERT tbl VALUES( 'hello' );",
			errors.Join(createWithoutTableKeyword, insertWithoutInto).Error(),
		},
		{
			// Missing semicolon: recovery stops before the next command keyword instead of swallowing it
			"CREATE TABLE tbl( one INT ) INSERT tbl VALUES( 1 );",
			errors.Join(createWithoutSemicolon, insertWithoutInto).Error(),
		},
		{
			"TABLE tbl; WHERE one EQUAL 1; SELECT FROM tbl WHERE one EQUAL 1; DROP TABLE ;",
			errors.Join(invalidCommand, whereWithoutPredecessor, selectWithoutColumns, dropWithoutTableName).Error(),
		},
		{
			"UPDATE tbl one TO 1; SELECT * FROM tbl; DELETE FROM tbl;",
			errors.Join(updateWithoutSet, deleteWithoutWhere).Error(),
		},
		{
			// Recovery stops at the SELECT keyword, so the broken "SELECT;" after it is reported too
			"UPDATE table SET column_name_1 TO 'new_value_1' SELECT;",
			errors.Join(updateWithoutSemicolon, selectWithoutColumnsAtSemicolon).Error(),
		},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseSequenceErrorRecoveryHandling(t *testing.T) {
	createWithoutTableKeyword := &SyntaxError{[]string{token.TABLE}, token.IDENT}
	selectWithoutColumns := &SyntaxError{[]string{token.ASTERISK, token.IDENT, token.MAX, token.MIN, token.SUM, token.AVG, token.COUNT}, token.FROM}
	noAscDesc := &SyntaxError{[]string{token.ASC, token.DESC}, token.SEMICOLON}
	insertNoRightApostrophe := &NoApostropheOnRightParserError{ident: "hello); SELECT * FROM tbl;"}

	// Each input has exactly one broken statement followed by valid ones, so only one error may be reported
	tests := []errorHandlingTestSuite{
		{
			"CREATE TBLE tbl( one INT ); CREATE TABLE tbl( one INT ); INSERT INTO tbl VALUES( 1 ); SELECT * FROM tbl WHERE one EQUAL 1 ORDER BY one ASC LIMIT 1 OFFSET 0;",
			createWithoutTableKeyword.Error(),
		},
		{
			// Clauses of a broken SELECT are skipped, so they don't fail with "can't be used without predecessor"
			"SELECT FROM tbl WHERE one EQUAL 1 ORDER BY one ASC LIMIT 1; SELECT * FROM tbl WHERE one EQUAL 1;",
			selectWithoutColumns.Error(),
		},
		{
			// A broken clause discards the rest of its statement only
			"SELECT * FROM tbl ORDER BY one; DELETE FROM tbl WHERE one EQUAL 1; DROP TABLE tbl;",
			noAscDesc.Error(),
		},
		{
			// An unclosed apostrophe swallows the rest of the input, which yields a single error
			"INSERT INTO tbl VALUES( 'hello); SELECT * FROM tbl;",
			insertNoRightApostrophe.Error(),
		},
	}

	runParserErrorHandlingSuite(t, tests)
}

func TestParseSequenceReturnsNoSequenceOnError(t *testing.T) {
	input := "CREATE TABLE tbl( one INT ); CREATE TBLE tbl2( one INT ); INSERT INTO tbl VALUES( 1 );"
	sequence, err := New(lexer.RunLexer(input)).ParseSequence()

	if err == nil {
		t.Fatalf("Was expecting error from parser but there was none")
	}
	if sequence != nil {
		t.Fatalf("Was expecting no sequence when parsing failed, but got %d commands", len(sequence.Commands))
	}

	var syntaxError *SyntaxError
	if !errors.As(err, &syntaxError) {
		t.Fatalf("Was expecting joined error to unwrap to *SyntaxError, got: %T", err)
	}
}

func runParserErrorHandlingSuite(t *testing.T, suite []errorHandlingTestSuite) {
	for i, test := range suite {
		errorMsg := getErrorMessage(t, test.input, i)

		if errorMsg != test.expectedError {
			t.Fatalf("[%v]Was expecting error: \n\t{%s},\n\tbut it was:\n\t{%s}", i, test.expectedError, errorMsg)
		}
	}
}

func getErrorMessage(t *testing.T, input string, testIndex int) string {
	lexerInstance := lexer.RunLexer(input)
	parserInstance := New(lexerInstance)
	_, err := parserInstance.ParseSequence()

	if err == nil {
		t.Fatalf("[%v]Was expecting error from parser but there was none", testIndex)
	}

	return err.Error()
}
