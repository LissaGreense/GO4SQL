package modes

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/LissaGreense/GO4SQL/ast"
	"github.com/LissaGreense/GO4SQL/engine"
	"github.com/LissaGreense/GO4SQL/lexer"
	"github.com/LissaGreense/GO4SQL/parser"
	"io"
	"log"
	"net"
	"os"
	"strconv"
)

// HandleFileMode - Handle GO4SQL use case where client sends input via text file
func HandleFileMode(filePath string, engine *engine.DbEngine) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	sequences, err := bytesToSequences(content)
	if err != nil {
		fmt.Println(err)
		return fmt.Errorf("parsing failed with %d syntax error(s)", countErrors(err))
	}
	evaluate, err := engine.Evaluate(sequences)
	if err != nil {
		return err
	}
	fmt.Print(evaluate)
	return nil
}

// HandleStreamMode - Handle GO4SQL use case where client sends input via stdin
func HandleStreamMode(engine *engine.DbEngine) error {
	printBanner()
	reader := bufio.NewScanner(os.Stdin)
	for reader.Scan() {
		sequences, err := bytesToSequences(reader.Bytes())
		if err != nil {
			fmt.Println(err)
		} else {
			evaluate, err := engine.Evaluate(sequences)
			if err != nil {
				fmt.Print(err)
			} else {
				fmt.Print(evaluate)
			}
		}
	}
	return reader.Err()
}

// HandleSocketMode - Handle GO4SQL use case where client sends input via socket protocol
func HandleSocketMode(port int, engine *engine.DbEngine) {
	printBanner()
	listener, err := net.Listen("tcp", "localhost:"+strconv.Itoa(port))
	log.Printf("Starting Socket Server on %d port\n", port)

	if err != nil {
		log.Fatal(err.Error())
	}

	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Fatal("Error:", err)
		}
	}(listener)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		go handleSocketClient(conn, engine)
	}
}

func bytesToSequences(content []byte) (*ast.Sequence, error) {
	lex := lexer.RunLexer(string(content))
	parserInstance := parser.New(lex)
	sequences, err := parserInstance.ParseSequence()
	return sequences, err
}

// countErrors - Return how many errors are wrapped in err (parser joins all syntax errors into one)
func countErrors(err error) int {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return len(joined.Unwrap())
	}
	return 1
}

func handleSocketClient(conn net.Conn, engine *engine.DbEngine) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Printf("Error closing connection %s: %v\n", conn.RemoteAddr(), err)
		}
	}(conn)

	buffer := make([]byte, 2048)

	for {
		n, err := conn.Read(buffer)
		if n == 0 && errors.Is(err, io.EOF) {
			return
		}
		if err != nil && !errors.Is(err, io.EOF) {
			// A broken client (e.g. connection reset) only drops its own connection
			log.Printf("Dropping connection %s, read failed: %v\n", conn.RemoteAddr(), err)
			return
		}
		sequences, err := bytesToSequences(buffer[:n])

		var commandResult string
		if err != nil {
			// Report every syntax error to the client, one per line, and keep serving
			_, err = conn.Write([]byte(err.Error() + "\n"))
		} else if commandResult, err = engine.Evaluate(sequences); err != nil {
			_, err = conn.Write([]byte(err.Error()))
		} else if len(commandResult) > 0 {
			_, err = conn.Write([]byte(commandResult))
		}

		if err != nil {
			log.Printf("Dropping connection %s, write failed: %v\n", conn.RemoteAddr(), err)
			return
		}

		log.Printf("Received: %s\n", buffer[:n])
	}
}
