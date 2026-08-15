package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"clipsync-relay/internal/httpapi"
	"clipsync-relay/internal/relay"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type connectedDevice struct {
	dev  *relay.Device
	conn *websocket.Conn
}

type RelayServer struct {
	devices    map[string]*connectedDevice
	deviceLock sync.RWMutex
}

func NewRelayServer() *RelayServer {
	return &RelayServer{
		devices: make(map[string]*connectedDevice),
	}
}

func (s *RelayServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	deviceID := uuid.New().String()
	dev := relay.NewDevice(deviceID)
	cd := &connectedDevice{dev: dev, conn: conn}

	s.deviceLock.Lock()
	s.devices[deviceID] = cd
	s.deviceLock.Unlock()

	log.Printf("Device connected: %s", deviceID)

	go s.writePump(cd)
	s.readPump(cd)
}

func (s *RelayServer) readPump(cd *connectedDevice) {
	defer func() {
		s.deviceLock.Lock()
		delete(s.devices, cd.dev.ID)
		s.deviceLock.Unlock()
		cd.conn.Close()
		close(cd.dev.SendChan)
		log.Printf("Device disconnected: %s", cd.dev.ID)
	}()

	for {
		_, message, err := cd.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg relay.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("JSON parse error: %v", err)
			continue
		}

		relay.ApplySender(&msg, cd.dev.ID)
		s.relayMessage(&msg)
	}
}

func (s *RelayServer) writePump(cd *connectedDevice) {
	for message := range cd.dev.SendChan {
		if err := cd.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Printf("Write error for device %s: %v", cd.dev.ID, err)
			break
		}
	}
}

func (s *RelayServer) relayMessage(msg *relay.Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return
	}

	s.deviceLock.RLock()
	defer s.deviceLock.RUnlock()

	devices := make(map[string]*relay.Device, len(s.devices))
	for id, cd := range s.devices {
		devices[id] = cd.dev
	}

	if msg.To == "" {
		relay.DeliverBroadcast(devices, msg.From, data)
	} else {
		relay.DeliverUnicast(devices, msg.From, msg.To, data)
	}
}

func main() {
	server := NewRelayServer()

	http.HandleFunc("/ws", server.handleWebSocket)
	http.HandleFunc("/health", httpapi.ServeHealth)

	log.Println("Relay server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
