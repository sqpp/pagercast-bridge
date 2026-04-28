package core

import "time"

type SocketState string

const (
	SocketConnecting SocketState = "connecting"
	SocketOnline     SocketState = "online"
	SocketDegraded   SocketState = "degraded"
	SocketOffline    SocketState = "offline"
)

type CarrierEdge struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Priority int    `json:"priority"`
}

type Message struct {
	ID         string                 `json:"id"`
	Text       string                 `json:"text"`
	From       string                 `json:"from"`
	ReceivedAt time.Time              `json:"received_at"`
	EdgeName   string                 `json:"edge_name"`
	Raw        map[string]interface{} `json:"raw"`
	// CliExtra is set locally for console/GTK (not from the server; omitted from JSON backup).
	CliExtra string `json:"-"`
	// CliPocsagBaud / CliPocsagTag drive the console POCSAG banner (baud + short type like N1, A3).
	CliPocsagBaud int    `json:"-"`
	CliPocsagTag  string `json:"-"`
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Session struct {
	Token      string    `json:"token"`
	UserID     int       `json:"user_id"`
	Phone      string    `json:"phone"`
	Ric        string    `json:"ric"`
	EdgeName   string    `json:"edge_name"`
	RememberMe bool      `json:"remember_me"`
	CreatedAt  time.Time `json:"created_at"`
}

type RadioTarget string

const (
	RadioGPIO4 RadioTarget = "gpio4"
	RadioUSB   RadioTarget = "usb"
)
