<p align="center">
   <img alt="gopher_GO4SQL" src="https://github.com/user-attachments/assets/682b5366-56e4-4c20-82da-557c8253ca72"/>
</p>

# GO4SQL

<p align="center">
<a href="https://github.com/LissaGreense/GO4SQL/actions/workflows/unit-tests.yml">
<img alt="Unit-Tests Status" src="https://github.com/LissaGreense/GO4SQL/actions/workflows/unit-tests.yml/badge.svg?branch=main"/>
</a>

<a href="https://github.com/LissaGreense/GO4SQL/actions/workflows/end2end-tests.yml">
<img alt="End2End Status" src="https://github.com/LissaGreense/GO4SQL/actions/workflows/end2end-tests.yml/badge.svg?branch=main"/>
</a>

<a href="https://goreportcard.com/report/github.com/LissaGreense/GO4SQL">
<img alt="Report Status" src="https://goreportcard.com/badge/github.com/LissaGreense/GO4SQL"/>
</a>
</p>

GO4SQL is an open source project to write in-memory SQL engine using nothing but Golang.

## HOW TO USE

You can compile the project with ``go build``, this will create ``GO4SQL`` binary.

Currently, there are 3 modes to chose from:

1. `File Mode` - You can specify file path with ``./GO4SQL -file file_path``, that will read the
   input data directly into the program and print the result. In order to run one of e2e test files you can use:
    ```shell
      go build; ./GO4SQL -file e2e/test_files/1_select_with_where_test
    ```
2. `Stream Mode` - With ``./GO4SQL -stream`` you can run the program in stream mode, then you
   provide SQL commands
   in your console (from standard input).

3. `Socket Mode` - To start Socket Server use `./GO4SQL -socket`, it will be listening on port
   `1433` by default. To
   choose port different other than that, for example equal to `1444`, go with:
   `./GO4SQL -socket -port 1444`

### Syntax errors

Each input is parsed as a whole before any of it runs: the whole file in file mode, each line in stream mode, and each
message (up to 2 KB per read) in socket mode. The parser doesn't stop at the first syntax error: it skips to the
next `;` or command keyword (`CREATE`, `INSERT`, `UPDATE`, `SELECT`, `DELETE`, `DROP`) and keeps going, so every
broken statement in that input is reported at once, one error per line. If any error is found, none of that input is
executed.

```sql
CREATE TBLE tbl1( one TEXT );
CREATE TABLE tbl2( two INT );
CREATE TABLE tbl3( three INT, );
```

```
syntax error, expecting: {TABLE}, got: {IDENT}
syntax error, expecting: {IDENT}, got: {)}
```

* `File Mode` prints the errors to stdout and exits with status 1.
* `Stream Mode` prints the errors for the current line and waits for the next one. Keep each statement on one line.
* `Socket Mode` sends the errors back to the client and keeps the connection open. Send whole statements per message,
  under 2 KB: a statement split across two reads is parsed as two broken halves.

## UNIT TESTS

To run all the tests locally paste this in root directory:

```shell
go clean -testcache; go test ./...
```

## E2E TESTS

There are integrated with Github actions e2e tests that can be found in: `.github/workflows/end2end-tests.yml` file.
Tests run files inside `e2e/test_files` directory through `GO4SQL`, save stdout into files, and finally compare
then with expected outputs inside `e2e/expected_outputs` directory.

Each fixture `<name>_test` must also exit with the expected code, which is `0` by default. For fixtures that
should fail, add `e2e/expected_outputs/<name>_expected_exit` containing the expected exit code (e.g. `1`).

To run e2e test locally, you can run script `./e2e/e2e_test.sh` if you're in the root directory.

## Docker

1. Pull docker image: `docker pull kajedot/go4sql:latest`
2. Run docker container in the interactive mode, remember to provide flag, for example:
   `docker run -i kajedot/go4sql -stream`
3. You can test this image with `test_file` provided in this repo:
   `docker run -i kajedot/go4sql -stream < test_file`

## SUPPORTED TYPES

+ **TEXT Type** - represents string values. Number or NULL can be converted to this type by wrapping
  with apostrophes. Columns can store this type with **TEXT** keyword while using **CREATE**
  command.
+ **NUMERIC Type** - represents integer values, columns can store this type with **INT** keyword
  while using **CREATE** command. In general every digit-only value is interpreted as this type.
+ **NULL Type** - columns can't be assigned that type, but it can be used with **INSERT INTO**,
  **UPDATE**, and inside **WHERE** statements, also it can be a product of **JOIN** commands
  (besides **FULL JOIN**). Columns accept NULL by default, unless they are declared with the
  **NOT NULL** constraint in **CREATE TABLE**. In GO4SQL NULL is the smallest possible value, what
  means it can be compared with other types with **EQUAL** and **NOT** statements.

## FUNCTIONALITY

* ***CREATE DATABASE*** - tables are grouped into databases. GO4SQL starts with a database called
  ``root``, which is in use until you switch to another one. You can create database ``db1`` with:
  ```sql
  CREATE DATABASE db1;
  ```
  The database in use doesn't change, so switch to the new one with ``USE``.
  Creating a database that already exists is an error, unless you add ``IF NOT EXISTS``:
  ```sql
  CREATE DATABASE IF NOT EXISTS db1;
  ```
  In that case the command is skipped.

* ***USE*** - you can switch to database ``db1`` with:
  ```sql
  USE db1;
  ```
  All table commands work on the database in use, so tables with the same name can exist in
  different databases. Database names are case-sensitive. In socket mode all clients share the
  database in use, so ``USE`` from one client switches it for everyone.

* ***DROP DATABASE*** - you can destroy database ``db1`` together with all of its tables using:
  ```sql
  DROP DATABASE db1;
  ```
  Dropping a database that doesn't exist is an error, unless you add ``IF EXISTS``:
  ```sql
  DROP DATABASE IF EXISTS db1;
  ```
  Any database can be dropped, including ``root`` and the one in use. After dropping the database
  in use, table commands fail until you choose another one with ``USE``.

  ``DATABASE`` and ``USE`` are keywords, so they can't be used in uppercase as table, column or
  database names.

* ***CREATE TABLE*** - you can create table with name ``table1`` using
  command:
  ```sql
  CREATE TABLE table1( one TEXT , two INT);
  ```
  First column is called ``one`` and it contains strings (keyword ``TEXT``), second
  one is called ``two`` and it contains integers (keyword ``INT``).
  Creating a table that already exists is an error, unless you add ``IF NOT EXISTS``:
  ```sql
  CREATE TABLE IF NOT EXISTS table1( one TEXT , two INT);
  ```
  In that case the command is skipped and the existing table with its data stays unchanged.

  A column can be declared with the ``NOT NULL`` constraint, so it must always have a value:
  ```sql
  CREATE TABLE users( id INT NOT NULL, nickname TEXT );
  ```
  Here ``id`` can't be ``NULL``, while ``nickname`` can. **INSERT INTO** or **UPDATE** that would
  store ``NULL`` in a ``NOT NULL`` column fails with an error and leaves the table unchanged.

* ***DROP TABLE*** - you can destroy the table of name ``table1`` using
  command:
  ```sql
  DROP TABLE table1;
  ```
  After using this command table1 will no longer be available and all data connected to it (column
  definitions and inserted values) will be lost.
  Dropping a table that doesn't exist is an error, unless you add ``IF EXISTS``:
  ```sql
  DROP TABLE IF EXISTS table1;
  ```
  In that case the command is skipped.


* ***INSERT INTO*** - you can insert values into table called ``table1`` with
  command:
  ```sql
  INSERT INTO table1 VALUES( 'hello', 1);
  ```
  Please note that the number of arguments and types of the values
  must be the same as you declared with ``CREATE``.

* ***UPDATE*** - you can update values in table called ``table1`` with command:
  ```sql
  UPDATE table1
  SET column_name_1 TO new_value_1, column_name_2 TO new_value_2
  WHERE id EQUAL 1;
  ```
  It will update all rows where column ``id`` is equal to ``1`` by replacing value in
  ``column_name_1`` with ``new_value_1`` and ``column_name_2`` with ``new_value_2``.

* ***SELECT FROM*** - you can either select everything from  ``table1`` with:
  ```SELECT * FROM table1;```
  Or you can specify column names that you're interested in:
  ```sql
  SELECT one, two FROM table1;
  ```
  Note that column names must be the
  same as you declared with ``CREATE`` and also duplicated column names will be ignored.


* ***WHERE*** - is used to filter records. It is used to extract only those records that fulfill a
  specified condition. It can be used with ``SELECT`` like this:
  ```sql
  SELECT column1, column2
  FROM table_name
  WHERE column1 NOT 'goodbye' OR column2 EQUAL 3;
  ```
  Supported logical operations are: ``EQUAL``, ``NOT``, ``OR``, ``AND``, ```FALSE```, ```TRUE```.

* ***IN*** - is used to check if a value from a column exists in a specified list of values.
  It can be used with ``WHERE`` like this:
  ```sql
  SELECT column1, column2
  FROM table_name
  WHERE column1 IN ('value1', 'value2');
  ```
  ``table_name`` is the name of the table, and ``WHERE`` returns rows that value is either equal to
  ``value1`` or ``value2``

* ***NOTIN*** - is used to check if a value from a column doesn't exist in a specified list of
  values. It can be used with ``WHERE`` like this:
  ```sql
  SELECT column1, column2
  FROM table_name
  WHERE column1 NOTIN ('value1', 'value2');
  ```
  ``table_name`` is the name of the table, and ``WHERE`` returns rows which values are not equal to
  ``value1`` and not equal to ``value2``

* ***LIKE*** - is used to search for a specified pattern in a ``TEXT`` column. It can be used with
  ``WHERE`` like this:
  ```sql
  SELECT column1, column2
  FROM table_name
  WHERE column1 LIKE 'value%';
  ```
  ``table_name`` is the name of the table, and ``WHERE`` returns rows where ``column1`` matches the
  given pattern. Two wildcards are supported: ``%`` matches any sequence of characters (including
  none), and ``_`` matches exactly one character. Matching is case-sensitive, a ``NULL`` value never
  matches any pattern, and ``column1`` must be a ``TEXT`` (or ``NULL``) column.

* ***NOT LIKE*** - is used to search for a value that does not match a specified pattern in a
  ``TEXT`` column. It can be used with ``WHERE`` like this:
  ```sql
  SELECT column1, column2
  FROM table_name
  WHERE column1 NOT LIKE '%value';
  ```
  ``table_name`` is the name of the table, and ``WHERE`` returns rows where ``column1`` does not
  match the given pattern, using the same wildcards as ``LIKE``. A ``NULL`` value always matches
  ``NOT LIKE`` (the opposite of ``LIKE``, which it never matches), and ``column1`` must be a
  ``TEXT`` (or ``NULL``) column.

* ***DELETE FROM*** is used to delete existing records in a table. It can be used like this:
  ```sql
  DELETE FROM tb1 WHERE two EQUAL 3;
  ```
  ``tb1`` is the name of the table, and ``WHERE`` specify records that fulfill a
  specified condition and afterward will be deleted.


* ***ORDER BY***  is used to sort the result-set in ascending or descending order. It can be used
  with ``SELECT`` like this:
  ```sql
  SELECT column1, column2,
  FROM table_name
  ORDER BY column1 ASC, column2 DESC;
  ```
  In this case, this command will order by ``column1`` in ascending order, but if some rows have the
  same ``column1``, it orders them by column2 in descending order.

* ***LIMIT***  is used to reduce number of rows printed out by returning only specified number of
  records with ``SELECT`` like this:
  ```sql
  SELECT column1, column2,
  FROM table_name
  ORDER BY column1 ASC
  LIMIT 5;
  ```
  In this case, this command will order by ``column1`` in ascending order and return 5 first
  records.


* ***OFFSET***  is used to reduce number of rows printed out by not skipping specified numbers of
  rows in returned output with ``SELECT`` like this:
  ```sql
  SELECT column1, column2,
  FROM table_name
  ORDER BY column1 ASC
  LIMIT 5 OFFSET 3;
  ```
  In this case, this command will order by ``column1`` in ascending order and skip 3 first records,
  then return records from 4th to 8th.

* ***DISTINCT***  is used to return only distinct (different) values in returned output with
  ``SELECT`` like this:
  ```sql
  SELECT DISTINCT column1, column2,
  FROM table_name;
  ```
  In this case, this command will return only unique rows from ``table_name`` table.

* ***INNER JOIN*** is used to return a new table by combining rows from both tables where there is a
  match on the
  specified condition. Only the rows that satisfy the condition from both tables are included in the
  result.
  Rows from either table that do not meet the condition are excluded from the result.
  ```sql
    SELECT * 
    FROM tableOne 
    JOIN tableTwo 
    ON tableOne.columnY EQUAL tableTwo.columnX;
    ```
  or
  ```sql
    SELECT * 
    FROM tableOne 
    INNER JOIN tableTwo 
    ON tableOne.columnY EQUAL tableTwo.columnX;
    ```
  In this case, this command will return all columns from tableOne and tableTwo for rows where the
  condition
  ``tableOne.columnY`` = ``tableTwo.columnX`` is met (i.e., the value of ``columnY`` in ``tableOne``
  is equal to the
  value of ``columnX`` in ``tableTwo``).
* ***LEFT JOIN***  is used to return a new table that includes all records from the left table and
  the matched records
  from the right table. If there is no match, the result will contain empty values for columns from
  the right table.
  ```sql
    SELECT *
    FROM tableOne
    LEFT JOIN tableTwo
    ON tableOne.columnY EQUAL tableTwo.columnX;
  ```
  In this case, this command will return all columns from ``tableOne`` and the matching columns from
  ``tableTwo``. For
  rows in
  ``tableOne`` that do not have a corresponding match in ``tableTwo``, the result will include empty
  values for columns
  from
  ``tableTwo``.
* ***RIGHT JOIN***  is used to return a new table that includes all records from the right table and
  the matched records
  from the left table. If there is no match, the result will contain empty values for columns from
  the left table.
  ```sql
    SELECT *
    FROM tableOne
    RIGHT JOIN tableTwo
    ON tableOne.columnY EQUAL tableTwo.columnX;
  ```
  In this case, this command will return all columns from ``tableTwo`` and the matching columns from
  ``tableOne``. For
  rows in
  ``tableTwo`` that do not have a corresponding match in ``tableOne``, the result will include empty
  values for columns
  from
  ``tableOne``.

* ***FULL JOIN***  is used to return a new table created by joining two tables as a whole. The
  joined table contains all
  records from both tables and fills empty values for missing matches on either side. This join
  combines the results of
  both ``LEFT JOIN`` and ``RIGHT JOIN``.
  ```sql
    SELECT *
    FROM tableOne
    FULL JOIN tableTwo
    ON tableOne.columnY EQUAL tableTwo.columnX;
  ```
  In this case, this command will return all columns from ``tableOne`` and ``tableTwo`` for rows
  fulfilling condition
  ``tableOne.columnY EQUAL tableTwo.columnX`` (value of ``columnY`` in ``tableOne`` is equal the
  value of ``columnX`` in
  ``tableTwo``).

* ***MIN()*** is used to return the smallest value in a specified column.
  ```sql
    SELECT MIN(columnName)
    FROM tableName;
  ```
  In this case, this command will return the smallest value found in the column ``columnName`` of
  ``tableName``.

* ***MAX()*** is used to return the largest value in a specified column.
  ```sql
  SELECT MAX(columnName)
  FROM tableName;
  ```
  This command will return the largest value found in the column ``columnName`` of ``tableName``.

* ***COUNT()*** is used to return the number of rows that match a given condition or the total
  number of rows in a
  specified column.
  ```sql
  SELECT COUNT(columnName)
  FROM tableName;
  ```
  This command will return the number of rows in the ``columnName`` of ``tableName``.

* ***SUM()*** is used to return the total sum of the values in a specified numerical column.
  ```sql
  SELECT SUM(columnName)
  FROM tableName;
  ```
  This command will return the total sum of all values in the numerical column ``columnName`` of
  ``tableName``.

* ***AVG()*** is used to return the average of values in a specified numerical column.
   ```sql
  SELECT AVG(columnName)
  FROM tableName;
   ```
  This command will return the average of all values in the numerical column ``columnName`` of
  ``tableName``.

## DOCKER

To build your docker image run this command in root directory:

```shell
docker build -t go4sql:test .
```

### Run docker in interactive stream mode

To run this docker image in interactive stream mode use this command:

```shell
docker run -i go4sql:test -stream
```

### Run docker in socket mode

To run this docker image in socket mode use this command:

```shell
docker run go4sql:test -socket
```

### Run docker in file mode

**NOT RECOMMENDED**

Alternatively you can run a docker image in file mode:

```shell
docker run -i go4sql:test -file <PATH_TO_FILE>
```

## HELM

To create a pod deployment using helm chart, there is configuration under `./helm` directory.

Commands:

```shell
cd ./helm
helm install go4sql_pod_name GO4SQL/
```

To check status of pod, use:

```shell
kubectl get pods
```
