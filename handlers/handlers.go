package handlers

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net-cat/service"
	"strings"
	"sync"
	"time"
)

var (
	ErrServerFull = errors.New("server full")
	ErrNameTaken  = errors.New("name taken")
)

const bannerArt = "         _nnnn_\n" +
	"        dGGGGMMb\n" +
	"       @p~qp~~qMb\n" +
	"       M|@||@) M|\n" +
	"       @,----.JM|\n" +
	"      JS^\\__/  qKL\n" +
	"     dZP        qKRb\n" +
	"    dZP          qKKb\n" +
	"   fZP            SMMb\n" +
	"   HZM            MMMM\n" +
	"   FqM            MMMM\n" +
	" __| \".        |\\dS\"qML\n" +
	" |    `.       | `' \\Zq\n" +
	"_)      \\.___.,|     .'\n" +
	"\\____   )MMMMMP|   .'\n" +
	"     `-'       `--'"

const welcomeMessage = "Welcome to TCP-Chat!"

const banner = bannerArt + "\n\n" + welcomeMessage + "\n"

const prompt = "[ENTER YOUR NAME]: "

type Client struct {
	Name string
	Conn net.Conn
	Out  chan string // outbound messages for this client
}

type Server struct {
	mu       sync.RWMutex
	clients  map[string]*Client // keyed by name
	history  []string           // only includes chat msgs (no join-leave msgs)
	maxConns int
}

// NewServer creates a server with a specified cap on clients.
func NewServer(max int) *Server {
	return &Server{
		clients:  make(map[string]*Client),
		history:  make([]string, 0, 256),
		maxConns: max,
	}
}

func HandleClient(s *Server, conn net.Conn) {
	var name string
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	log.Println("client connected:", remote)

	// Sends banner + prompt
	if _, err := fmt.Fprint(conn, banner); err != nil {
		log.Println("write banner error:", err)
		return
	}
	if _, err := fmt.Fprintln(conn, prompt); err != nil {
		log.Println("write prompt error:", err)
		return
	}

	reader := bufio.NewReader(conn)

	// Read and validate name
	for {
		nameLine, err := reader.ReadString('\n')
		if err != nil {
			log.Println("read name error:", err)
			return
		}
		name = strings.TrimSpace(nameLine)
		name, err = service.ValidateName(name)

		if err != nil {
			switch {
			case errors.Is(err, service.ErrNameEmpty):
				fmt.Fprintln(conn, "Name cannot be empty. Please try again.")
			case errors.Is(err, service.ErrNameTooLong):
				fmt.Fprintln(conn, "Name cannot be longer than 25 characters. Please try again.")
			default:
				fmt.Fprintln(conn, "Invalid name. Please try again.")
			}
			fmt.Fprintln(conn, prompt)
			continue
		}

		// Registration happens here
		if regErr := s.registerClient(name, conn); regErr != nil {
			switch {
			case errors.Is(regErr, ErrServerFull):
				fmt.Fprintln(conn, "Server is full. Try again later.")
				log.Printf("registration failed for %s (%s): server full\n", name, remote)
				return
			case errors.Is(regErr, ErrNameTaken):
				fmt.Fprintln(conn, "That name is already taken. Please choose another.")
				fmt.Fprintln(conn, prompt)
				continue
			default:
				fmt.Fprintln(conn, "Unexpected registration error.")
				log.Printf("registration failed for %s (%s): %v\n", name, remote, regErr)
				return
			}
		}
		break
	}

	c := s.getClient(name)
	if c == nil {
		return
	}

	if _, err := fmt.Fprintln(conn, "You have joined the chat"); err != nil {
		log.Println("join message error:", err)
		return
	}
	// removed ANSI clear screen to avoid raw escape codes in TUI clients

	//Starts writer go routine for client
	go clientWriter(c)
	//Sends chat history
	s.sendHistory(c)

	s.systemBroadcast(fmt.Sprintf("%s has joined the chat\n", name), name)

	log.Printf("%s joined with name: %q\n", remote, name)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			// client disconnected or read error
			if err != io.EOF {
				log.Printf("%s (%s) read error: %v\n", name, remote, err)
			}
			break
		}
		msg := strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(msg) == "" {
			// ignore empty messages
			continue
		}

		// Handle commands
		if strings.HasPrefix(msg, "/") {
			if handled, newName := s.handleCommand(msg, name, conn); handled {
				if newName != "" {
					name = newName // Update the local name variable
				}
				continue
			}
			// If command not handled, send unknown command message
			fmt.Fprintln(conn, "Unknown command: "+msg)
			fmt.Fprintln(conn, "Use /quit to exit the chat")
			continue
		}

		ts := time.Now().Format("2006-01-02 15:04:05")
		formatted := fmt.Sprintf("[%s][%s]: %s\n", ts, name, msg)
		log.Println(formatted)

		//Appends to history, then broadcasts to everyone including sender
		s.appendHistory(formatted)
		s.broadcast(formatted, "")
	}

	//Cleans up before disconnecting
	s.unregisterClient(name)
	s.systemBroadcast(fmt.Sprintf("%s has left the chat\n", name), "")
	log.Printf("%s (%s) disconnected\n", name, remote)
}

// ------------------ server helpers ------------------

func (s *Server) registerClient(name string, conn net.Conn) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.clients) >= s.maxConns {
		return ErrServerFull
	}
	if _, exists := s.clients[name]; exists {
		return ErrNameTaken
	}

	c := &Client{
		Name: name,
		Conn: conn,
		Out:  make(chan string, 32), // buffered to avoid blocking broadcast
	}
	s.clients[name] = c
	return nil
}

func (s *Server) unregisterClient(name string) {
	s.mu.Lock()
	c, ok := s.clients[name]
	if ok {
		delete(s.clients, name)
	}
	s.mu.Unlock()

	if ok {
		close(c.Out)
	}
}

func (s *Server) getClient(name string) *Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.clients[name]
}

func (s *Server) appendHistory(line string) {
	s.mu.Lock()
	s.history = append(s.history, line)
	s.mu.Unlock()
}

func (s *Server) sendHistory(c *Client) {
	s.mu.RLock()
	hcopy := make([]string, len(s.history))
	copy(hcopy, s.history)
	s.mu.RUnlock()

	for _, line := range hcopy {
		// Send via the client's writer channel
		select {
		case c.Out <- line:
		default:
			// If their buffer is full at join time, they are too slow so they get dropped.
			return
		}
	}
}

// broadcast sends to everyone, excluding `excludeName` if non-empty.
func (s *Server) broadcast(line string, excludeName string) {
	// Snapshot client outputs under read lock
	s.mu.RLock()
	targets := make([]*Client, 0, len(s.clients))
	for name, c := range s.clients {
		if excludeName != "" && name == excludeName {
			continue
		}
		targets = append(targets, c)
	}
	s.mu.RUnlock()

	// Fan out without holding the lock
	for _, c := range targets {
		select {
		case c.Out <- line:
		default:
			//defaults when the client is slow (their outbound queue is full),
			//So for simplicity they just miss the current message instead of being disconnected
		}
	}
}

// systemBroadcast is like broadcast but does not add to history.
func (s *Server) systemBroadcast(line string, excludeName string) {
	s.broadcast(line, excludeName)
}

// handleCommand processes server commands and returns (handled, newName)
func (s *Server) handleCommand(msg, currentName string, conn net.Conn) (bool, string) {
	parts := strings.Fields(msg)
	if len(parts) == 0 {
		return false, ""
	}

	command := strings.ToLower(parts[0])
	switch command {
	case "/nick":
		if len(parts) < 2 {
			fmt.Fprintln(conn, "Usage: /nick <newname>")
			return true, ""
		}
		newName := parts[1]

		// Validate the new name
		validatedName, err := service.ValidateName(newName)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrNameEmpty):
				fmt.Fprintln(conn, "Name cannot be empty.")
			case errors.Is(err, service.ErrNameTooLong):
				fmt.Fprintln(conn, "Name cannot be longer than 25 characters.")
			default:
				fmt.Fprintln(conn, "Invalid name.")
			}
			return true, ""
		}

		// If the requested name is the same as current, no-op
		if validatedName == currentName {
			fmt.Fprintln(conn, "You are already using that name.")
			return true, ""
		}

		// Check if name is already taken
		s.mu.RLock()
		_, exists := s.clients[validatedName]
		s.mu.RUnlock()

		if exists {
			fmt.Fprintln(conn, "That name is already taken.")
			return true, ""
		}

		// Perform the rename
		if s.renameClient(currentName, validatedName) {
			// Notify everyone about the name change
			s.systemBroadcast(fmt.Sprintf("%s is now known as %s\n", currentName, validatedName), "")
			log.Printf("Client renamed from %s to %s", currentName, validatedName)
			return true, validatedName
		} else {
			fmt.Fprintln(conn, "Failed to change name.")
			return true, ""
		}
	}

	return false, ""
}

// renameClient changes a client's name in the server's client map
func (s *Server) renameClient(oldName, newName string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	client, exists := s.clients[oldName]
	if !exists {
		return false
	}

	// Remove from old name and add with new name
	delete(s.clients, oldName)
	client.Name = newName
	s.clients[newName] = client

	return true
}

// per-client writer
func clientWriter(c *Client) {
	for msg := range c.Out {
		_, err := io.WriteString(c.Conn, msg)
		if err != nil {
			return
		}
	}
}
