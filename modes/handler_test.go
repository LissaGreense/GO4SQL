package modes

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LissaGreense/GO4SQL/engine"
)

const multiErrorInput = "CREATE TBLE tbl1( one TEXT ); CREATE TABLE tbl2( two INT ); INSERT tbl2 VALUES( 1 );"

const multiErrorOutput = "syntax error, expecting: {TABLE}, got: {IDENT}\n" +
	"syntax error, expecting: {INTO}, got: {IDENT}\n"

func TestHandleFileModeWithMultipleErrors(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "input.sql")
	if err := os.WriteFile(filePath, []byte(multiErrorInput), 0o600); err != nil {
		t.Fatal(err)
	}

	var err error
	output := captureStdout(t, func() {
		err = HandleFileMode(filePath, engine.New())
	})

	if output != multiErrorOutput {
		t.Fatalf("Was expecting output:\n%q\nbut it was:\n%q", multiErrorOutput, output)
	}
	expectedError := "parsing failed with 2 syntax error(s)"
	if err == nil || err.Error() != expectedError {
		t.Fatalf("Was expecting error: {%s}, but it was: {%v}", expectedError, err)
	}
}

func TestHandleStreamModeWithMultipleErrors(t *testing.T) {
	input := multiErrorInput + "\n" +
		"CREATE TABLE tbl( one INT ); INSERT INTO tbl VALUES( 1 );\n"
	expectedOutput := multiErrorOutput +
		"Table 'tbl' has been created\n" +
		"Data Inserted\n"

	stdinReader, stdinWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdin := os.Stdin
	os.Stdin = stdinReader
	defer func() { os.Stdin = originalStdin }()

	go func() {
		_, _ = stdinWriter.WriteString(input)
		_ = stdinWriter.Close()
	}()

	var streamErr error
	output := captureStdout(t, func() {
		streamErr = HandleStreamMode(engine.New())
	})

	if streamErr != nil {
		t.Fatalf("Got error from stream mode: %s", streamErr)
	}
	if output != expectedOutput {
		t.Fatalf("Was expecting output:\n%q\nbut it was:\n%q", expectedOutput, output)
	}
}

func TestHandleSocketClientWithMultipleErrors(t *testing.T) {
	client, server := net.Pipe()
	done := make(chan struct{})
	go func() {
		handleSocketClient(server, engine.New())
		close(done)
	}()

	// Parse errors are sent back to the client and the connection keeps being served
	expectSocketResponse(t, client, multiErrorInput, multiErrorOutput)
	expectSocketResponse(t, client, "CREATE TABLE tbl( one INT );", "Table 'tbl' has been created\n")

	_ = client.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Socket handler didn't return after client disconnected")
	}
}

func TestHandleSocketClientDropsOnlyBrokenConnection(t *testing.T) {
	tests := []struct {
		name        string
		breakClient func(t *testing.T, client net.Conn, server net.Conn)
	}{
		{
			// Client disconnects before reading the response, so the write fails
			name: "write failure",
			breakClient: func(t *testing.T, client net.Conn, server net.Conn) {
				if _, err := client.Write([]byte("CREATE TABLE tbl( one INT ); SELECT * FROM tbl;")); err != nil {
					t.Fatal(err)
				}
				_ = client.Close()
			},
		},
		{
			name: "read failure",
			breakClient: func(t *testing.T, client net.Conn, server net.Conn) {
				if err := server.SetReadDeadline(time.Now()); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			done := make(chan struct{})

			go func() {
				// log.Fatal here would exit the whole test binary instead of returning
				handleSocketClient(server, engine.New())
				close(done)
			}()
			tt.breakClient(t, client, server)

			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("Socket handler didn't drop the broken connection")
			}
		})
	}
}

func expectSocketResponse(t *testing.T, client net.Conn, request string, expectedResponse string) {
	t.Helper()
	if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Write([]byte(request)); err != nil {
		t.Fatal(err)
	}
	response := make([]byte, len(expectedResponse))
	if _, err := io.ReadFull(client, response); err != nil {
		t.Fatalf("Failed to read response for {%s}: %s", request, err)
	}
	if string(response) != expectedResponse {
		t.Fatalf("Was expecting response:\n%q\nbut it was:\n%q", expectedResponse, response)
	}
}

func captureStdout(t *testing.T, action func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = originalStdout }()

	outputChannel := make(chan string)
	go func() {
		var buffer bytes.Buffer
		_, _ = io.Copy(&buffer, reader)
		outputChannel <- buffer.String()
	}()

	action()
	_ = writer.Close()
	return <-outputChannel
}
