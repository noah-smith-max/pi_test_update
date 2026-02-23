package common

// Message type constants
type MessageType string

const (
	MessageTypeResponse MessageType = "response" // Response message
	MessageTypeError    MessageType = "error"    // Error message
	MessageTypeEvent    MessageType = "event"    // Event message
	MessageTypeSpPrint  MessageType = "print"    // Print message
	MessageTypeInput    MessageType = "input"    // Input request message
)

const (
	// Response message content
	MessageContentPong string = "pong" // Response to ping

	// Event message content
	End string = "complete" // Subprocess initialization completed
)

// MessageCommand defines command constants sent to subprocesses
type MessageCommand string

const (
	// main -> sub
	MessageCommandInit      MessageCommand = "init"  // Initialization command
	MessageCommandExit      MessageCommand = "exit"  // Exit command
	MessageCommandPing      MessageCommand = "ping"  // Heartbeat detection command
	MessageCommandPanic     MessageCommand = "panic" // Trigger panic test command
	MessageCommandDetect    MessageCommand = "detect"
	MessageCommandProcess   MessageCommand = "process"
	MessageCommandConfig    MessageCommand = "config"
	MessageCommandBuild     MessageCommand = "build"
	MessageCommandInputResp MessageCommand = "input_resp" // User input response command
	// sub -> main
)

// Message defines message structure for inter-process communication
type Message struct {
	Type      MessageType        `json:"type"`
	Content   string             `json:"content"`
	Command   MessageCommand     `json:"command"`
	ExtraInfo *map[string]string `json:"extraInfo"`
}

var BuildProMsg ProMessage

type ProMessage struct {
	Message
	Paths             *[]string         `json:"paths"`
	Cmd               string            `json:"cmd"`
	CmdExtra          map[string]string `json:"cmdExtra"`
	Args              []string          `json:"args"`
	BuildDir          string            `json:"buildDir"`
	ExtraInfo         map[string]string `json:"extraInfo"`
	BuildFailReason   string            `json:"failReason,omitempty"`
	BuildIgnoreReason string            `json:"ignore,omitempty"`
	RunHint           map[string]string `json:"runHint,omitempty"`
	IsLib             bool              `json:"isLib,omitempty"`
}
