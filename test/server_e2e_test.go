package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	// Prefix: [YYYY-MM-DD HH:MM:SS][name]:
	timestampLineRegexp = regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\]\[[^\]]+\]:`)
	welcomeFragment     = "Welcome to TCP-Chat!"
	// Do not enforce trailing space; some servers may not include one.
	promptToken        = "[ENTER YOUR NAME]"
	listeningToken     = "Listening on the port"
	defaultReadTimeout = 3 * time.Second
	readChunkTimeout   = 200 * time.Millisecond
)

func TestWelcomePromptAppearsOnConnect(t *testing.T) {
	port := pickFreePort(t)
	stop := startServerProc(t, port)
	defer stop()

	client := dialClient(t, port)
	defer client.close()

	got := client.readUntilContains(welcomeFragment, 5*time.Second)
	if !strings.Contains(got, welcomeFragment) {
		t.Fatalf("expected welcome banner, got %q", got)
	}
	_ = client.readUntilContains(promptToken, 3*time.Second)
}

func TestBroadcastFormatAndHistory(t *testing.T) {
	port := pickFreePort(t)
	stop := startServerProc(t, port)
	defer stop()

	// Alice joins and sends "hello".
	alice := dialClient(t, port)
	defer alice.close()
	alice.registerName("Alice")

	// Alice sends; we DO NOT require echo to self (spec only requires others receive).
	alice.sendLine("hello")

	// Give Alice's message time to be processed and added to history
	time.Sleep(100 * time.Millisecond)

	// Bob joins and should receive history containing Alice's message (stamped).
	bob := dialClient(t, port)
	defer bob.close()
	bob.registerName("Bob")

	// Bob will receive: "You have joined the chat" + screen clear + history + join notification
	// We need to read through the join messages and screen clearing to get to the history
	var historyLine string
	var found bool

	// Read multiple lines until we find Alice's timestamped message
	for i := 0; i < 10; i++ {
		line := strings.TrimRight(bob.readLine(), "\r\n")
		if line == "" {
			continue // Skip empty lines
		}
		// Skip control sequences and join messages
		if strings.Contains(line, "\x1b[") || strings.Contains(line, "You have joined") || strings.Contains(line, "has joined the chat") {
			continue
		}
		if timestampLineRegexp.MatchString(line) && strings.Contains(line, "[Alice]:") && strings.Contains(line, "hello") {
			historyLine = line
			found = true
			break
		}
	}

	if !found {
		t.Fatalf("expected to find Alice's timestamped 'hello' message in history")
	}

	// Verify the format
	if !strings.Contains(historyLine, "[Alice]:") || !strings.Contains(historyLine, "hello") {
		t.Fatalf("expected history to contain Alice's 'hello', got %q", historyLine)
	}

	// Live message flow: Alice sends again; Bob receives stamped line.
	alice.sendLine("again")

	// Read lines until we find the "again" message (skip any remaining history or join messages)
	var liveLine string
	var foundLive bool
	for i := 0; i < 10; i++ {
		line := strings.TrimRight(bob.readLine(), "\r\n")
		if line == "" {
			continue
		}
		// Skip control sequences and join messages
		if strings.Contains(line, "\x1b[") || strings.Contains(line, "has joined the chat") {
			continue
		}
		if timestampLineRegexp.MatchString(line) && strings.Contains(line, "[Alice]:") && strings.Contains(line, "again") {
			liveLine = line
			foundLive = true
			break
		}
	}

	if !foundLive {
		t.Fatalf("expected to find Alice's live 'again' message")
	}

	if !strings.Contains(liveLine, "[Alice]:") || !strings.Contains(liveLine, "again") {
		t.Fatalf("expected live message from Alice with 'again', got %q", liveLine)
	}
}

func TestMaxConnectionsLimit(t *testing.T) {
	port := pickFreePort(t)
	stop := startServerProc(t, port)
	defer stop()

	var clients []*chatClient
	for i := 0; i < 10; i++ {
		c := dialClient(t, port)
		clients = append(clients, c)
		c.registerName(fmt.Sprintf("User%d", i))
	}
	for _, c := range clients {
		defer c.close()
	}

	// 11th client: server may (a) close immediately, (b) show prompt then refuse, or (c) print a refusal and close.
	extra := dialClient(t, port)
	defer extra.close()

	// Try to read a bit; if we get the prompt, send a name and expect either a refusal message or a close.
	var got string
	got = extra.readSome(750 * time.Millisecond)

	if strings.Contains(got, promptToken) {
		extra.sendLine("Extra")
		// After sending name, either we get an error/refusal line or the server closes.
		got = extra.readSome(750 * time.Millisecond)
		if got == "" {
			// If nothing readable, assert that the connection closed.
			extra.expectClosed()
			return
		}
		// Accept common keywords; do not overfit wording.
		gl := strings.ToLower(got)
		if !(strings.Contains(gl, "max") || strings.Contains(gl, "limit") || strings.Contains(gl, "full")) {
			// If not clearly refused, then connection should close quickly.
			extra.expectClosed()
		}
		return
	}

	// If no prompt was seen, server may have already closed the connection or printed a refusal immediately.
	if got != "" {
		gl := strings.ToLower(got)
		if strings.Contains(gl, "max") || strings.Contains(gl, "limit") || strings.Contains(gl, "full") {
			return
		}
	}

	// Otherwise, expect the server to close.
	extra.expectClosed()
}

// --- Helpers ---

func pickFreePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	return fmt.Sprintf("%d", port)
}

func startServerProc(t *testing.T, port string) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "go", "run", ".", port)
	cmd.Dir = ".."

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}

	procDone := make(chan error, 1)
	go func() { procDone <- cmd.Wait() }()

	readyCh := make(chan struct{})
	errCh := make(chan error, 2)
	var once sync.Once

	consume := func(r io.ReadCloser) {
		defer r.Close()
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, listeningToken) {
				once.Do(func() { close(readyCh) })
			}
		}
		if err := scanner.Err(); err != nil {
			errCh <- err
		}
	}

	go consume(stdout)
	go consume(stderr)

	select {
	case <-readyCh:
	case err := <-errCh:
		t.Fatalf("server startup error: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatalf("server startup timeout")
	}

	return func() {
		cancel()
		<-procDone
	}
}

type chatClient struct {
	conn net.Conn
}

func dialClient(t *testing.T, port string) *chatClient {
	t.Helper()
	conn, err := net.Dial("tcp", "127.0.0.1:"+port)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return &chatClient{conn: conn}
}

func (c *chatClient) close() {
	c.conn.Close()
}

func (c *chatClient) readUntilContains(target string, timeout time.Duration) string {
	var buf strings.Builder
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	defer c.conn.SetReadDeadline(time.Time{})

	b := make([]byte, 1024)
	for {
		n, err := c.conn.Read(b)
		if err != nil {
			break
		}
		buf.Write(b[:n])
		if strings.Contains(buf.String(), target) {
			break
		}
	}
	return buf.String()
}

func (c *chatClient) readLine() string {
	var buf strings.Builder
	c.conn.SetReadDeadline(time.Now().Add(defaultReadTimeout))
	defer c.conn.SetReadDeadline(time.Time{})

	b := make([]byte, 1)
	for {
		n, err := c.conn.Read(b)
		if err != nil || n == 0 {
			break
		}
		buf.WriteByte(b[0])
		if b[0] == '\n' {
			break
		}
	}
	return buf.String()
}

func (c *chatClient) readSome(timeout time.Duration) string {
	var buf strings.Builder
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	defer c.conn.SetReadDeadline(time.Time{})

	b := make([]byte, 1024)
	for {
		n, err := c.conn.Read(b)
		if err != nil {
			break
		}
		buf.Write(b[:n])
		// Continue reading for a bit to get more data
		c.conn.SetReadDeadline(time.Now().Add(readChunkTimeout))
	}
	return buf.String()
}

func (c *chatClient) sendLine(msg string) {
	c.conn.Write([]byte(msg + "\n"))
}

func (c *chatClient) registerName(name string) {
	c.readUntilContains(promptToken, 3*time.Second)
	c.sendLine(name)
}

func (c *chatClient) expectClosed() {
	// Try to read; if connection is closed, this should fail quickly
	c.conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	defer c.conn.SetReadDeadline(time.Time{})

	b := make([]byte, 1)
	_, err := c.conn.Read(b)
	if err == nil {
		// Connection is still open, this is unexpected
		panic("expected connection to be closed but it's still open")
	}
}
