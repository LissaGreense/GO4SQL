package engine

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"testing"

	"github.com/LissaGreense/GO4SQL/ast"
	"github.com/LissaGreense/GO4SQL/lexer"
	"github.com/LissaGreense/GO4SQL/parser"
	"github.com/LissaGreense/GO4SQL/token"
)

func TestCreate(t *testing.T) {
	simpleCreateCase := engineDBContentTestSuite{
		inputs:             []string{"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );"},
		expectedTableNames: []string{"tb1"},
	}

	simpleCreateCase.runTestSuite(t)

	multiplyCreationCase := engineDBContentTestSuite{
		inputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
			"CREATE TABLE tb2( one TEXT, two INT, three INT, four TEXT );",
		},
		expectedTableNames: []string{"tb1", "tb2"},
	}

	multiplyCreationCase.runTestSuite(t)

}

func TestDrop(t *testing.T) {
	simpleDropCase := engineDBContentTestSuite{
		inputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
			"DROP TABLE tb1;",
		},
		expectedTableNames: []string{},
	}
	simpleDropCase.runTestSuite(t)
}

func TestCreateIfNotExists(t *testing.T) {
	// tb2 only exists if the first statement didn't error, since the suite ignores Evaluate's error.
	createsMissingTableCase := engineDBContentTestSuite{
		inputs: []string{
			"CREATE TABLE IF NOT EXISTS tb1( one TEXT );",
			"CREATE TABLE tb2( one TEXT );",
		},
		expectedTableNames: []string{"tb1", "tb2"},
	}
	createsMissingTableCase.runTestSuite(t)

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello', 1 );",
			"CREATE TABLE IF NOT EXISTS tb1( other TEXT );",
		},
		selectInput: "SELECT * FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"hello", "1"},
		},
	}
	engineTestSuite.runTestSuite(t)
}

func TestDropIfExists(t *testing.T) {
	dropsExistingTableCase := engineDBContentTestSuite{
		inputs: []string{
			"CREATE TABLE tb1( one TEXT );",
			"DROP TABLE IF EXISTS tb1;",
		},
		expectedTableNames: []string{},
	}
	dropsExistingTableCase.runTestSuite(t)

	// The suite ignores Evaluate's error, but an error here would abort the sequence before tb2 is created.
	skipsMissingTableCase := engineDBContentTestSuite{
		inputs: []string{
			"DROP TABLE IF EXISTS tb1;",
			"CREATE TABLE tb2( one TEXT );",
		},
		expectedTableNames: []string{"tb2"},
	}
	skipsMissingTableCase.runTestSuite(t)
}

func TestSelectCommand(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, NULL  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	NULL, 	33,	'e'  );",
		},
		selectInput: "SELECT * FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "2", "22", "NULL"},
			{"byebye", "NULL", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithColumnNamesCommand(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "2", "22", "w"},
			{"byebye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereEqual(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one EQUAL 'hello';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereNotEqual(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	NULL, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE three NOT NULL;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"byebye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereContains(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	NULL, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE three IN (11, NULL, 67);",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "2", "NULL", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereNotContains(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one NOTIN ('hello', 'byebye', 'youAreTheBest');",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereContainsButResponseIsEmpty(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one IN ('I', 'dont', 'exist', 'anymore');",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereNotContainsButResponseIsEmpty(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE two NOTIN (1, 2, 3, 4);",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikePrefix(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE 'he%';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeSuffix(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE '%bye';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"goodbye", "2", "22", "w"},
			{"byebye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeContains(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE '%ood%';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeSingleCharWildcard(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'hallo', 	2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE 'h_llo';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"hallo", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeIsCaseSensitive(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'HELLO',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'hello', 	2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE 'hello';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeOnNullValueDoesNotMatch(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( NULL, 		2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE '%';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereNotLike(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one NOT LIKE '%bye';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereNotLikeOnNullValueMatches(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( NULL, 		2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one NOT LIKE '%';",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"NULL", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeCombinedWithAndOr(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE '%bye' AND two EQUAL 3;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"byebye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeAgainstNullPattern(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE NULL;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLikeAgainstColumnPattern(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'hel%'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'by%'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'he%'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 WHERE one LIKE four;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "hel%"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestJoinOnLikeCondition(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE books( title TEXT);",
			"CREATE TABLE authors( title_pattern TEXT, name TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO books VALUES('Fire and Ash');",
			"INSERT INTO books VALUES('Earthbound');",
			"INSERT INTO authors VALUES('Fire%', 'Alissa Ireneus');",
			"INSERT INTO authors VALUES('Earth%', 'Reynold Boyka');",
		},
		selectInput: "SELECT books.title, authors.name FROM books JOIN authors ON books.title LIKE authors.title_pattern;",
		expectedOutput: [][]string{
			{"books.title", "authors.name"},
			{"Fire and Ash", "Alissa Ireneus"},
			{"Earthbound", "Reynold Boyka"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereLikeMatchesAcrossNewlines guards against a regression where % and _
// failed to match text containing newlines, since Go's regexp "." excludes "\n" by default.
func TestSelectWithWhereLikeMatchesAcrossNewlines(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE poems( title TEXT, verse TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO poems VALUES( 'Long', 'Roses are red\nviolets are blue' );",
			"INSERT INTO poems VALUES( 'Short', 'Roses are red' );",
		},
		selectInput: "SELECT title FROM poems WHERE verse LIKE '%blue';",
		expectedOutput: [][]string{
			{"title"},
			{"Long"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereLikeTreatsRegexMetacharactersAsLiteral guards against a regression where
// pattern characters that are also regex metacharacters (ex. ".") leak through as regex syntax
// instead of being escaped, which would let 'a.c' wrongly match 'abc'.
func TestSelectWithWhereLikeTreatsRegexMetacharactersAsLiteral(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a.c' );",
			"INSERT INTO tb1 VALUES( 'abc' );",
		},
		selectInput: "SELECT one FROM tb1 WHERE one LIKE 'a.c';",
		expectedOutput: [][]string{
			{"one"},
			{"a.c"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereLikeMatchesWholeValueOnly guards against a regression where LIKE matched a
// prefix/substring instead of the whole value, which would let 'hello' wrongly match 'hellox'.
func TestSelectWithWhereLikeMatchesWholeValueOnly(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello' );",
			"INSERT INTO tb1 VALUES( 'hellox' );",
		},
		selectInput: "SELECT one FROM tb1 WHERE one LIKE 'hello';",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereLikeUnderscoreMatchesExactlyOneChar guards against a regression where "_"
// matched more than one character, which would let 'h_llo' wrongly match 'heello'.
func TestSelectWithWhereLikeUnderscoreMatchesExactlyOneChar(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello' );",
			"INSERT INTO tb1 VALUES( 'heello' );",
		},
		selectInput: "SELECT one FROM tb1 WHERE one LIKE 'h_llo';",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereLikePercentMatchesEmptySuffix checks that "%" can match zero characters,
// so 'hel%' matches 'hel' itself and not just values with extra trailing characters.
func TestSelectWithWhereLikePercentMatchesEmptySuffix(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hel' );",
			"INSERT INTO tb1 VALUES( 'help' );",
			"INSERT INTO tb1 VALUES( 'xyz' );",
		},
		selectInput: "SELECT one FROM tb1 WHERE one LIKE 'hel%';",
		expectedOutput: [][]string{
			{"one"},
			{"hel"},
			{"help"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// TestSelectWithWhereNotLikeAgainstNullPatternMatchesAllRows is a stronger check than a plain
// "LIKE NULL matches nothing" test: that one would still pass even without the right-hand NULL
// check, since an ordinary non-matching pattern also naturally returns zero rows. Asserting that
// NOT LIKE NULL returns every row (regardless of how little each value resembles "NULL") actually
// exercises the right-hand NULL short-circuit.
func TestSelectWithWhereNotLikeAgainstNullPatternMatchesAllRows(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello' );",
			"INSERT INTO tb1 VALUES( 'goodbye' );",
		},
		selectInput: "SELECT one FROM tb1 WHERE one NOT LIKE NULL;",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
			{"goodbye"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestUpdateWithWhereLike(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello', 1 );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2 );",
			"UPDATE tb1 SET two TO 99 WHERE one LIKE '%bye';",
		},
		selectInput: "SELECT one, two FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"hello", "1"},
			{"goodbye", "99"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestDeleteWithWhereNotLike(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello', 1 );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2 );",
			"DELETE FROM tb1 WHERE one NOT LIKE '%bye';",
		},
		selectInput: "SELECT one, two FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"goodbye", "2"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLogicalOperationAnd(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', NULL, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 3, 	33,	'e'  );",
		},
		selectInput: "SELECT * FROM tb1 WHERE one EQUAL 'goodbye' AND two NOT NULL;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"goodbye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLogicalOperationOR(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 3, 	33,	'e'  );",
		},
		selectInput: "SELECT * FROM tb1 WHERE one NOT 'goodbye' OR two EQUAL 3;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereLogicalOperationOROperationAND(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 3, 	33,	NULL  );",
		},
		selectInput: "SELECT * FROM tb1 WHERE one NOT 'goodbye' OR two IN (3) AND four EQUAL NULL;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "3", "33", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereEqualToTrue(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 3, 	33,	'e'  );",
		},
		selectInput: "SELECT * FROM tb1 WHERE TRUE;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "2", "22", "w"},
			{"goodbye", "3", "33", "e"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestSelectWithWhereEqualToFalse(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 3, 	33,	'e'  );",
		},
		selectInput:    "SELECT * FROM tb1 WHERE FALSE;",
		expectedOutput: [][]string{},
	}

	engineTestSuite.runTestSuite(t)
}

func TestDistinctSelect(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', NULL, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', NULL, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT DISTINCT * FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "NULL", "22", "w"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestDelete(t *testing.T) {

	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
			"DELETE FROM tb1 WHERE two EQUAL 3;",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestUpdateWithWhere(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
			"UPDATE tb1 SET one TO 'hi hello', three TO NULL WHERE two EQUAL 3;",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hello", "1", "11", "q"},
			{"hi hello", "3", "NULL", "e"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestCreateWithNotNullColumn(t *testing.T) {
	engine := New()
	evaluateInputs(t, engine, "CREATE TABLE users( id INT NOT NULL, nickname TEXT );")

	columns := engine.Databases[DefaultDatabaseName].Tables["users"].Columns
	if !columns[0].IsNotNull {
		t.Errorf("expected column %s to be NOT NULL", columns[0].Name)
	}
	if columns[1].IsNotNull {
		t.Errorf("expected column %s to be nullable", columns[1].Name)
	}
}

func TestNotNullColumnAcceptsValuesAndNullableColumnAcceptsNull(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE users( id INT NOT NULL, nickname TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO users VALUES( 1, 'kate' );",
			"INSERT INTO users VALUES( 2, NULL );",
			"UPDATE users SET nickname TO NULL WHERE id EQUAL 1;",
			"UPDATE users SET id TO NULL WHERE id EQUAL 3;",
			"UPDATE users SET id TO 5 WHERE id EQUAL 2;",
		},
		selectInput: "SELECT * FROM users;",
		expectedOutput: [][]string{
			{"id", "nickname"},
			{"1", "NULL"},
			{"5", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestRejectedNotNullCommandsLeaveTableUnchanged(t *testing.T) {
	engine := New()
	evaluateInputs(t, engine,
		"CREATE TABLE users( nickname TEXT, id INT NOT NULL );",
		"INSERT INTO users VALUES( 'kate', 1 );",
	)

	for _, input := range []string{
		"INSERT INTO users VALUES( 'bob', NULL );",
		"UPDATE users SET nickname TO 'changed', id TO NULL;",
	} {
		sequences, err := parser.New(lexer.RunLexer(input)).ParseSequence()
		if err != nil {
			t.Fatalf("parser error: %s", err)
		}
		if _, err := engine.Evaluate(sequences); err == nil {
			t.Fatalf("expected error for %q", input)
		}
	}

	columns := engine.Databases[DefaultDatabaseName].Tables["users"].Columns
	if len(columns[0].Values) != 1 || len(columns[1].Values) != 1 {
		t.Fatalf("expected 1 row in each column, got %d and %d", len(columns[0].Values), len(columns[1].Values))
	}
	if columns[0].Values[0].ToString() != "kate" || columns[1].Values[0].ToString() != "1" {
		t.Fatalf("expected row (kate, 1), got (%s, %s)", columns[0].Values[0].ToString(), columns[1].Values[0].ToString())
	}
}

func evaluateInputs(t *testing.T, engine *DbEngine, inputs ...string) {
	for _, input := range inputs {
		sequences, err := parser.New(lexer.RunLexer(input)).ParseSequence()
		if err != nil {
			t.Fatalf("parser error for %q: %s", input, err)
		}
		if _, err := engine.Evaluate(sequences); err != nil {
			t.Fatalf("engine error for %q: %s", input, err)
		}
	}
}

func TestUpdateWithoutWhere(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	3, 	33,	'e'  );",
			"UPDATE tb1 SET one TO 'hi hello', three TO 5;",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"hi hello", "1", "5", "q"},
			{"hi hello", "3", "5", "e"},
			{"goodbye", "2", "22", "w"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderBy(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	NULL, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
		},
		selectInput: "SELECT one, two, three, four FROM tb1 ORDER BY two ASC;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"byebye", "NULL", "33", "e"},
			{"goodbye", "2", "22", "w"},
			{"hello", "3", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByWithWhere(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'Ahello',	1, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'w'  );",
			"INSERT INTO tb1 VALUES( 'Bgoodbye', 3, 	33,	'e'  );",
		},
		selectInput: "SELECT * FROM tb1 WHERE one NOT 'goodbye' OR two EQUAL 3 AND four EQUAL 'e' ORDER BY one DESC;",
		expectedOutput: [][]string{
			{"one", "two", "three", "four"},
			{"Bgoodbye", "3", "33", "e"},
			{"Ahello", "1", "11", "q"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByWithMultipleSorts(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',   2, 	55, 'ba'  );",
		},
		selectInput: "SELECT one FROM tb1 WHERE TRUE ORDER BY two ASC, four DESC;",
		expectedOutput: [][]string{
			{"one"},
			{"byebye"},
			{"sorry"},
			{"goodbye"},
			{"hello"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTiedSortColumnAsc(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a', 2 );",
			"INSERT INTO tb1 VALUES( 'b', 1 );",
			"INSERT INTO tb1 VALUES( 'c', 2 );",
			"INSERT INTO tb1 VALUES( 'd', 1 );",
			"INSERT INTO tb1 VALUES( 'e', 3 );",
		},
		selectInput: "SELECT one, two FROM tb1 ORDER BY two ASC;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"b", "1"},
			{"d", "1"},
			{"a", "2"},
			{"c", "2"},
			{"e", "3"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTiedSortColumnDesc(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a', 2 );",
			"INSERT INTO tb1 VALUES( 'b', 1 );",
			"INSERT INTO tb1 VALUES( 'c', 2 );",
			"INSERT INTO tb1 VALUES( 'd', 1 );",
			"INSERT INTO tb1 VALUES( 'e', 3 );",
		},
		selectInput: "SELECT one, two FROM tb1 ORDER BY two DESC;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"e", "3"},
			{"a", "2"},
			{"c", "2"},
			{"b", "1"},
			{"d", "1"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTieBrokenByLaterColumn(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a', 2, 10, 'x' );",
			"INSERT INTO tb1 VALUES( 'b', 1, 10, 'y' );",
			"INSERT INTO tb1 VALUES( 'c', 1, 20, 'x' );",
			"INSERT INTO tb1 VALUES( 'd', 2, 20, 'x' );",
			"INSERT INTO tb1 VALUES( 'e', 1, 10, 'x' );",
		},
		selectInput: "SELECT one FROM tb1 ORDER BY two ASC, three DESC, four ASC;",
		expectedOutput: [][]string{
			{"one"},
			{"c"},
			{"e"},
			{"b"},
			{"d"},
			{"a"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTiedOnAllSortColumns(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'first',  1, 'x' );",
			"INSERT INTO tb1 VALUES( 'second', 2, 'x' );",
			"INSERT INTO tb1 VALUES( 'third',  1, 'x' );",
			"INSERT INTO tb1 VALUES( 'fourth', 1, 'y' );",
			"INSERT INTO tb1 VALUES( 'fifth',  2, 'x' );",
		},
		selectInput: "SELECT one FROM tb1 ORDER BY two ASC, four DESC;",
		expectedOutput: [][]string{
			{"one"},
			{"fourth"},
			{"first"},
			{"third"},
			{"second"},
			{"fifth"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTiedNullsAsc(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a', 2 );",
			"INSERT INTO tb1 VALUES( 'b', NULL );",
			"INSERT INTO tb1 VALUES( 'c', 1 );",
			"INSERT INTO tb1 VALUES( 'd', NULL );",
			"INSERT INTO tb1 VALUES( 'e', 3 );",
			"INSERT INTO tb1 VALUES( 'f', NULL );",
		},
		selectInput: "SELECT one, two FROM tb1 ORDER BY two ASC;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"b", "NULL"},
			{"d", "NULL"},
			{"f", "NULL"},
			{"c", "1"},
			{"a", "2"},
			{"e", "3"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOrderByTiedNullsDesc(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'a', 2 );",
			"INSERT INTO tb1 VALUES( 'b', NULL );",
			"INSERT INTO tb1 VALUES( 'c', 1 );",
			"INSERT INTO tb1 VALUES( 'd', NULL );",
			"INSERT INTO tb1 VALUES( 'e', 3 );",
			"INSERT INTO tb1 VALUES( 'f', NULL );",
		},
		selectInput: "SELECT one, two FROM tb1 ORDER BY two DESC;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"e", "3"},
			{"a", "2"},
			{"c", "1"},
			{"b", "NULL"},
			{"d", "NULL"},
			{"f", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

// slices.SortFunc falls back to a stable insertion sort at 12 elements or fewer,
// so this fixture must stay larger than that or an unstable sort would pass too.
func TestOrderByKeepsInsertionOrderWithinTies(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'r01', 2 );",
			"INSERT INTO tb1 VALUES( 'r02', 3 );",
			"INSERT INTO tb1 VALUES( 'r03', 1 );",
			"INSERT INTO tb1 VALUES( 'r04', 2 );",
			"INSERT INTO tb1 VALUES( 'r05', 3 );",
			"INSERT INTO tb1 VALUES( 'r06', 1 );",
			"INSERT INTO tb1 VALUES( 'r07', 2 );",
			"INSERT INTO tb1 VALUES( 'r08', 3 );",
			"INSERT INTO tb1 VALUES( 'r09', 1 );",
			"INSERT INTO tb1 VALUES( 'r10', 2 );",
			"INSERT INTO tb1 VALUES( 'r11', 3 );",
			"INSERT INTO tb1 VALUES( 'r12', 1 );",
			"INSERT INTO tb1 VALUES( 'r13', 2 );",
			"INSERT INTO tb1 VALUES( 'r14', 3 );",
			"INSERT INTO tb1 VALUES( 'r15', 1 );",
			"INSERT INTO tb1 VALUES( 'r16', 2 );",
			"INSERT INTO tb1 VALUES( 'r17', 3 );",
			"INSERT INTO tb1 VALUES( 'r18', 1 );",
			"INSERT INTO tb1 VALUES( 'r19', 2 );",
			"INSERT INTO tb1 VALUES( 'r20', 3 );",
			"INSERT INTO tb1 VALUES( 'r21', 1 );",
			"INSERT INTO tb1 VALUES( 'r22', 2 );",
			"INSERT INTO tb1 VALUES( 'r23', 3 );",
			"INSERT INTO tb1 VALUES( 'r24', 1 );",
		},
		selectInput: "SELECT one, two FROM tb1 ORDER BY two ASC;",
		expectedOutput: [][]string{
			{"one", "two"},
			{"r03", "1"},
			{"r06", "1"},
			{"r09", "1"},
			{"r12", "1"},
			{"r15", "1"},
			{"r18", "1"},
			{"r21", "1"},
			{"r24", "1"},
			{"r01", "2"},
			{"r04", "2"},
			{"r07", "2"},
			{"r10", "2"},
			{"r13", "2"},
			{"r16", "2"},
			{"r19", "2"},
			{"r22", "2"},
			{"r02", "3"},
			{"r05", "3"},
			{"r08", "3"},
			{"r11", "3"},
			{"r14", "3"},
			{"r17", "3"},
			{"r20", "3"},
			{"r23", "3"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestLimit(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',		3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 		1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 	2, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',		2, 	55, 'ba'  );",
			"INSERT INTO tb1 VALUES( 'welcome',		2, 	66, 'bb'  );",
			"INSERT INTO tb1 VALUES( 'seeYouLater', 2, 	95, 'ab'  );",
		},
		selectInput: "SELECT one FROM tb1 LIMIT 2;",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
			{"byebye"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestLimitEqualToZero(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',		3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 		1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 	2, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',		2, 	55, 'ba'  );",
			"INSERT INTO tb1 VALUES( 'welcome',		2, 	66, 'bb'  );",
			"INSERT INTO tb1 VALUES( 'seeYouLater', 2, 	95, 'ab'  );",
		},
		selectInput: "SELECT one FROM tb1 LIMIT 0;",
		expectedOutput: [][]string{
			{"one"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestLimitThatIsMoreThanSize(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',		3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 		1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 	2, 	22, 'aa'  );",
		},
		selectInput: "SELECT one FROM tb1 LIMIT 666;",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
			{"byebye"},
			{"goodbye"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOffset(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 4, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',   2, 	55, 'ba'  );",
		},
		selectInput: "SELECT one FROM tb1 OFFSET 3;",
		expectedOutput: [][]string{
			{"one"},
			{"sorry"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOffsetThatOverExceedSize(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 4, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',   2, 	55, 'ba'  );",
		},
		selectInput: "SELECT one FROM tb1 WHERE TRUE ORDER BY two ASC OFFSET 4;",
		expectedOutput: [][]string{
			{"one"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestOffsetEqualToZero(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 4, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',   2, 	55, 'ba'  );",
		},
		selectInput: "SELECT one FROM tb1 OFFSET 0;",
		expectedOutput: [][]string{
			{"one"},
			{"hello"},
			{"byebye"},
			{"goodbye"},
			{"sorry"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestLimitAndOffset(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE tb1( one TEXT, two INT, three INT, four TEXT );",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO tb1 VALUES( 'hello',	3, 	11, 'q'  );",
			"INSERT INTO tb1 VALUES( 'byebye', 	1, 	33,	'e'  );",
			"INSERT INTO tb1 VALUES( 'goodbye', 2, 	22, 'aa'  );",
			"INSERT INTO tb1 VALUES( 'sorry',   2, 	55, 'ba'  );",
		},
		selectInput: "SELECT one FROM tb1 WHERE TRUE ORDER BY two ASC, four DESC LIMIT 2 OFFSET 2;",
		expectedOutput: [][]string{
			{"one"},
			{"goodbye"},
			{"hello"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestDefaultJoinToBehaveLikeInnerJoin(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE books( author_id INT, title TEXT);",
			"CREATE TABLE authors( author_id INT, name TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO books VALUES(2, 'Fire');",
			"INSERT INTO books VALUES(1, 'Earth');",
			"INSERT INTO books VALUES(1, 'Air');",
			"INSERT INTO books VALUES(3, 'Smoke');",
			"INSERT INTO authors VALUES( 1, 'Reynold Boyka'  );",
			"INSERT INTO authors VALUES( 2, 'Alissa Ireneus'  );",
			"INSERT INTO authors VALUES( 3, NULL  );",
		},
		selectInput: "SELECT books.title, authors.name FROM books JOIN authors ON books.author_id EQUAL authors.author_id;",
		expectedOutput: [][]string{
			{"books.title", "authors.name"},
			{"Fire", "Alissa Ireneus"},
			{"Earth", "Reynold Boyka"},
			{"Air", "Reynold Boyka"},
			{"Smoke", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestInnerJoinOnMultipleMatches(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE books( author_id INT, title TEXT);",
			"CREATE TABLE authors( author_id INT, name TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO books VALUES(1, 'Book One');",
			"INSERT INTO books VALUES(1, 'Book Two');",
			"INSERT INTO authors VALUES(1, 'Author One');",
			"INSERT INTO authors VALUES(1, 'Author Two');",
		},
		selectInput: "SELECT books.title, authors.name FROM books JOIN authors ON books.author_id EQUAL authors.author_id;",
		expectedOutput: [][]string{
			{"books.title", "authors.name"},
			{"Book One", "Author One"},
			{"Book One", "Author Two"},
			{"Book Two", "Author One"},
			{"Book Two", "Author Two"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestFullJoinOnIdenticalTables(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
			"CREATE TABLE table2( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table2 VALUES(2, 'Value2');",
			"INSERT INTO table2 VALUES(3, NULL);",
		},
		selectInput: "SELECT table1.value, table2.value FROM table1 FULL JOIN table2 ON table1.id EQUAL table2.id;",
		expectedOutput: [][]string{
			{"table1.value", "table2.value"},
			{"Value1", "NULL"},
			{"Value2", "Value2"},
			{"NULL", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestInnerJoinWithSpecifiedKeywordOnIdenticalTables(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
			"CREATE TABLE table2( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(NULL, NULL);",
			"INSERT INTO table2 VALUES(2, 'Value2');",
			"INSERT INTO table2 VALUES(3, 'Value3');",
			"INSERT INTO table2 VALUES(NULL, 'Value4');",
		},
		selectInput: "SELECT table1.value, table2.value FROM table1 INNER JOIN table2 ON table1.id EQUAL table2.id;",
		expectedOutput: [][]string{
			{"table1.value", "table2.value"},
			{"Value2", "Value2"},
			{"NULL", "Value4"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestLeftJoinOnIdenticalTables(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
			"CREATE TABLE table2( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(NULL, 'Value4');",
			"INSERT INTO table2 VALUES(2, 'Value2');",
			"INSERT INTO table2 VALUES(3, 'Value3');",
			"INSERT INTO table2 VALUES(NULL, NULL);",
		},
		selectInput: "SELECT table1.value, table2.value FROM table1 LEFT JOIN table2 ON table1.id EQUAL table2.id;",
		expectedOutput: [][]string{
			{"table1.value", "table2.value"},
			{"Value1", "NULL"},
			{"Value2", "Value2"},
			{"Value4", "NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestRightJoinOnIdenticalTables(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
			"CREATE TABLE table2( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(NULL, NULL);",
			"INSERT INTO table2 VALUES(2, 'Value2');",
			"INSERT INTO table2 VALUES(3, 'Value3');",
			"INSERT INTO table2 VALUES(NULL, 'Value4');",
		},
		selectInput: "SELECT table1.value, table2.value FROM table1 RIGHT JOIN table2 ON table1.id EQUAL table2.id;",
		expectedOutput: [][]string{
			{"table1.value", "table2.value"},
			{"Value2", "Value2"},
			{"NULL", "Value3"},
			{"NULL", "Value4"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMax(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
		},
		selectInput: "SELECT MAX(id), MAX(value) FROM table1;",
		expectedOutput: [][]string{
			{"MAX(id)", "MAX(value)"},
			{"2", "Value2"},
		},
		expectedColumnTypes: []token.Token{intColumnType, textColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMin(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, NULL);",
		},
		selectInput: "SELECT MIN(value), MIN(id) FROM table1 WHERE value NOT NULL;",
		expectedOutput: [][]string{
			{"MIN(value)", "MIN(id)"},
			{"Value1", "1"},
		},
		expectedColumnTypes: []token.Token{textColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMinWithNull(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, NULL);",
		},
		selectInput: "SELECT MIN(value), MIN(id) FROM table1;",
		expectedOutput: [][]string{
			{"MIN(value)", "MIN(id)"},
			{"NULL", "1"},
		},
		expectedColumnTypes: []token.Token{textColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionCount(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, 'Value3');",
			"INSERT INTO table1 VALUES(NULL, NULL);",
		},
		selectInput: "SELECT COUNT(*), COUNT(id), COUNT(value) FROM table1;",
		expectedOutput: [][]string{
			{"COUNT(*)", "COUNT(id)", "COUNT(value)"},
			{"4", "3", "3"},
		},
		expectedColumnTypes: []token.Token{intColumnType, intColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSum(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, 'Value3');",
			"INSERT INTO table1 VALUES(NULL, 'Value4');",
		},
		selectInput: "SELECT SUM(id), SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(id)", "SUM(value)"},
			{"6", "0"},
		},
		expectedColumnTypes: []token.Token{intColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumWithAllNulls(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( score INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL);",
			"INSERT INTO table1 VALUES(NULL);",
		},
		selectInput: "SELECT SUM(score) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(score)"},
			{"NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionAvg(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, 'Value3');",
			"INSERT INTO table1 VALUES(10, NULL);",
		},
		selectInput: "SELECT AVG(id), AVG(value) FROM table1;",
		expectedOutput: [][]string{
			{"AVG(id)", "AVG(value)"},
			{"4", "0"},
		},
		expectedColumnTypes: []token.Token{intColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionAvgWithAllNulls(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( score INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL);",
			"INSERT INTO table1 VALUES(NULL);",
		},
		selectInput: "SELECT AVG(score) FROM table1;",
		expectedOutput: [][]string{
			{"AVG(score)"},
			{"NULL"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionAvgWithPartialNullsInIntColumn(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE s( name TEXT, score INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO s VALUES('ann', 10);",
			"INSERT INTO s VALUES('bob', 20);",
			"INSERT INTO s VALUES('cat', NULL);",
			"INSERT INTO s VALUES('dan', NULL);",
		},
		selectInput: "SELECT AVG(score) FROM s;",
		expectedOutput: [][]string{
			{"AVG(score)"},
			{"15"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnTextColumnWithNullInFirstRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL);",
			"INSERT INTO table1 VALUES('Value1');",
		},
		selectInput: "SELECT SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(value)"},
			{"0"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionAvgOnTextColumnWithNullInFirstRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL);",
			"INSERT INTO table1 VALUES('Value1');",
		},
		selectInput: "SELECT AVG(value) FROM table1;",
		expectedOutput: [][]string{
			{"AVG(value)"},
			{"0"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnIntColumnWithNullInFirstRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( value INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL);",
			"INSERT INTO table1 VALUES(4);",
		},
		selectInput: "SELECT SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(value)"},
			{"4"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnIntColumnWithUpdatedStringInLaterRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 3);",
			"INSERT INTO table1 VALUES(2, 4);",
			"UPDATE table1 SET value TO '10' WHERE id EQUAL 2;",
		},
		selectInput: "SELECT SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(value)"},
			{"13"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnIntColumnWithUpdatedStringInFirstNonNullRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value INT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, NULL);",
			"INSERT INTO table1 VALUES(2, 3);",
			"INSERT INTO table1 VALUES(3, 4);",
			"UPDATE table1 SET value TO '10' WHERE id EQUAL 2;",
		},
		selectInput: "SELECT SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(value)"},
			{"14"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnTextColumnWithUpdatedNumberInFirstRow(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"UPDATE table1 SET value TO 5 WHERE id EQUAL 1;",
		},
		selectInput: "SELECT SUM(value) FROM table1;",
		expectedOutput: [][]string{
			{"SUM(value)"},
			{"0"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionSumOnTextColumnWithWhereAndOrderBy(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
		},
		selectInput: "SELECT SUM(value), value FROM table1 WHERE TRUE ORDER BY id ASC;",
		expectedOutput: [][]string{
			{"SUM(value)", "value"},
			{"0", "Value1"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionWithColumnSelection(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, NULL);",
			"INSERT INTO table1 VALUES(6, 'Value3');",
		},
		selectInput: "SELECT AVG(id), id FROM table1;",
		expectedOutput: [][]string{
			{"AVG(id)", "id"},
			{"3", "1"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionWithColumnSelectionAndOrderBy(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
			"INSERT INTO table1 VALUES(3, 'Value3');",
			"INSERT INTO table1 VALUES(4, NULL);",
		},
		selectInput: "SELECT MAX(id), id FROM table1 ORDER BY id DESC;",
		expectedOutput: [][]string{
			{"MAX(id)", "id"},
			{"4", "4"},
		},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionWithTextColumnSelection(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
			"INSERT INTO table1 VALUES(2, 'Value2');",
		},
		selectInput: "SELECT MAX(id), value FROM table1;",
		expectedOutput: [][]string{
			{"MAX(id)", "value"},
			{"2", "Value1"},
		},
		expectedColumnTypes: []token.Token{intColumnType, textColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMinAndMaxWithAllNulls(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(NULL, NULL);",
			"INSERT INTO table1 VALUES(NULL, NULL);",
		},
		selectInput: "SELECT MIN(value), MAX(value), MIN(id), MAX(id) FROM table1;",
		expectedOutput: [][]string{
			{"MIN(value)", "MAX(value)", "MIN(id)", "MAX(id)"},
			{"NULL", "NULL", "NULL", "NULL"},
		},
		expectedColumnTypes: []token.Token{textColumnType, textColumnType, intColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMinAndMaxOnEmptyTable(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		selectInput: "SELECT MIN(value), MAX(value), MIN(id), MAX(id) FROM table1;",
		expectedOutput: [][]string{
			{"MIN(value)", "MAX(value)", "MIN(id)", "MAX(id)"},
			{"NULL", "NULL", "NULL", "NULL"},
		},
		expectedColumnTypes: []token.Token{textColumnType, textColumnType, intColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionMinAndMaxWhenWhereMatchesNoRows(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		insertAndDeleteInputs: []string{
			"INSERT INTO table1 VALUES(1, 'Value1');",
		},
		selectInput: "SELECT MIN(value), MAX(id) FROM table1 WHERE id EQUAL 999;",
		expectedOutput: [][]string{
			{"MIN(value)", "MAX(id)"},
			{"NULL", "NULL"},
		},
		expectedColumnTypes: []token.Token{textColumnType, intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

func TestAggregateFunctionCountOnEmptyTable(t *testing.T) {
	engineTestSuite := engineTableContentTestSuite{
		createInputs: []string{
			"CREATE TABLE table1( id INT, value TEXT);",
		},
		selectInput: "SELECT COUNT(*) FROM table1;",
		expectedOutput: [][]string{
			{"COUNT(*)"},
			{"0"},
		},
		expectedColumnTypes: []token.Token{intColumnType},
	}

	engineTestSuite.runTestSuite(t)
}

type engineDBContentTestSuite struct {
	inputs             []string
	expectedTableNames []string
}

func (engineTestSuite *engineDBContentTestSuite) runTestSuite(t *testing.T) {
	sequences := getSequences(inputsToString(engineTestSuite.inputs))
	engine := New()
	engine.Evaluate(sequences)
	tables := engine.Databases[DefaultDatabaseName].Tables

	if len(tables) != len(engineTestSuite.expectedTableNames) {
		t.Fatalf("Number of tables is incorrect, should be %d, got %d", len(engineTestSuite.expectedTableNames), len(tables))
	}

	for _, tableName := range engineTestSuite.expectedTableNames {
		if tables[tableName] == nil {
			t.Fatalf("Expected table '%s' does not exist", tableName)
		}
	}
}

var (
	textColumnType = token.Token{Type: token.TEXT, Literal: "TEXT"}
	intColumnType  = token.Token{Type: token.INT, Literal: "INT"}
)

type engineTableContentTestSuite struct {
	createInputs          []string
	insertAndDeleteInputs []string
	selectInput           string
	expectedOutput        [][]string
	expectedColumnTypes   []token.Token
}

func (engineTestSuite *engineTableContentTestSuite) runTestSuite(t *testing.T) {
	expectedSequencesNumber := 0

	input := inputsToString(engineTestSuite.createInputs) + inputsToString(engineTestSuite.insertAndDeleteInputs)

	sequencesWithoutSelect := getSequences(input)
	selectCommand := getSequences(engineTestSuite.selectInput)

	expectedSequencesNumber += len(engineTestSuite.createInputs) + len(engineTestSuite.insertAndDeleteInputs) + 1

	if len(sequencesWithoutSelect.Commands)+len(selectCommand.Commands) != expectedSequencesNumber {
		t.Fatalf("sequences does not contain %d statements. got=%d", expectedSequencesNumber, len(sequencesWithoutSelect.Commands))
	}

	engine := New()
	_, err := engine.Evaluate(sequencesWithoutSelect)
	if err != nil {
		log.Fatal(err)
	}
	actualTable, err := engine.getSelectResponse(engine.Databases[DefaultDatabaseName].Tables, selectCommand.Commands[0].(*ast.SelectCommand))
	if err != nil {
		log.Fatal(err)
	}

	if len(engineTestSuite.expectedOutput) == 0 {
		if len(actualTable.Columns[0].Values) != 0 {
			t.Fatalf("Number of rows is incorrect, should be 0, got %d", len(actualTable.Columns))
		}
	} else {
		if len(actualTable.Columns) != len(engineTestSuite.expectedOutput[0]) {
			t.Fatalf("Number of columns is incorrect, expecting %d, got %d", len(engineTestSuite.expectedOutput[0]), len(actualTable.Columns))
		}

		if len(actualTable.Columns[0].Values) != len(engineTestSuite.expectedOutput)-1 {
			t.Fatalf("Number of rows is incorrect, expecting %d, got %d", len(engineTestSuite.expectedOutput)-1, len(actualTable.Columns[0].Values))
		}

		for iColumn := 0; iColumn < len(actualTable.Columns); iColumn++ {
			for iRow := 0; iRow < len(actualTable.Columns[0].Values); iRow++ {
				if engineTestSuite.expectedOutput[iRow+1][iColumn] != actualTable.Columns[iColumn].Values[iRow].ToString() {
					t.Fatalf("Value doesn't match, expected: %s, got: %s", engineTestSuite.expectedOutput[iRow+1][iColumn], actualTable.Columns[iColumn].Values[iRow].ToString())
				}
			}
		}
	}

	if engineTestSuite.expectedColumnTypes == nil {
		return
	}
	if len(actualTable.Columns) != len(engineTestSuite.expectedColumnTypes) {
		t.Fatalf("Number of column types is incorrect, expecting %d, got %d", len(engineTestSuite.expectedColumnTypes), len(actualTable.Columns))
	}
	for i, column := range actualTable.Columns {
		if column.Type != engineTestSuite.expectedColumnTypes[i] {
			t.Errorf("Column %s has wrong type, expected: %v, got: %v", column.Name, engineTestSuite.expectedColumnTypes[i], column.Type)
		}
	}
}

func inputsToString(inputs []string) string {
	input := ""

	for inputIndex := 0; inputIndex < len(inputs); inputIndex++ {
		input += inputs[inputIndex] + "\n"
	}

	return input
}

func getSequences(input string) *ast.Sequence {
	lexerInstance := lexer.RunLexer(input)
	parserInstance := parser.New(lexerInstance)
	sequences, err := parserInstance.ParseSequence()
	if err != nil {
		log.Fatal(err)
	}
	return sequences
}

func TestDatabaseCommandsOutput(t *testing.T) {
	tests := []struct {
		input          string
		expectedOutput string
	}{
		{"CREATE DATABASE db1;", "Database 'db1' has been created\n"},
		{"CREATE DATABASE IF NOT EXISTS root;", "Database 'root' already exists, skipped\n"},
		{"CREATE DATABASE db1; DROP DATABASE db1;", "Database 'db1' has been created\nDatabase 'db1' has been dropped\n"},
		{"DROP DATABASE IF EXISTS db1;", "Database 'db1' doesn't exist, skipped\n"},
		{"USE root;", "Database changed to 'root'\n"},
		{"CREATE DATABASE Root; USE Root;", "Database 'Root' has been created\nDatabase changed to 'Root'\n"},
	}

	for i, tt := range tests {
		output, err := New().Evaluate(getSequences(tt.input))
		if err != nil {
			t.Fatalf("[%d] unexpected error: %s", i, err)
		}
		if output != tt.expectedOutput {
			t.Errorf("[%d] expected output:\n%q\ngot:\n%q", i, tt.expectedOutput, output)
		}
	}
}

func TestCurrentDatabase(t *testing.T) {
	tests := []struct {
		inputs                  []string
		failingInput            string
		expectedCurrentDatabase string
	}{
		{[]string{}, "", DefaultDatabaseName},
		{[]string{"CREATE DATABASE db1;"}, "", DefaultDatabaseName},
		{[]string{"CREATE DATABASE db1;", "USE db1;"}, "", "db1"},
		{[]string{"CREATE DATABASE db1;", "USE db1;", "CREATE DATABASE IF NOT EXISTS root;"}, "", "db1"},
		{[]string{"CREATE DATABASE db1;", "DROP DATABASE db1;"}, "", DefaultDatabaseName},
		{[]string{"CREATE DATABASE db1;", "USE db1;", "DROP DATABASE db1;"}, "", ""},
		{[]string{"DROP DATABASE root;", "USE root;"}, "USE root;", ""},
		{[]string{"DROP DATABASE root;", "CREATE DATABASE root;"}, "", ""},
		{[]string{"DROP DATABASE root;", "CREATE DATABASE root;", "USE root;"}, "", DefaultDatabaseName},
		{[]string{"CREATE DATABASE db1; USE db1; SELECT * FROM nope;"}, "CREATE DATABASE db1; USE db1; SELECT * FROM nope;", "db1"},
	}

	for i, tt := range tests {
		engine := New()
		for _, input := range tt.inputs {
			_, err := engine.Evaluate(getSequences(input))
			if input == tt.failingInput && err == nil {
				t.Errorf("[%d] expected %q to fail", i, input)
			}
			if input != tt.failingInput && err != nil {
				t.Errorf("[%d] unexpected error for %q: %s", i, input, err)
			}
		}
		assertCurrentDatabase(t, i, engine, tt.expectedCurrentDatabase)
	}
}

// assertCurrentDatabase creates a probe table in the database in use and checks that it landed in the expected
// one. An empty expectedDatabase means no database is selected.
func assertCurrentDatabase(t *testing.T, i int, engine *DbEngine, expectedDatabase string) {
	t.Helper()
	_, err := engine.Evaluate(getSequences("CREATE TABLE probe( one INT );"))
	if expectedDatabase == "" {
		var noDatabaseSelected *NoDatabaseSelectedError
		if !errors.As(err, &noDatabaseSelected) {
			t.Errorf("[%d] expected NoDatabaseSelectedError, got: %v", i, err)
		}
		return
	}
	if err != nil {
		t.Errorf("[%d] expected database '%s' to be in use, got error: %s", i, expectedDatabase, err)
		return
	}
	if _, err := engine.Evaluate(getSequences("USE " + expectedDatabase + "; SELECT * FROM probe;")); err != nil {
		t.Errorf("[%d] expected probe table in database '%s', got error: %s", i, expectedDatabase, err)
	}
}

func TestTablesAreScopedToDatabase(t *testing.T) {
	engine := New()
	evaluateInputs(t, engine,
		"CREATE TABLE tbl( one INT );",
		"INSERT INTO tbl VALUES( 1 );",
		"CREATE DATABASE db1;",
		"USE db1;",
		"CREATE TABLE tbl( one TEXT );",
		"INSERT INTO tbl VALUES( 'a' );",
	)

	rootColumn := engine.Databases[DefaultDatabaseName].Tables["tbl"].Columns[0]
	db1Column := engine.Databases["db1"].Tables["tbl"].Columns[0]
	if rootColumn.Type.Literal != "INT" || len(rootColumn.Values) != 1 || rootColumn.Values[0].ToString() != "1" {
		t.Errorf("table in '%s' has been modified: %s %v", DefaultDatabaseName, rootColumn.Type.Literal, rootColumn.Values)
	}
	if db1Column.Type.Literal != "TEXT" || len(db1Column.Values) != 1 || db1Column.Values[0].ToString() != "a" {
		t.Errorf("unexpected table in 'db1': %s %v", db1Column.Type.Literal, db1Column.Values)
	}

	output, err := engine.Evaluate(getSequences("USE root; SELECT * FROM tbl;"))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if !strings.Contains(output, "|   1 |") {
		t.Errorf("expected SELECT after USE root to read table from '%s', got:\n%s", DefaultDatabaseName, output)
	}
}

func TestRecreatedDatabaseIsEmpty(t *testing.T) {
	engine := New()
	evaluateInputs(t, engine,
		"CREATE DATABASE db1;",
		"USE db1;",
		"CREATE TABLE tbl( one INT );",
		"DROP DATABASE db1;",
		"CREATE DATABASE db1;",
	)

	if len(engine.Databases["db1"].Tables) != 0 {
		t.Fatalf("expected recreated database to be empty, got %d tables", len(engine.Databases["db1"].Tables))
	}
}

func TestConcurrentEvaluate(t *testing.T) {
	engine := New()
	evaluateInputs(t, engine, "CREATE TABLE tbl( one INT );")

	const clientsCount = 8
	const insertsPerClient = 20
	var wg sync.WaitGroup
	errs := make(chan error, clientsCount*(insertsPerClient*2+2))

	for i := range clientsCount {
		wg.Add(1)
		go func(clientIndex int) {
			defer wg.Done()
			inputs := []string{}
			for j := range insertsPerClient {
				inputs = append(inputs,
					fmt.Sprintf("INSERT INTO tbl VALUES( %d );", j),
					"SELECT * FROM tbl WHERE one EQUAL 1 ORDER BY one ASC LIMIT 2;",
				)
			}
			inputs = append(inputs,
				fmt.Sprintf("CREATE TABLE tbl%d( one INT );", clientIndex),
				fmt.Sprintf("CREATE DATABASE db%d;", clientIndex),
			)
			for _, input := range inputs {
				if _, err := engine.Evaluate(getSequences(input)); err != nil {
					errs <- err
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("unexpected error: %s", err)
	}
	tables := engine.Databases[DefaultDatabaseName].Tables
	if rows := len(tables["tbl"].Columns[0].Values); rows != clientsCount*insertsPerClient {
		t.Errorf("expected %d rows, got %d", clientsCount*insertsPerClient, rows)
	}
	if len(tables) != clientsCount+1 {
		t.Errorf("expected %d tables, got %d", clientsCount+1, len(tables))
	}
	if len(engine.Databases) != clientsCount+1 {
		t.Errorf("expected %d databases, got %d", clientsCount+1, len(engine.Databases))
	}
}
