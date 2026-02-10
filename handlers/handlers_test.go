package handlers

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestServer_NewServer(t *testing.T) {
	server := NewServer(10)
	if server == nil {
		t.Fatal("NewServer should return non-nil server")
	}
}

func TestServer_registerClient_Success(t *testing.T) {
	server := NewServer(2)

	// Create mock connections
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Test registration within limit
	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Errorf("registerClient should succeed within limit, got error: %v", err)
	}

	// Test second registration
	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err = server.registerClient("Bob", conn3)
	if err != nil {
		t.Errorf("registerClient should succeed within limit, got error: %v", err)
	}
}

func TestServer_registerClient_ServerFull(t *testing.T) {
	server := NewServer(1)

	// Register first client
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("First registration should succeed: %v", err)
	}

	// Try to register second client (should fail)
	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err = server.registerClient("Bob", conn3)
	if err == nil {
		t.Error("registerClient should fail when server is full")
	}
	if err != ErrServerFull {
		t.Errorf("Expected ErrServerFull, got %v", err)
	}
}

func TestServer_registerClient_NameTaken(t *testing.T) {
	server := NewServer(10)

	// Register first client
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("First registration should succeed: %v", err)
	}

	// Try to register with same name
	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err = server.registerClient("Alice", conn3)
	if err == nil {
		t.Error("registerClient should fail when name is taken")
	}
	if err != ErrNameTaken {
		t.Errorf("Expected ErrNameTaken, got %v", err)
	}
}

func TestServer_unregisterClient(t *testing.T) {
	server := NewServer(10)

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Register client
	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Registration should succeed: %v", err)
	}

	// Unregister client
	server.unregisterClient("Alice")

	// Should be able to register with same name again
	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err = server.registerClient("Alice", conn3)
	if err != nil {
		t.Errorf("Should be able to register after unregistering: %v", err)
	}
}

func TestServer_getClient(t *testing.T) {
	server := NewServer(10)

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Test getting non-existent client
	client := server.getClient("NonExistent")
	if client != nil {
		t.Error("getClient should return nil for non-existent client")
	}

	// Register and get client
	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Registration should succeed: %v", err)
	}

	client = server.getClient("Alice")
	if client == nil {
		t.Error("getClient should return client for existing name")
	}
	if client.Name != "Alice" {
		t.Errorf("Client name should be Alice, got %s", client.Name)
	}
}

func TestServer_appendHistory(t *testing.T) {
	server := NewServer(10)

	// Test appending to history
	server.appendHistory("Test message 1")
	server.appendHistory("Test message 2")

	// We can't directly access history, but we can test through sendHistory
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Registration should succeed: %v", err)
	}

	client := server.getClient("Alice")
	if client == nil {
		t.Fatal("Client should exist")
	}

	// Start reading from client's output channel
	go func() {
		for range client.Out {
			// Consume messages to prevent blocking
		}
	}()

	server.sendHistory(client)

	// Give some time for messages to be sent
	time.Sleep(100 * time.Millisecond)
}

func TestServer_broadcast(t *testing.T) {
	server := NewServer(10)

	// Register two clients
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Alice registration should succeed: %v", err)
	}

	err = server.registerClient("Bob", conn3)
	if err != nil {
		t.Fatalf("Bob registration should succeed: %v", err)
	}

	alice := server.getClient("Alice")
	bob := server.getClient("Bob")

	if alice == nil || bob == nil {
		t.Fatal("Clients should exist")
	}

	// Start consuming messages to prevent blocking
	var aliceMessages, bobMessages []string
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		for msg := range alice.Out {
			aliceMessages = append(aliceMessages, msg)
			if len(aliceMessages) >= 1 {
				return
			}
		}
	}()

	go func() {
		defer wg.Done()
		for msg := range bob.Out {
			bobMessages = append(bobMessages, msg)
			if len(bobMessages) >= 1 {
				return
			}
		}
	}()

	// Broadcast message
	server.broadcast("Test broadcast message", "")

	// Wait for messages to be received
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(1 * time.Second):
		t.Error("Timeout waiting for broadcast messages")
	}

	// Close channels to stop goroutines
	close(alice.Out)
	close(bob.Out)
}

func TestServer_broadcastWithExclusion(t *testing.T) {
	server := NewServer(10)

	// Register two clients
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Alice registration should succeed: %v", err)
	}

	err = server.registerClient("Bob", conn3)
	if err != nil {
		t.Fatalf("Bob registration should succeed: %v", err)
	}

	alice := server.getClient("Alice")
	bob := server.getClient("Bob")

	if alice == nil || bob == nil {
		t.Fatal("Clients should exist")
	}

	// Start consuming messages
	var aliceReceived, bobReceived bool
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		select {
		case <-alice.Out:
			aliceReceived = true
		case <-time.After(500 * time.Millisecond):
			// Alice should not receive the message
		}
	}()

	go func() {
		defer wg.Done()
		select {
		case <-bob.Out:
			bobReceived = true
		case <-time.After(500 * time.Millisecond):
			t.Error("Bob should have received the message")
		}
	}()

	// Broadcast message excluding Alice
	server.broadcast("Test broadcast message", "Alice")

	wg.Wait()

	if aliceReceived {
		t.Error("Alice should not have received the message (excluded)")
	}
	if !bobReceived {
		t.Error("Bob should have received the message")
	}

	// Close channels
	close(alice.Out)
	close(bob.Out)
}

func TestServer_renameClient(t *testing.T) {
	server := NewServer(10)

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Register client
	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Registration should succeed: %v", err)
	}

	// Rename client
	success := server.renameClient("Alice", "AliceNew")
	if !success {
		t.Error("renameClient should succeed for existing client")
	}

	// Check old name doesn't exist
	oldClient := server.getClient("Alice")
	if oldClient != nil {
		t.Error("Old name should not exist after rename")
	}

	// Check new name exists
	newClient := server.getClient("AliceNew")
	if newClient == nil {
		t.Error("New name should exist after rename")
	}
	if newClient.Name != "AliceNew" {
		t.Errorf("Client name should be AliceNew, got %s", newClient.Name)
	}
}

func TestServer_renameClient_NonExistent(t *testing.T) {
	server := NewServer(10)

	// Try to rename non-existent client
	success := server.renameClient("NonExistent", "NewName")
	if success {
		t.Error("renameClient should fail for non-existent client")
	}
}

func TestServer_ConcurrentRegistrations(t *testing.T) {
	server := NewServer(50)

	const numClients = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	var successCount int

	// Concurrent registrations
	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			conn1, conn2 := net.Pipe()
			defer conn1.Close()
			defer conn2.Close()

			name := fmt.Sprintf("User%d", id)
			err := server.registerClient(name, conn1)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()

				// Clean up
				server.unregisterClient(name)
			}
		}(i)
	}

	wg.Wait()

	if successCount != numClients {
		t.Errorf("Expected %d successful registrations, got %d", numClients, successCount)
	}
}

// Helper function to create a test server with real TCP connections
func createTestServer(t *testing.T) (*Server, string, func()) {
	t.Helper()

	server := NewServer(10)

	// Find a free port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}

	addr := listener.Addr().String()

	// Start accepting connections
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return // Listener closed
			}
			go HandleClient(server, conn)
		}
	}()

	cleanup := func() {
		listener.Close()
	}

	return server, addr, cleanup
}

func TestHandleClient_Integration(t *testing.T) {
	_, addr, cleanup := createTestServer(t)
	defer cleanup()

	// Connect client
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// Read welcome banner
	var banner strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("Failed to read banner: %v", err)
		}
		banner.WriteString(line)
		if strings.Contains(line, "[ENTER YOUR NAME]") {
			break
		}
	}

	bannerText := banner.String()
	if !strings.Contains(bannerText, "Welcome to TCP-Chat!") {
		t.Error("Banner should contain welcome message")
	}

	// Send name
	_, err = conn.Write([]byte("TestUser\n"))
	if err != nil {
		t.Fatalf("Failed to send name: %v", err)
	}

	// Read join confirmation
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("Failed to read join confirmation: %v", err)
	}

	if !strings.Contains(line, "You have joined the chat") {
		t.Errorf("Expected join confirmation, got: %s", line)
	}
}

func TestServer_systemBroadcast(t *testing.T) {
	server := NewServer(10)

	// Register two clients
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	conn3, conn4 := net.Pipe()
	defer conn3.Close()
	defer conn4.Close()

	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Alice registration should succeed: %v", err)
	}

	err = server.registerClient("Bob", conn3)
	if err != nil {
		t.Fatalf("Bob registration should succeed: %v", err)
	}

	alice := server.getClient("Alice")
	bob := server.getClient("Bob")

	if alice == nil || bob == nil {
		t.Fatal("Clients should exist")
	}

	// Start consuming messages
	var aliceReceived, bobReceived bool
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		select {
		case <-alice.Out:
			aliceReceived = true
		case <-time.After(500 * time.Millisecond):
			// Alice should not receive the message (excluded)
		}
	}()

	go func() {
		defer wg.Done()
		select {
		case <-bob.Out:
			bobReceived = true
		case <-time.After(500 * time.Millisecond):
			t.Error("Bob should have received the message")
		}
	}()

	// System broadcast excluding Alice
	server.systemBroadcast("System message", "Alice")

	wg.Wait()

	if aliceReceived {
		t.Error("Alice should not have received the system message (excluded)")
	}
	if !bobReceived {
		t.Error("Bob should have received the system message")
	}

	// Close channels
	close(alice.Out)
	close(bob.Out)
}

func TestServer_handleCommand_Nick(t *testing.T) {
	server := NewServer(10)

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Register client
	err := server.registerClient("Alice", conn1)
	if err != nil {
		t.Fatalf("Registration should succeed: %v", err)
	}

	// Test /nick command
	handled, newName := server.handleCommand("/nick Bob", "Alice", conn1)
	if !handled {
		t.Error("handleCommand should handle /nick command")
	}
	if newName != "Bob" {
		t.Errorf("Expected new name 'Bob', got '%s'", newName)
	}

	// Verify the rename happened
	oldClient := server.getClient("Alice")
	if oldClient != nil {
		t.Error("Old name should not exist after rename")
	}

	newClient := server.getClient("Bob")
	if newClient == nil {
		t.Error("New name should exist after rename")
	}
}

func TestServer_handleCommand_InvalidCommand(t *testing.T) {
	server := NewServer(10)

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// Test invalid command
	handled, newName := server.handleCommand("/invalid", "Alice", conn1)
	if handled {
		t.Error("handleCommand should not handle invalid command")
	}
	if newName != "" {
		t.Errorf("Expected empty new name for invalid command, got '%s'", newName)
	}
}
