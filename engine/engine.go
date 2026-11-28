package engine

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/LissaGreense/GO4SQL/ast"
	"github.com/LissaGreense/GO4SQL/token"
)

// DefaultDatabaseName - name of the database that exists and is selected when the engine starts
const DefaultDatabaseName = "main"

// DbEngine - holds all databases and remembers which one is currently in use. It is shared between socket
// clients, so access is guarded by mu.
type DbEngine struct {
	Databases       Databases
	currentDatabase string // empty when the database in use has been dropped
	mu              sync.RWMutex
}

// Databases - databases stored in the engine, keyed by name
type Databases map[string]*Database

// Database - named group of tables
type Database struct {
	Tables Tables
}

// Tables - tables stored in a database, keyed by name
type Tables map[string]*Table

// New Return new DbEngine struct with the default database created and selected
func New() *DbEngine {
	engine := &DbEngine{}
	engine.Databases = Databases{DefaultDatabaseName: newDatabase()}
	engine.currentDatabase = DefaultDatabaseName

	return engine
}

func newDatabase() *Database {
	return &Database{Tables: make(Tables)}
}

// CurrentDatabase - Return name of the database in use, or an empty string when none is selected
func (engine *DbEngine) CurrentDatabase() string {
	engine.mu.RLock()
	defer engine.mu.RUnlock()

	return engine.currentDatabase
}

// Evaluate - it takes sequences, map them to specific implementation and then process it in SQL engine.
// Processing stops at the first failing command, then only its error is returned.
func (engine *DbEngine) Evaluate(sequences *ast.Sequence) (string, error) {
	if isReadOnly(sequences) {
		engine.mu.RLock()
		defer engine.mu.RUnlock()
	} else {
		engine.mu.Lock()
		defer engine.mu.Unlock()
	}

	result := ""
	for _, command := range sequences.Commands {
		output, err := engine.evaluateCommand(command)
		if err != nil {
			return "", err
		}
		result += output
	}
	return result, nil
}

// evaluateCommand - Execute a single command and return its output
func (engine *DbEngine) evaluateCommand(command ast.Command) (string, error) {
	var tables Tables
	if isTableCommand(command) {
		var err error
		tables, err = engine.currentTables()
		if err != nil {
			return "", err
		}
	}

	switch mappedCommand := command.(type) {
	case *ast.WhereCommand, *ast.OrderByCommand, *ast.LimitCommand, *ast.OffsetCommand, *ast.JoinCommand:
		return "", nil
	case *ast.CreateDatabaseCommand:
		databaseName := mappedCommand.Name.GetToken().Literal
		if _, exist := engine.Databases[databaseName]; mappedCommand.IfNotExists && exist {
			return "Database '" + databaseName + "' already exists, skipped\n", nil
		}
		if err := engine.createDatabase(mappedCommand); err != nil {
			return "", err
		}
		return "Database '" + databaseName + "' has been created\n" +
			"Database changed to '" + databaseName + "'\n", nil
	case *ast.DropDatabaseCommand:
		databaseName := mappedCommand.Name.GetToken().Literal
		if _, exist := engine.Databases[databaseName]; mappedCommand.IfExists && !exist {
			return "Database '" + databaseName + "' doesn't exist, skipped\n", nil
		}
		if err := engine.dropDatabase(mappedCommand); err != nil {
			return "", err
		}
		return "Database '" + databaseName + "' has been dropped\n", nil
	case *ast.UseCommand:
		if err := engine.useDatabase(mappedCommand); err != nil {
			return "", err
		}
		return "Database changed to '" + mappedCommand.Name.GetToken().Literal + "'\n", nil
	case *ast.CreateCommand:
		tableName := mappedCommand.Name.GetToken().Literal
		if _, exist := tables[tableName]; mappedCommand.IfNotExists && exist {
			return "Table '" + tableName + "' already exists, skipped\n", nil
		}
		if err := engine.createTable(tables, mappedCommand); err != nil {
			return "", err
		}
		return "Table '" + tableName + "' has been created\n", nil
	case *ast.InsertCommand:
		if err := engine.insertIntoTable(tables, mappedCommand); err != nil {
			return "", err
		}
		return "Data Inserted\n", nil
	case *ast.SelectCommand:
		selectOutput, err := engine.getSelectResponse(tables, mappedCommand)
		if err != nil {
			return "", err
		}
		return selectOutput.ToString() + "\n", nil
	case *ast.DeleteCommand:
		if mappedCommand.HasWhereCommand() {
			if err := engine.deleteFromTable(tables, mappedCommand, mappedCommand.WhereCommand); err != nil {
				return "", err
			}
		}
		return "Data from '" + mappedCommand.Name.GetToken().Literal + "' has been deleted\n", nil
	case *ast.DropCommand:
		tableName := mappedCommand.Name.GetToken().Literal
		if _, exist := tables[tableName]; mappedCommand.IfExists && !exist {
			return "Table '" + tableName + "' doesn't exist, skipped\n", nil
		}
		if err := engine.dropTable(tables, mappedCommand); err != nil {
			return "", err
		}
		return "Table '" + tableName + "' has been dropped\n", nil
	case *ast.UpdateCommand:
		if err := engine.updateTable(tables, mappedCommand); err != nil {
			return "", err
		}
		return "Table '" + mappedCommand.Name.GetToken().Literal + "' has been updated\n", nil
	default:
		return "", &UnsupportedCommandTypeFromParserError{variable: fmt.Sprintf("%s", command)}
	}
}

// isReadOnly - Return true when the sequence holds only SELECT commands and their clauses, so it can run
// together with other readers
func isReadOnly(sequences *ast.Sequence) bool {
	for _, command := range sequences.Commands {
		switch command.(type) {
		case *ast.SelectCommand, *ast.WhereCommand, *ast.OrderByCommand, *ast.LimitCommand, *ast.OffsetCommand, *ast.JoinCommand:
			continue
		default:
			return false
		}
	}
	return true
}

// isTableCommand - Return true for commands that operate on tables of the database in use
func isTableCommand(command ast.Command) bool {
	switch command.(type) {
	case *ast.CreateCommand, *ast.InsertCommand, *ast.SelectCommand, *ast.DeleteCommand, *ast.DropCommand, *ast.UpdateCommand:
		return true
	default:
		return false
	}
}

// currentTables - Return tables of the database in use
func (engine *DbEngine) currentTables() (Tables, error) {
	if engine.currentDatabase == "" {
		return nil, &NoDatabaseSelectedError{}
	}
	return engine.Databases[engine.currentDatabase].Tables, nil
}

// createDatabase - initialize new, empty database in engine with specified name and select it
func (engine *DbEngine) createDatabase(command *ast.CreateDatabaseCommand) error {
	databaseName := command.Name.GetToken().Literal
	if _, exist := engine.Databases[databaseName]; exist {
		return &DatabaseAlreadyExistsError{databaseName}
	}

	engine.Databases[databaseName] = newDatabase()
	engine.currentDatabase = databaseName
	return nil
}

// dropDatabase - Drop database with given name together with all of its tables. When it was the database
// in use, no database is selected afterwards.
func (engine *DbEngine) dropDatabase(command *ast.DropDatabaseCommand) error {
	databaseName := command.Name.GetToken().Literal
	if _, exist := engine.Databases[databaseName]; !exist {
		return &DatabaseDoesNotExistError{databaseName}
	}

	delete(engine.Databases, databaseName)
	if engine.currentDatabase == databaseName {
		engine.currentDatabase = ""
	}
	return nil
}

// useDatabase - Select database with given name as the one table commands operate on
func (engine *DbEngine) useDatabase(command *ast.UseCommand) error {
	databaseName := command.Name.GetToken().Literal
	if _, exist := engine.Databases[databaseName]; !exist {
		return &DatabaseDoesNotExistError{databaseName}
	}

	engine.currentDatabase = databaseName
	return nil
}

// getSelectResponse - processes a SELECT query represented by the ast.SelectCommand and applies a pipeline of
// transformations based on options applied to ast.SelectCommand
func (engine *DbEngine) getSelectResponse(tables Tables, selectCommand *ast.SelectCommand) (*Table, error) {
	var table *Table
	var err error

	if selectCommand.HasJoinCommand() {
		table, err = engine.joinTables(tables, selectCommand.JoinCommand, selectCommand.Name.Token.Literal)
	} else {
		var exists bool
		table, exists = tables[selectCommand.Name.Token.Literal]
		if !exists {
			return nil, &TableDoesNotExistError{selectCommand.Name.Token.Literal}
		}
	}

	if err != nil {
		return nil, err
	}

	processor := NewSelectProcessor(engine, selectCommand)

	// Build the transformation pipeline using the builder pattern
	if selectCommand.HasOrderByCommand() {
		processor.WithOrderByClause()
	}

	if selectCommand.HasWhereCommand() {
		processor.WithWhereClause()
	}

	// If no WHERE or ORDER BY, the vanilla select (projection) is applied first.
	// Otherwise, WHERE/ORDER BY are applied, and then the projection happens within them (handled by their respective transformers).
	if !selectCommand.HasOrderByCommand() && !selectCommand.HasWhereCommand() {
		processor.WithVanillaSelectClause()
	}

	if selectCommand.HasOffsetCommand() || selectCommand.HasLimitCommand() {
		processor.WithOffsetLimitClause()
	}

	if selectCommand.HasDistinct {
		processor.WithDistinctClause()
	}

	return processor.Process(table)
}

// createTable - initialize new table in engine with specified name
func (engine *DbEngine) createTable(tables Tables, command *ast.CreateCommand) error {
	_, exist := tables[command.Name.Token.Literal]

	if exist {
		return &TableAlreadyExistsError{command.Name.Token.Literal}
	}

	tables[command.Name.Token.Literal] = &Table{Columns: []*Column{}}
	for _, columnDefinition := range command.Columns {
		tables[command.Name.Token.Literal].Columns = append(tables[command.Name.Token.Literal].Columns,
			&Column{
				Type:      columnDefinition.Type,
				IsNotNull: columnDefinition.IsNotNull,
				Values:    make([]ValueInterface, 0),
				Name:      columnDefinition.Name,
			})
	}
	return nil
}

func (engine *DbEngine) updateTable(tables Tables, command *ast.UpdateCommand) error {
	table, exists := tables[command.Name.Token.Literal]
	if !exists {
		return &TableDoesNotExistError{command.Name.Token.Literal}
	}

	columnIndices := make(map[string]int, len(table.Columns))
	for i, col := range table.Columns {
		columnIndices[col.Name] = i
	}

	// Resolve all SET columns before checking WHERE/NOT NULL, so a missing column is always
	// reported first, regardless of command.Changes' random map iteration order.
	type change struct {
		index int
		value ast.Anonymitifier
	}

	changes := make([]change, 0, len(command.Changes))
	for colToken, newValue := range command.Changes {
		colName := colToken.Literal
		colIndex, ok := columnIndices[colName]
		if !ok {
			return &ColumnDoesNotExistError{
				tableName:  command.Name.Token.Literal,
				columnName: colName,
			}
		}
		changes = append(changes, change{index: colIndex, value: newValue})
	}

	matchingRowIndices := make([]int, 0)
	for rowIndex := 0; rowIndex < len(table.Columns[0].Values); rowIndex++ {
		if command.HasWhereCommand() {
			matches, err := isFulfillingFilters(getRow(table, rowIndex), command.WhereCommand.Expression, command.WhereCommand.Token.Literal)
			if err != nil {
				return err
			}
			if !matches {
				continue
			}
		}
		matchingRowIndices = append(matchingRowIndices, rowIndex)
	}

	// Validate before mutating so a rejected UPDATE leaves the table untouched.
	for _, change := range changes {
		column := table.Columns[change.index]
		if len(matchingRowIndices) > 0 && column.IsNotNull && change.value.GetToken().Type == token.NULL {
			return &NullValueNotAllowedError{columnName: column.Name, commandName: command.Token.Literal}
		}
	}

	for _, rowIndex := range matchingRowIndices {
		for _, change := range changes {
			val, err := getInterfaceValue(change.value.GetToken())
			if err != nil {
				return err
			}
			table.Columns[change.index].Values[rowIndex] = val
		}
	}

	return nil
}

// insertIntoTable - Insert row of values into the table
func (engine *DbEngine) insertIntoTable(tables Tables, command *ast.InsertCommand) error {
	table, exist := tables[command.Name.Token.Literal]
	if !exist {
		return &TableDoesNotExistError{command.Name.Token.Literal}
	}

	columns := table.Columns

	if len(command.Values) != len(columns) {
		return &InvalidNumberOfParametersError{
			expectedNumber: len(columns),
			actualNumber:   len(command.Values),
			commandName:    command.Token.Literal,
		}
	}

	// Validate every value before appending so a rejected INSERT doesn't leave a partial row
	interfaceValues := make([]ValueInterface, len(columns))
	for i := range columns {
		expectedToken := tokenMapper(columns[i].Type.Type)
		colValueType := command.Values[i].Type

		if colValueType == token.NULL {
			if columns[i].IsNotNull {
				return &NullValueNotAllowedError{columnName: columns[i].Name, commandName: command.Token.Literal}
			}
		} else if expectedToken != colValueType {
			return &InvalidValueTypeError{
				expectedType: string(expectedToken),
				actualType:   string(colValueType),
				commandName:  command.Token.Literal,
			}
		}
		interfaceValue, err := getInterfaceValue(command.Values[i])
		if err != nil {
			return err
		}
		interfaceValues[i] = interfaceValue
	}
	for i := range columns {
		columns[i].Values = append(columns[i].Values, interfaceValues[i])
	}
	return nil
}

func (engine *DbEngine) selectFromProvidedTable(command *ast.SelectCommand, table *Table) (*Table, error) {
	columns := table.Columns

	wantedColumnNames := make([]string, 0)
	if command.AggregateFunctionAppears() {
		selectedTable := &Table{Columns: make([]*Column, 0)}

		for i := 0; i < len(command.Space); i++ {
			col := &Column{}
			var columnValues []ValueInterface
			var columnType token.Token
			currentSpace := command.Space[i]

			if currentSpace.ColumnName.Type == token.ASTERISK && currentSpace.AggregateFunc.Type == token.COUNT {
				if len(columns) > 0 {
					columnValues = columns[0].Values
				}
			} else {
				sourceColumn, err := getSourceColumn(currentSpace.ColumnName.Literal, columns)
				if err != nil {
					return nil, err
				}
				columnValues = sourceColumn.Values
				columnType = sourceColumn.Type
			}

			if currentSpace.ContainsAggregateFunc() {
				col.Name = fmt.Sprintf("%s(%s)", currentSpace.AggregateFunc.Literal,
					currentSpace.ColumnName.Literal)
				col.Type = evaluateColumnTypeOfAggregateFunc(currentSpace, columnType)
				aggregatedValue, err := aggregateColumnContent(currentSpace, columnValues, columnType)
				if err != nil {
					return nil, err
				}
				col.Values = []ValueInterface{aggregatedValue}
			} else {
				col.Name = currentSpace.ColumnName.Literal
				col.Type = columnType
				col.Values = []ValueInterface{NullValue{}}
				if len(columnValues) > 0 {
					col.Values[0] = columnValues[0]
				}
			}
			selectedTable.Columns = append(selectedTable.Columns, col)
		}
		return selectedTable, nil
	} else if command.Space[0].ColumnName.Type == token.ASTERISK {
		for i := 0; i < len(columns); i++ {
			wantedColumnNames = append(wantedColumnNames, columns[i].Name)
		}
		return extractColumnContent(columns, &wantedColumnNames, command.Name.GetToken().Literal)
	} else {
		for i := 0; i < len(command.Space); i++ {
			wantedColumnNames = append(wantedColumnNames, command.Space[i].ColumnName.Literal)
		}
		return extractColumnContent(columns, unique(wantedColumnNames), command.Name.GetToken().Literal)
	}
}

func getSourceColumn(columnName string, columns []*Column) (*Column, error) {
	wantedColumnName := []string{columnName}
	columnContent, err := extractColumnContent(columns, &wantedColumnName, "")
	if err != nil {
		return nil, err
	}
	return columnContent.Columns[0], nil
}

func evaluateColumnTypeOfAggregateFunc(space ast.Space, columnType token.Token) token.Token {
	if space.AggregateFunc.Type == token.MIN ||
		space.AggregateFunc.Type == token.MAX {
		return columnType
	}
	return token.Token{Type: token.INT, Literal: "INT"}
}

func aggregateColumnContent(space ast.Space, columnValues []ValueInterface, columnType token.Token) (ValueInterface, error) {
	if space.AggregateFunc.Type == token.COUNT {
		return getCount(space, columnValues)
	}
	if len(columnValues) == 0 {
		return NullValue{}, nil
	}
	switch space.AggregateFunc.Type {
	case token.MAX:
		return getMax(columnValues)
	case token.MIN:
		return getMin(columnValues)
	case token.SUM:
		return getSum(columnValues, columnType)
	default:
		return getAvg(columnValues, columnType)
	}
}

func getCount(space ast.Space, columnValues []ValueInterface) (*IntegerValue, error) {
	if space.ColumnName.Type == token.ASTERISK {
		return &IntegerValue{Value: len(columnValues)}, nil
	}
	return &IntegerValue{Value: countNonNull(columnValues)}, nil
}

func countNonNull(columnValues []ValueInterface) int {
	count := 0
	for _, value := range columnValues {
		if value.GetType() != NullType {
			count++
		}
	}
	return count
}

func getAvg(columnValues []ValueInterface, columnType token.Token) (ValueInterface, error) {
	sum, err := getSum(columnValues, columnType)
	if err != nil {
		return nil, err
	}

	nonNullCount := countNonNull(columnValues)
	nothingToAverage := sum.GetType() == NullType || nonNullCount == 0
	if nothingToAverage {
		return sum, nil
	}

	sumAsInt, err := valueToInt(sum)
	if err != nil {
		return nil, err
	}
	return &IntegerValue{Value: sumAsInt / nonNullCount}, nil
}

func getSum(columnValues []ValueInterface, columnType token.Token) (ValueInterface, error) {
	if columnType.Type == token.TEXT {
		return &IntegerValue{Value: 0}, nil
	}
	sum := 0
	hasValue := false
	for _, value := range columnValues {
		if value.GetType() == NullType {
			continue
		}
		num, err := valueToInt(value)
		if err != nil {
			return nil, err
		}
		sum += num
		hasValue = true
	}
	if !hasValue {
		return NullValue{}, nil
	}
	return &IntegerValue{Value: sum}, nil
}

func valueToInt(value ValueInterface) (int, error) {
	return strconv.Atoi(value.ToString())
}

// deleteFromTable - Delete all rows of data from table that match given condition
func (engine *DbEngine) deleteFromTable(tables Tables, deleteCommand *ast.DeleteCommand, whereCommand *ast.WhereCommand) error {
	table, exist := tables[deleteCommand.Name.Token.Literal]

	if !exist {
		return &TableDoesNotExistError{deleteCommand.Name.Token.Literal}
	}

	newTable, err := engine.getFilteredTable(table, whereCommand, true, deleteCommand.Name.Token.Literal)

	if err != nil {
		return err
	}
	tables[deleteCommand.Name.Token.Literal] = newTable

	return nil
}

// dropTable - Drop table with given name
func (engine *DbEngine) dropTable(tables Tables, dropCommand *ast.DropCommand) error {
	_, exist := tables[dropCommand.Name.GetToken().Literal]

	if !exist {
		return &TableDoesNotExistError{dropCommand.Name.GetToken().Literal}
	}

	delete(tables, dropCommand.Name.GetToken().Literal)
	return nil
}

func (engine *DbEngine) getSortedTable(orderByCommand *ast.OrderByCommand, table *Table, copyOfTable *Table, tableName string) (*Table, error) {
	sortPatterns := orderByCommand.SortPatterns

	columnNames := make([]string, 0)
	for _, sortPattern := range sortPatterns {
		columnNames = append(columnNames, sortPattern.ColumnName.Literal)
	}

	missingColName := engine.getMissingColumnName(columnNames, table)
	if missingColName != "" {
		return nil, &ColumnDoesNotExistError{
			tableName:  tableName,
			columnName: missingColName,
		}
	}

	rows := MapTableToRows(table).rows

	slices.SortStableFunc(rows, func(a, b map[string]ValueInterface) int {
		for _, sortPattern := range sortPatterns {
			columnToSort := sortPattern.ColumnName.Literal
			c := compareValues(a[columnToSort], b[columnToSort])
			if sortPattern.Order.Type == token.DESC {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})

	for _, row := range rows {
		for _, newColumn := range copyOfTable.Columns {
			value := row[newColumn.Name]
			newColumn.Values = append(newColumn.Values, value)
		}
	}
	return copyOfTable, nil
}

func (engine *DbEngine) getMissingColumnName(columnNames []string, table *Table) string {
	for _, columnName := range columnNames {
		exists := false
		for _, column := range table.Columns {
			if column.Name == columnName {
				exists = true
				break
			}
		}
		if !exists {
			return columnName
		}
	}
	return ""
}

func (engine *DbEngine) getFilteredTable(table *Table, whereCommand *ast.WhereCommand, negation bool, tableName string) (*Table, error) {
	filteredTable := getCopyOfTableWithoutRows(table)

	identifiers := whereCommand.Expression.GetIdentifiers()
	columnNames := make([]string, 0)
	for _, identifier := range identifiers {
		columnNames = append(columnNames, identifier.Token.Literal)
	}
	missingColumnName := engine.getMissingColumnName(columnNames, table)
	if missingColumnName != "" {
		return nil, &ColumnDoesNotExistError{tableName: tableName, columnName: missingColumnName}
	}

	for _, row := range MapTableToRows(table).rows {
		fulfilledFilters, err := isFulfillingFilters(row, whereCommand.Expression, whereCommand.Token.Literal)
		if err != nil {
			return nil, err
		}

		if xor(fulfilledFilters, negation) {
			for _, filteredColumn := range filteredTable.Columns {
				value := row[filteredColumn.Name]
				filteredColumn.Values = append(filteredColumn.Values, value)
			}
		}
	}
	return filteredTable, nil
}

func (engine *DbEngine) joinTables(tables Tables, joinCommand *ast.JoinCommand, leftTableName string) (*Table, error) {
	leftTable, exist := tables[leftTableName]
	leftTablePrefix := leftTableName + "."
	if !exist {
		return nil, &TableDoesNotExistError{leftTableName}
	}

	rightTableName := joinCommand.Name.Token.Literal
	rightTablePrefix := rightTableName + "."
	rightTable, exist := tables[rightTableName]
	if !exist {
		return nil, &TableDoesNotExistError{rightTableName}
	}

	joinedTable := &Table{Columns: []*Column{}}

	addColumnsWithPrefix(joinedTable, leftTable.Columns, leftTablePrefix)
	addColumnsWithPrefix(joinedTable, rightTable.Columns, rightTablePrefix)

	leftTableWithAddedPrefix := leftTable.getTableCopyWithAddedPrefixToColumnNames(leftTablePrefix)
	rightTableWithAddedPrefix := rightTable.getTableCopyWithAddedPrefixToColumnNames(rightTablePrefix)
	var unmatchedRightRows = make(map[int]bool)

	for leftRowIndex := 0; leftRowIndex < len(leftTable.Columns[0].Values); leftRowIndex++ {
		joinedRowLeft := getRow(leftTableWithAddedPrefix, leftRowIndex)
		leftRowMatches := false

		for rightRowIndex := 0; rightRowIndex < len(rightTable.Columns[0].Values); rightRowIndex++ {
			joinedRowRight := getRow(rightTableWithAddedPrefix, rightRowIndex)
			maps.Copy(joinedRowRight, joinedRowLeft)

			fulfilledFilters, err := isFulfillingFilters(joinedRowRight, joinCommand.Expression, joinCommand.Token.Literal)
			if err != nil {
				return nil, err
			}

			isLastLeftRow := leftRowIndex == len(leftTable.Columns[0].Values)-1

			if fulfilledFilters {
				for colIndex, column := range joinedTable.Columns {
					joinedTable.Columns[colIndex].Values = append(joinedTable.Columns[colIndex].Values, joinedRowRight[column.Name])
				}
				leftRowMatches, unmatchedRightRows[rightRowIndex] = true, true
			} else if isLastLeftRow && joinCommand.ShouldTakeRightSide() && !unmatchedRightRows[rightRowIndex] {
				joinedRowRight = getRow(rightTableWithAddedPrefix, rightRowIndex)
				aggregateRowIntoJoinTable(leftTableWithAddedPrefix, joinedRowRight, joinedTable)
			}
		}

		if joinCommand.ShouldTakeLeftSide() && !leftRowMatches {
			aggregateRowIntoJoinTable(rightTableWithAddedPrefix, joinedRowLeft, joinedTable)
		}
	}

	return joinedTable, nil
}

func aggregateRowIntoJoinTable(tableWithAddedPrefix *Table, joinedRow map[string]ValueInterface, joinedTable *Table) {
	joinedEmptyRow := getEmptyRow(tableWithAddedPrefix)
	maps.Copy(joinedRow, joinedEmptyRow)
	for colIndex, column := range joinedTable.Columns {
		joinedTable.Columns[colIndex].Values = append(joinedTable.Columns[colIndex].Values, joinedRow[column.Name])
	}
}

func addColumnsWithPrefix(finalTable *Table, columnsToAdd []*Column, prefix string) {
	for _, column := range columnsToAdd {
		finalTable.Columns = append(finalTable.Columns,
			&Column{
				Type:   column.Type,
				Values: make([]ValueInterface, 0),
				Name:   prefix + column.Name,
			})
	}
}

func xor(fulfilledFilters bool, negation bool) bool {
	return (fulfilledFilters || negation) && !(fulfilledFilters && negation)
}

func getCopyOfTableWithoutRows(table *Table) *Table {
	filteredTable := &Table{Columns: []*Column{}}

	for _, column := range table.Columns {
		filteredTable.Columns = append(filteredTable.Columns,
			&Column{
				Type:      column.Type,
				IsNotNull: column.IsNotNull,
				Values:    make([]ValueInterface, 0),
				Name:      column.Name,
			})
	}
	return filteredTable
}

func isFulfillingFilters(row map[string]ValueInterface, expressionTree ast.Expression, commandName string) (bool, error) {
	switch mappedExpression := expressionTree.(type) {
	case *ast.OperationExpression:
		return processOperationExpression(row, mappedExpression, commandName)
	case *ast.BooleanExpression:
		return processBooleanExpression(mappedExpression), nil
	case *ast.ConditionExpression:
		return processConditionExpression(row, mappedExpression, commandName)
	case *ast.ContainExpression:
		return processContainExpression(row, mappedExpression)

	default:
		return false, &UnsupportedExpressionTypeError{commandName: commandName, variable: fmt.Sprintf("%s", mappedExpression)}
	}
}

func processConditionExpression(row map[string]ValueInterface, conditionExpression *ast.ConditionExpression, commandName string) (bool, error) {
	valueLeft, err := getTifierValue(conditionExpression.Left, row)
	if err != nil {
		return false, err
	}

	valueRight, err := getTifierValue(conditionExpression.Right, row)
	if err != nil {
		return false, err
	}

	switch conditionExpression.Condition.Type {
	case token.EQUAL:
		return valueLeft.IsEqual(valueRight), nil
	case token.NOT:
		return !(valueLeft.IsEqual(valueRight)), nil
	case token.LIKE:
		matched, err := matchesLikePattern(valueLeft, valueRight, commandName)
		if err != nil {
			return false, err
		}
		return matched != conditionExpression.Negated, nil
	default:
		return false, &UnsupportedConditionalTokenError{variable: conditionExpression.Condition.Literal, commandName: commandName}
	}
}

// matchesLikePattern - Return true if valueLeft matches the SQL LIKE pattern held by valueRight.
//
// Both operands are restricted to TEXT or NULL values: a NULL operand (on either side) never
// matches, while an IntegerValue operand is rejected with InvalidLikeOperandError.
func matchesLikePattern(valueLeft ValueInterface, valueRight ValueInterface, commandName string) (bool, error) {
	left, leftIsNull, err := likeOperandString(valueLeft, commandName)
	if err != nil {
		return false, err
	}
	right, rightIsNull, err := likeOperandString(valueRight, commandName)
	if err != nil {
		return false, err
	}
	if leftIsNull || rightIsNull {
		return false, nil
	}

	return regexp.MatchString(likePatternToRegex(right), left)
}

// likeOperandString - Validate and unwrap a LIKE operand: NULL is reported via isNull (never an
// error), anything other than NULL/StringValue is rejected with InvalidLikeOperandError.
func likeOperandString(value ValueInterface, commandName string) (str string, isNull bool, err error) {
	if _, isNull := value.(NullValue); isNull {
		return "", true, nil
	}
	stringValue, isString := value.(StringValue)
	if !isString {
		return "", false, &InvalidLikeOperandError{actualType: value.GetType().String(), commandName: commandName}
	}
	return stringValue.Value, false, nil
}

// likePatternToRegex - Convert a SQL LIKE pattern into an anchored Go regular expression.
// (?s) makes . match newlines too, so % and _ can match across multiline TEXT values.
func likePatternToRegex(pattern string) string {
	escaped := regexp.QuoteMeta(pattern)
	escaped = strings.ReplaceAll(escaped, "%", ".*")
	escaped = strings.ReplaceAll(escaped, "_", ".")
	return "(?s)^" + escaped + "$"
}

func processContainExpression(row map[string]ValueInterface, containExpression *ast.ContainExpression) (bool, error) {
	valueLeft, err := getTifierValue(containExpression.Left, row)
	if err != nil {
		return false, err
	}

	result, err := ifValueInterfaceInArray(containExpression.Right, valueLeft)

	if containExpression.Contains {
		return result, err
	}

	return !result, err
}

func ifValueInterfaceInArray(array []ast.Anonymitifier, valueLeft ValueInterface) (bool, error) {
	for _, expectedValue := range array {
		value, err := getInterfaceValue(expectedValue.Token)
		if err != nil {
			return false, err
		}
		if value.IsEqual(valueLeft) {
			return true, nil
		}
	}
	return false, nil
}

func processOperationExpression(row map[string]ValueInterface, operationExpression *ast.OperationExpression, commandName string) (bool, error) {
	if operationExpression.Operation.Type == token.AND {
		left, err := isFulfillingFilters(row, operationExpression.Left, commandName)
		if !left {
			return left, err
		}
		right, err := isFulfillingFilters(row, operationExpression.Right, commandName)

		return right, err
	}

	if operationExpression.Operation.Type == token.OR {
		left, err := isFulfillingFilters(row, operationExpression.Left, commandName)
		if left {
			return left, err
		}
		right, err := isFulfillingFilters(row, operationExpression.Right, commandName)

		return right, err
	}

	return false, &UnsupportedOperationTokenError{operationExpression.Operation.Literal}
}

func processBooleanExpression(booleanExpression *ast.BooleanExpression) bool {
	if booleanExpression.Boolean.Literal == token.TRUE {
		return true
	}
	return false
}

func getTifierValue(tifier ast.Tifier, row map[string]ValueInterface) (ValueInterface, error) {
	switch mappedTifier := tifier.(type) {
	case ast.Identifier:
		value, ok := row[mappedTifier.GetToken().Literal]
		if ok == false {
			return nil, &ColumnDoesNotExistError{tableName: "", columnName: mappedTifier.GetToken().Literal}
		}
		return value, nil
	case ast.Anonymitifier:
		return getInterfaceValue(mappedTifier.GetToken())
	default:
		return nil, &UnsupportedValueType{tifier.GetToken().Literal}
	}
}
