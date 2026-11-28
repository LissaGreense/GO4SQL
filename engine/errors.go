package engine

import "strconv"

// TableAlreadyExistsError - error thrown when a user tries to create table using name that already
// exists in a database
type TableAlreadyExistsError struct {
	tableName string
}

func (m *TableAlreadyExistsError) Error() string {
	return "table with the name of " + m.tableName + " already exists"
}

// TableDoesNotExistError - error thrown when the user tries to make operation on an unexisting table
type TableDoesNotExistError struct {
	tableName string
}

func (m *TableDoesNotExistError) Error() string {
	return "table with the name of " + m.tableName + " doesn't exist"
}

// DatabaseAlreadyExistsError - error thrown when a user tries to create database using name that already
// exists in the engine
type DatabaseAlreadyExistsError struct {
	databaseName string
}

func (m *DatabaseAlreadyExistsError) Error() string {
	return "database with the name of " + m.databaseName + " already exists"
}

// DatabaseDoesNotExistError - error thrown when the user tries to make operation on an unexisting database
type DatabaseDoesNotExistError struct {
	databaseName string
}

func (m *DatabaseDoesNotExistError) Error() string {
	return "database with the name of " + m.databaseName + " doesn't exist"
}

// NoDatabaseSelectedError - error thrown when the user tries to make operation on a table after the database
// in use has been dropped and no other one has been selected
type NoDatabaseSelectedError struct{}

func (m *NoDatabaseSelectedError) Error() string {
	return "no database selected, choose one with USE or create one with CREATE DATABASE"
}

// ColumnDoesNotExistError - error thrown when the user tries to make operation on an unexisting column
type ColumnDoesNotExistError struct {
	tableName  string
	columnName string
}

func (m *ColumnDoesNotExistError) Error() string {
	return "column with the name of " + m.columnName + " doesn't exist in table " + m.tableName
}

// InvalidNumberOfParametersError - error thrown when user provides invalid number of expected parameters
// (ex. fewer values in insert than defined)
type InvalidNumberOfParametersError struct {
	expectedNumber int
	actualNumber   int
	commandName    string
}

func (m *InvalidNumberOfParametersError) Error() string {
	return "invalid number of parameters in " + m.commandName + " command, should be: " + strconv.Itoa(m.expectedNumber) + ", but got: " + strconv.Itoa(m.actualNumber)
}

// InvalidValueTypeError - error thrown when a user provides value of a different type than expected
type InvalidValueTypeError struct {
	expectedType string
	actualType   string
	commandName  string
}

func (m *InvalidValueTypeError) Error() string {
	return "invalid value type provided in " + m.commandName + " command, expecting: " + m.expectedType + ", got: " + m.actualType
}

// NullValueNotAllowedError - error thrown when a user tries to store NULL in a column declared as NOT NULL
type NullValueNotAllowedError struct {
	columnName  string
	commandName string
}

func (m *NullValueNotAllowedError) Error() string {
	return "NULL value isn't allowed in " + m.commandName + " command for NOT NULL column: " + m.columnName
}

// UnsupportedValueType - error thrown when the engine found unsupported data type to be stored inside
// the columns
type UnsupportedValueType struct {
	variable string
}

func (m *UnsupportedValueType) Error() string {
	return "couldn't map interface to any implementation of it: " + m.variable
}

// UnsupportedOperationTokenError - error thrown when engine found unsupported operation token
// (supported are: AND, OR)
type UnsupportedOperationTokenError struct {
	variable string
}

func (m *UnsupportedOperationTokenError) Error() string {
	return "unsupported operation token has been used: " + m.variable
}

// UnsupportedConditionalTokenError - error thrown when the engine found unsupported conditional token
// inside the expression (supported are: EQUAL, NOT, LIKE, NOT LIKE)
type UnsupportedConditionalTokenError struct {
	variable    string
	commandName string
}

func (m *UnsupportedConditionalTokenError) Error() string {
	return "operation '" + m.variable + "' provided in " + m.commandName + " command isn't allowed"
}

// InvalidLikeOperandError - error thrown when a LIKE/NOT LIKE condition is evaluated against a
// value that isn't TEXT or NULL (ex. an IntegerValue)
type InvalidLikeOperandError struct {
	actualType  string
	commandName string
}

func (m *InvalidLikeOperandError) Error() string {
	return "invalid operand type provided in " + m.commandName + " command for LIKE, expecting: TEXT or NULL, got: " + m.actualType
}

// UnsupportedExpressionTypeError - error thrown when the engine found an unsupported expression type
type UnsupportedExpressionTypeError struct {
	variable    string
	commandName string
}

func (m *UnsupportedExpressionTypeError) Error() string {
	return "unsupported expression has been used in " + m.commandName + "command: " + m.variable
}

// UnsupportedCommandTypeFromParserError - error thrown when the engine found unsupported command
// from parser
type UnsupportedCommandTypeFromParserError struct {
	variable string
}

func (m *UnsupportedCommandTypeFromParserError) Error() string {
	return "unsupported Command detected: " + m.variable
}
