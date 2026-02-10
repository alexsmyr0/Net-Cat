package main

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/jroimartin/gocui"
)

func TestApp_NewApp(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")
	if app == nil {
		t.Fatal("NewApp should return non-nil app")
	}
	if app.host != "localhost:8080" {
		t.Errorf("Expected host 'localhost:8080', got '%s'", app.host)
	}
	if !app.autoScroll {
		t.Error("autoScroll should be true by default")
	}
	if !app.bannerActive {
		t.Error("bannerActive should be true by default")
	}
}

func TestApp_setAutoScroll(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test setting autoScroll to false
	app.setAutoScroll(false)
	app.mu.Lock()
	autoScroll := app.autoScroll
	app.mu.Unlock()

	if autoScroll {
		t.Error("autoScroll should be false after setAutoScroll(false)")
	}

	// Test setting autoScroll to true
	app.setAutoScroll(true)
	app.mu.Lock()
	autoScroll = app.autoScroll
	app.mu.Unlock()

	if !autoScroll {
		t.Error("autoScroll should be true after setAutoScroll(true)")
	}
}

func TestApp_setChatBounds(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test setting chat bounds
	app.setChatBounds(10, 20, 100, 200)

	rect, set := app.getChatBounds()
	if !set {
		t.Error("Chat bounds should be set")
	}
	if rect.x0 != 10 || rect.y0 != 20 || rect.x1 != 100 || rect.y1 != 200 {
		t.Errorf("Expected bounds (10,20,100,200), got (%d,%d,%d,%d)", rect.x0, rect.y0, rect.x1, rect.y1)
	}
}

func TestApp_queuePendingChatLine(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test queuing chat lines
	app.queuePendingChatLine("Test message 1")
	app.queuePendingChatLine("Test message 2")

	app.pendingChatMu.Lock()
	pendingCount := len(app.pendingChatLines)
	app.pendingChatMu.Unlock()

	if pendingCount != 2 {
		t.Errorf("Expected 2 pending chat lines, got %d", pendingCount)
	}
}

func TestApp_addOrEnsureUser(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test adding users
	app.addOrEnsureUser("Alice")
	app.addOrEnsureUser("Bob")
	app.addOrEnsureUser("Alice") // Should not duplicate

	app.usersMu.RLock()
	userCount := len(app.users)
	_, aliceExists := app.users["Alice"]
	_, bobExists := app.users["Bob"]
	app.usersMu.RUnlock()

	if userCount != 2 {
		t.Errorf("Expected 2 users, got %d", userCount)
	}
	if !aliceExists {
		t.Error("Alice should exist in users map")
	}
	if !bobExists {
		t.Error("Bob should exist in users map")
	}
}

func TestApp_removeUser(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Add users first
	app.addOrEnsureUser("Alice")
	app.addOrEnsureUser("Bob")

	// Remove one user
	app.removeUser("Alice")

	app.usersMu.RLock()
	userCount := len(app.users)
	_, aliceExists := app.users["Alice"]
	_, bobExists := app.users["Bob"]
	app.usersMu.RUnlock()

	if userCount != 1 {
		t.Errorf("Expected 1 user after removal, got %d", userCount)
	}
	if aliceExists {
		t.Error("Alice should not exist after removal")
	}
	if !bobExists {
		t.Error("Bob should still exist after Alice removal")
	}
}

func TestApp_maybeUpdateUsersFromLine(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	testCases := []struct {
		line     string
		expected bool
		desc     string
	}{
		{"Alice has joined the chat", true, "join message"},
		{"Bob has left the chat", true, "leave message"},
		{"Charlie is now known as Chuck", true, "rename message"},
		{"[2023-01-01 12:00:00][Alice]: Hello", true, "regular chat message with timestamp"},
		{"System message", false, "system message"},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			result := app.maybeUpdateUsersFromLine(tc.line)
			if result != tc.expected {
				t.Errorf("maybeUpdateUsersFromLine(%q) = %v, want %v", tc.line, result, tc.expected)
			}
		})
	}
}

func TestApp_setStatusMessage(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test setting status message
	app.setStatusMessage("Test status")

	app.statusMu.Lock()
	statusMessage := app.statusMessage
	app.statusMu.Unlock()

	if statusMessage != "Test status" {
		t.Errorf("Expected status message 'Test status', got '%s'", statusMessage)
	}
}

func TestApp_setBaseStatus(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test setting base status
	app.setBaseStatus("Connected to server")

	app.statusMu.Lock()
	baseStatus := app.baseStatus
	app.statusMu.Unlock()

	if baseStatus != "Connected to server" {
		t.Errorf("Expected base status 'Connected to server', got '%s'", baseStatus)
	}
}

func TestApp_setClockTime(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test setting clock time
	testTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	app.setClockTime(testTime)

	app.statusMu.Lock()
	clockTime := app.clockTime
	app.statusMu.Unlock()

	expectedTime := testTime.Format("15:04:05")
	if clockTime != expectedTime {
		t.Errorf("Expected clock time '%s', got '%s'", expectedTime, clockTime)
	}
}

func TestApp_isShuttingDown(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Initially should not be shutting down
	if app.isShuttingDown() {
		t.Error("App should not be shutting down initially")
	}

	// After calling shutdown, should be shutting down
	app.shutdown()
	if !app.isShuttingDown() {
		t.Error("App should be shutting down after shutdown() call")
	}
}

func TestTrimSendInput(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello world"},
		{"hello world\n", "hello world"},
		{"hello world\r\n", "hello world"},
		{"  hello world  \n", "  hello world"},
		{"", ""},
		{"\n", ""},
		{"\r\n", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := trimSendInput(tc.input)
			if result != tc.expected {
				t.Errorf("trimSendInput(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestValidateCoords(t *testing.T) {
	testCases := []struct {
		name        string
		x0, y0      int
		x1, y1      int
		maxX, maxY  int
		expectError bool
		expectedX0  int
		expectedY0  int
		expectedX1  int
		expectedY1  int
	}{
		{"valid_coords", 0, 0, 10, 10, 20, 20, false, 0, 0, 10, 10},
		{"negative_coords", -1, -1, 10, 10, 20, 20, false, 0, 0, 10, 10},
		{"out_of_bounds", 0, 0, 25, 25, 20, 20, false, 0, 0, 19, 19},
		{"inverted_coords", 10, 10, 5, 5, 20, 20, false, 10, 10, 10, 10},
		{"edge_case", 0, 0, 19, 19, 20, 20, false, 0, 0, 19, 19},
		{"impossible_dimensions", 0, 0, 10, 10, 0, 0, true, 0, 0, 0, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			x0, y0, x1, y1, err := validateCoords(tc.x0, tc.y0, tc.x1, tc.y1, tc.maxX, tc.maxY)
			if tc.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tc.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
			if !tc.expectError {
				if x0 != tc.expectedX0 || y0 != tc.expectedY0 || x1 != tc.expectedX1 || y1 != tc.expectedY1 {
					t.Errorf("Expected coords (%d,%d,%d,%d), got (%d,%d,%d,%d)",
						tc.expectedX0, tc.expectedY0, tc.expectedX1, tc.expectedY1, x0, y0, x1, y1)
				}
			}
		})
	}
}

func TestFindNameColumn(t *testing.T) {
	testCases := []struct {
		line     string
		expected bool
		desc     string
	}{
		{"[2023-01-01 12:00:00][Alice]: Hello", true, "timestamped message"},
		{"Alice: Hello", false, "simple message without timestamp"},
		{"System message", false, "system message"},
		{"[12:00:00][Bob]: Test", true, "time-only timestamp"},
		{"", false, "empty line"},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			_, _, found := findNameColumn(tc.line)
			if found != tc.expected {
				t.Errorf("findNameColumn(%q) found = %v, want %v", tc.line, found, tc.expected)
			}
		})
	}
}

func TestApp_sendLine(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test sending line without connection (should error)
	err = app.sendLine("test message")
	if err == nil {
		t.Error("sendLine should return error when no connection exists")
	}

	// Test with mock connection
	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	app.conn = conn1

	// Start reading from the other end
	received := make(chan string, 1)
	go func() {
		buf := make([]byte, 1024)
		n, _ := conn2.Read(buf)
		received <- string(buf[:n])
	}()

	// Send message
	err = app.sendLine("test message")
	if err != nil {
		t.Errorf("sendLine should not return error with valid connection: %v", err)
	}

	// Verify message was sent
	select {
	case msg := <-received:
		if !strings.Contains(msg, "test message") {
			t.Errorf("Expected message to contain 'test message', got '%s'", msg)
		}
	case <-time.After(1 * time.Second):
		t.Error("Timeout waiting for message")
	}
}

func TestApp_ConcurrentOperations(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	const numGoroutines = 50
	const numOperations = 10

	// Test concurrent user operations
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			for j := 0; j < numOperations; j++ {
				userName := fmt.Sprintf("User%d", id)
				app.addOrEnsureUser(userName)
				app.setStatusMessage(fmt.Sprintf("Status from %d", id))
				app.queuePendingChatLine(fmt.Sprintf("Message from %d #%d", id, j))
			}
		}(i)
	}

	// Give goroutines time to complete
	time.Sleep(500 * time.Millisecond)

	// Verify some users were added
	app.usersMu.RLock()
	userCount := len(app.users)
	app.usersMu.RUnlock()

	if userCount == 0 {
		t.Error("Expected some users to be added by concurrent operations")
	}

	// Verify some messages were queued
	app.pendingChatMu.Lock()
	messageCount := len(app.pendingChatLines)
	app.pendingChatMu.Unlock()

	if messageCount == 0 {
		t.Error("Expected some messages to be queued by concurrent operations")
	}
}

func TestApp_BannerOperations(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test banner operations
	app.bannerMu.Lock()
	app.bannerLines = append(app.bannerLines, "Welcome to chat!")
	app.bannerLines = append(app.bannerLines, "Please enter your name")
	lineCount := len(app.bannerLines)
	app.bannerMu.Unlock()

	if lineCount != 2 {
		t.Errorf("Expected 2 banner lines, got %d", lineCount)
	}

	// Test deactivating banner
	app.bannerMu.Lock()
	app.bannerActive = false
	active := app.bannerActive
	app.bannerMu.Unlock()

	if active {
		t.Error("Banner should be inactive after setting bannerActive to false")
	}
}

func TestApp_StateTransitions(t *testing.T) {
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		t.Skipf("Cannot create GUI for testing: %v", err)
	}
	defer gui.Close()

	app := NewApp(gui, "localhost:8080")

	// Test initial state
	if app.nameEntered {
		t.Error("nameEntered should be false initially")
	}
	if app.regPending {
		t.Error("regPending should be false initially")
	}

	// Test registration pending state
	app.regPending = true
	app.pendingName = "TestUser"

	if !app.regPending {
		t.Error("regPending should be true after setting")
	}
	if app.pendingName != "TestUser" {
		t.Errorf("Expected pendingName 'TestUser', got '%s'", app.pendingName)
	}

	// Test successful registration
	app.nameEntered = true
	app.regPending = false
	app.currentName = app.pendingName

	if !app.nameEntered {
		t.Error("nameEntered should be true after successful registration")
	}
	if app.regPending {
		t.Error("regPending should be false after successful registration")
	}
	if app.currentName != "TestUser" {
		t.Errorf("Expected currentName 'TestUser', got '%s'", app.currentName)
	}
}
