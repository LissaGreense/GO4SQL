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
		return err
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
			fmt.Print(err)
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

func handleSocketClient(conn net.Conn, engine *engine.DbEngine) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Println("Error:", err)
		}
	}(conn)

	buffer := make([]byte, 2048)

	for {
		n, readErr := conn.Read(buffer)
		if n > 0 {
			log.Printf("Received: %s\n", buffer[:n])

			response := evaluateSocketMessage(buffer[:n], engine)
			if len(response) > 0 {
				if _, err := conn.Write([]byte(response)); err != nil {
					log.Println("Error:", err)
					return
				}
			}
		}

		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				log.Println("Error:", readErr)
			}
			return
		}
	}
}

// evaluateSocketMessage - Return the result of the message, or the error text so the client sees what went wrong
func evaluateSocketMessage(message []byte, engine *engine.DbEngine) string {
	sequences, err := bytesToSequences(message)
	if err != nil {
		return err.Error()
	}

	commandResult, err := engine.Evaluate(sequences)
	if err != nil {
		return err.Error()
	}
	return commandResult
}
