package modes

import (
	"net"
	"testing"
	"time"

	"github.com/LissaGreense/GO4SQL/engine"
)

func TestHandleSocketClient(t *testing.T) {
	exchanges := []struct {
		message          string
		expectedResponse string
	}{
		{"CREATE TABLE tbl( one INT ); INSERT INTO tbl VALUES( 1 ); INSERT INTO tbl VALUES( 2 );",
			"Table 'tbl' has been created\nData Inserted\nData Inserted\n"},
		// Shorter than the previous message, so leftover bytes in the buffer must not be parsed
		{"DROP TABLE IF EXISTS a;", "Table 'a' doesn't exist, skipped\n"},
		{"SELEC bad;", "syntax error, invalid command found: {SELEC}"},
		{"SELECT * FROM missing;", "table with the name of missing doesn't exist"},
		{"SELECT * FROM tbl WHERE one EQUAL 1;", "+-----+\n| one |\n+-----+\n|   1 |\n+-----+\n"},
	}

	client, server := net.Pipe()
	done := make(chan struct{})
	go func() {
		handleSocketClient(server, engine.New())
		close(done)
	}()

	buffer := make([]byte, 2048)
	for i, exchange := range exchanges {
		if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := client.Write([]byte(exchange.message)); err != nil {
			t.Fatalf("[%d] write failed: %s", i, err)
		}
		n, err := client.Read(buffer)
		if err != nil {
			t.Fatalf("[%d] read failed: %s", i, err)
		}
		if response := string(buffer[:n]); response != exchange.expectedResponse {
			t.Errorf("[%d] expected response:\n%q\ngot:\n%q", i, exchange.expectedResponse, response)
		}
	}

	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler did not return after the client disconnected")
	}
}
