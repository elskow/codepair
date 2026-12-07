package server

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/pion/webrtc/v4"
	"go.uber.org/zap"
	"golang.org/x/net/context"
)

const demoCode = `package main

import "fmt"

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)
	for index, number := range nums {
		if previous, ok := seen[target-number]; ok {
			return []int{previous, index}
		}
		seen[number] = index
	}
	return nil
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
}
`

const demoNotes = `<h2>Demo interview</h2><p><strong>Candidate:</strong> Demo Candidate</p><h3>Agenda</h3><ul><li>Warm-up: Two Sum</li><li>Go concurrency: worker pool</li><li>React: controlled inputs</li></ul><h3>Notes</h3><ul><li>Ask for trade-offs before code.</li><li>Check tests and error handling.</li></ul>`

func (s *Server) HandleEditorWS(c *websocket.Conn) {
	defer c.Close()

	ctx := context.WithValue(context.Background(), "requestID", c.Params("requestId"))
	logger := s.getLogger(ctx)

	roomID := c.Params("roomId")
	token := c.Query("token")

	validRoom, err := s.validateRoom(roomID, token)
	if err != nil {
		logger.Error("Room validation failed", zap.Error(err))
		return
	}

	if !validRoom.IsActive {
		logger.Error("Room is not active")
		return
	}

	client := &EditorClient{
		conn: c,
	}

	s.roomsMutex.Lock()
	localRoom, exists := s.rooms[roomID]
	if !exists {
		localRoom = newRoom()
		s.rooms[roomID] = localRoom
	}
	s.roomsMutex.Unlock()

	localRoom.clientsMutex.Lock()
	if s.config.Demo && localRoom.currentCode == "" {
		localRoom.currentCode = demoCode
		localRoom.language = "go"
	}
	localRoom.editorClients[c] = client
	localRoom.clientsMutex.Unlock()

	logger.Info("Editor client connected", zap.String("roomID", roomID))

	// Send current code state to new client
	if localRoom.currentCode != "" {
		syncMessage := EditorMessage{
			Type:     "sync",
			Code:     localRoom.currentCode,
			Language: localRoom.language,
		}
		if err := c.WriteJSON(syncMessage); err != nil {
			logger.Error("Failed to send sync message", zap.Error(err))
		}
	}

	// Handle incoming messages
	for {
		var msg EditorMessage
		err := c.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("WebSocket error", zap.Error(err))
			}
			break
		}

		s.handleEditorMessage(ctx, c, roomID, msg)
	}

	// Cleanup when client disconnects
	localRoom.clientsMutex.Lock()
	delete(localRoom.editorClients, c)
	localRoom.clientsMutex.Unlock()

	s.roomsMutex.Lock()
	if len(localRoom.editorClients) == 0 && len(localRoom.webrtcClients) == 0 {
		delete(s.rooms, roomID)
		logger.Info("Room closed", zap.String("roomID", roomID))
	}
	s.roomsMutex.Unlock()

	logger.Info("Editor client disconnected", zap.String("roomID", roomID))
}

func (s *Server) HandleVideoChatWS(c *websocket.Conn) {
	defer c.Close()

	ctx := context.WithValue(context.Background(), "requestID", c.Params("requestId"))
	logger := s.getLogger(ctx)

	roomID := c.Params("roomId")
	token := c.Query("token")

	logger.Debug("WebSocket connection attempt",
		zap.String("roomID", roomID),
		zap.String("tokenPresent", fmt.Sprintf("%t", token != "")))

	validRoom, err := s.validateRoom(roomID, token)
	if err != nil {
		logger.Error("Room validation failed",
			zap.String("roomID", roomID),
			zap.Error(err))
		return
	}

	if !validRoom.IsActive {
		logger.Error("Room is not active",
			zap.String("roomID", roomID))
		c.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, "Room is not active"))
		return
	}

	ctx, cancel := context.WithCancel(ctx)
	client := &WebRTCClient{
		conn:       c,
		candidates: make([]webrtc.ICECandidateInit, 0),
		ctx:        ctx,
		cancel:     cancel,
		roomID:     roomID,
	}
	defer cancel()

	iceServers := s.ice.Servers(ctx)
	pc, videoSender, audioSender, err := s.createPeerConnection(iceServers)
	if err != nil {
		logger.Error("Failed to create peer connection", zap.Error(err))
		return
	}
	client.pc = pc
	client.videoSender = videoSender
	client.audioSender = audioSender

	s.roomsMutex.Lock()
	localRoom, exists := s.rooms[roomID]
	if !exists {
		localRoom = newRoom()
		s.rooms[roomID] = localRoom
	}
	clientID := c.Query("clientId")
	localRoom.peerConns[clientID] = pc
	localRoom.webrtcClients[c] = client
	go s.forwardPLI(client, videoSender)
	if localRoom.videoTrack != nil {
		if err := videoSender.ReplaceTrack(localRoom.videoTrack); err != nil {
			logger.Error("Failed to attach existing video track", zap.Error(err))
		}
		client.keyframeSource = localRoom.videoSource
		client.keyframeSSRC = localRoom.videoSSRC
	}
	if localRoom.audioTrack != nil {
		if err := audioSender.ReplaceTrack(localRoom.audioTrack); err != nil {
			logger.Error("Failed to attach existing audio track", zap.Error(err))
		}
	}
	s.roomsMutex.Unlock()

	client.writeMutex.Lock()
	if err := c.WriteJSON(map[string]interface{}{
		"type":       "ice_servers",
		"iceServers": iceServers,
	}); err != nil {
		logger.Error("Failed to send ICE servers", zap.Error(err))
	}
	client.writeMutex.Unlock()

	// Setup ICE handling
	pc.OnICECandidate(func(ice *webrtc.ICECandidate) {
		if ice == nil {
			return
		}

		candidateJSON := ice.ToJSON()
		msg := map[string]interface{}{
			"type":      "ice_candidate",
			"candidate": candidateJSON,
		}

		client.writeMutex.Lock()
		defer client.writeMutex.Unlock()

		if err := c.WriteJSON(msg); err != nil {
			logger.Error("Failed to send ICE candidate", zap.Error(err))
		}
	})

	// Setup media handling
	pc.OnTrack(func(track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		s.logger.Info("Received track",
			zap.String("roomID", roomID),
			zap.String("trackID", track.ID()),
			zap.String("kind", track.Kind().String()))

		// Create a local track to forward the received track
		localTrack, err := webrtc.NewTrackLocalStaticRTP(track.Codec().RTPCodecCapability, track.ID(), track.StreamID())
		if err != nil {
			s.logger.Error("Failed to create local track", zap.Error(err))
			return
		}

		s.roomsMutex.Lock()
		if room, exists := s.rooms[roomID]; exists {
			if track.Kind() == webrtc.RTPCodecTypeAudio {
				room.audioTrack = localTrack
			} else {
				room.videoTrack = localTrack
				room.videoSource = client.pc
				room.videoSSRC = uint32(track.SSRC())
			}
			for _, otherClient := range room.webrtcClients {
				if otherClient.conn == c {
					continue
				}
				sender := otherClient.videoSender
				if track.Kind() == webrtc.RTPCodecTypeAudio {
					sender = otherClient.audioSender
				}
				if sender == nil {
					continue
				}
				if err := sender.ReplaceTrack(localTrack); err != nil {
					s.logger.Error("Failed to replace track on peer", zap.Error(err))
				}
				if track.Kind() == webrtc.RTPCodecTypeVideo {
					otherClient.keyframeSource = client.pc
					otherClient.keyframeSSRC = uint32(track.SSRC())
				}
			}
		}
		s.roomsMutex.Unlock()

		// Read incoming track data and forward it
		go func(ctx context.Context) {
			rtpBuf := make([]byte, 1500)
			for {
				select {
				case <-ctx.Done():
					return
				default:
					n, _, err := track.Read(rtpBuf)
					if err != nil {
						s.logger.Error("Failed to read from track", zap.Error(err))
						return
					}

					if _, err = localTrack.Write(rtpBuf[:n]); err != nil {
						s.logger.Error("Failed to write to local track", zap.Error(err))
						return
					}
				}
			}
		}(client.ctx)
	})

	// State change handling
	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		s.logger.Info("Peer connection state changed",
			zap.String("roomID", roomID),
			zap.String("state", state.String()))
	})

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				logger.Info("WebSocket closed normally")
			} else {
				logger.Error("WebSocket error", zap.Error(err))
			}
			break
		}

		var signal map[string]interface{}
		if err := json.Unmarshal(msg, &signal); err != nil {
			logger.Error("Failed to parse signal", zap.Error(err))
			continue
		}

		// Handle SDP first
		if rawSDP, ok := signal["sdp"]; ok {
			sdp := map[string]interface{}{"type": signal["type"], "sdp": rawSDP}
			if err := s.handleSDP(ctx, client, sdp); err != nil {
				logger.Error("Failed to handle SDP", zap.Error(err))
				continue
			}

			// Process stored candidates after SDP is set
			for _, candidate := range client.candidates {
				if err := client.pc.AddICECandidate(candidate); err != nil {
					logger.Error("Failed to add stored ICE candidate", zap.Error(err))
				}
			}
			client.candidates = nil // Clear stored candidates
		} else if candidate, ok := signal["candidate"].(map[string]interface{}); ok {
			if err := s.handleICECandidate(ctx, client, candidate); err != nil {
				logger.Error("Failed to handle ICE candidate", zap.Error(err))
			}
		}

	}

	// Cleanup
	s.roomsMutex.Lock()
	if localRoom, exists := s.rooms[roomID]; exists {
		if client, ok := localRoom.webrtcClients[c]; ok {
			client.cancel()
		}
		delete(localRoom.webrtcClients, c)
		delete(localRoom.peerConns, clientID)
		if len(localRoom.editorClients) == 0 && len(localRoom.webrtcClients) == 0 {
			delete(s.rooms, roomID)
		}
	}
	s.roomsMutex.Unlock()
}

func (s *Server) HandleChatWS(c *websocket.Conn) {
	defer c.Close()

	ctx := context.WithValue(context.Background(), "requestID", c.Params("requestId"))
	logger := s.getLogger(ctx)

	roomID := c.Params("roomId")
	token := c.Query("token")

	validRoom, err := s.validateRoom(roomID, token)
	if err != nil {
		logger.Error("Room validation failed", zap.Error(err))
		return
	}

	if !validRoom.IsActive {
		logger.Error("Room is not active")
		return
	}

	client := &ChatClient{
		conn:     c,
		username: validRoom.CandidateName,
	}

	s.roomsMutex.Lock()
	localRoom, exists := s.rooms[roomID]
	if !exists {
		localRoom = newRoom()
		s.rooms[roomID] = localRoom
	}
	s.roomsMutex.Unlock()

	localRoom.clientsMutex.Lock()
	localRoom.chatClients[c] = client
	localRoom.clientsMutex.Unlock()

	logger.Info("Chat client connected", zap.String("roomID", roomID))

	// Send chat history to new client
	if len(localRoom.chatMessages) > 0 {
		historyEvent := ChatEvent{
			Type:     "history",
			Messages: localRoom.chatMessages,
		}
		if err := c.WriteJSON(historyEvent); err != nil {
			logger.Error("Failed to send chat history", zap.Error(err))
		}
	}

	// Handle incoming messages
	for {
		var event ChatEvent
		err := c.ReadJSON(&event)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("WebSocket error", zap.Error(err))
			}
			break
		}

		switch event.Type {
		case "chat":
			if event.UserName == "" || event.UserName == "Anonymous" {
				event.UserName = client.username
				if event.UserName == "" {
					event.UserName = "Anonymous"
				}
			}

			message := ChatMessage{
				ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
				RoomID:    roomID,
				UserName:  event.UserName,
				Content:   event.Content,
				Timestamp: time.Now(),
			}

			broadcastEvent := ChatEvent{
				Type:    "chat",
				Message: message,
			}

			messageJSON, err := json.Marshal(broadcastEvent)
			if err != nil {
				logger.Error("Failed to marshal chat message", zap.Error(err))
				continue
			}

			localRoom.clientsMutex.Lock()
			if len(localRoom.chatMessages) >= MaxChatHistory {
				localRoom.chatMessages = localRoom.chatMessages[1:]
			}
			localRoom.chatMessages = append(localRoom.chatMessages, message)

			for client := range localRoom.chatClients {
				if err := client.WriteMessage(websocket.TextMessage, messageJSON); err != nil {
					logger.Error("Failed to broadcast chat message",
						zap.Error(err),
						zap.String("roomID", roomID))
				}
			}
			localRoom.clientsMutex.Unlock()
		}
	}

	// Cleanup when client disconnects
	localRoom.clientsMutex.Lock()
	delete(localRoom.chatClients, c)
	localRoom.clientsMutex.Unlock()

	s.roomsMutex.Lock()
	if len(localRoom.editorClients) == 0 && len(localRoom.webrtcClients) == 0 && len(localRoom.chatClients) == 0 {
		delete(s.rooms, roomID)
		logger.Info("Room closed", zap.String("roomID", roomID))
	}
	s.roomsMutex.Unlock()

	logger.Info("Chat client disconnected", zap.String("roomID", roomID))
}

func (s *Server) HandleNotesWS(c *websocket.Conn) {
	defer c.Close()

	ctx := context.WithValue(context.Background(), "requestID", c.Params("requestId"))
	logger := s.getLogger(ctx)

	roomID := c.Params("roomId")
	token := c.Query("token")

	validRoom, err := s.validateRoom(roomID, token)
	if err != nil {
		logger.Error("Room validation failed", zap.Error(err))
		return
	}

	if !validRoom.IsActive {
		logger.Error("Room is not active")
		return
	}

	client := &NotesClient{
		conn: c,
	}

	s.roomsMutex.Lock()
	localRoom, exists := s.rooms[roomID]
	if !exists {
		localRoom = newRoom()
		s.rooms[roomID] = localRoom
	}
	s.roomsMutex.Unlock()

	localRoom.clientsMutex.Lock()
	if s.config.Demo && localRoom.currentNotes == "" {
		localRoom.currentNotes = demoNotes
		localRoom.notesHTML = demoNotes
	}
	localRoom.notesClients[c] = client
	localRoom.clientsMutex.Unlock()

	logger.Info("Notes client connected", zap.String("roomID", roomID))

	// Send current notes state to new client
	if localRoom.currentNotes != "" || localRoom.notesHTML != "" {
		syncMessage := NotesMessage{
			Type:    "sync",
			Content: localRoom.currentNotes,
			HTML:    localRoom.notesHTML,
		}
		if err := c.WriteJSON(syncMessage); err != nil {
			logger.Error("Failed to send notes sync message", zap.Error(err))
		}
	}

	// Handle incoming messages
	for {
		var msg NotesMessage
		err := c.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("WebSocket error", zap.Error(err))
			}
			break
		}

		s.handleNotesMessage(ctx, c, roomID, msg)
	}

	// Cleanup when client disconnects
	localRoom.clientsMutex.Lock()
	delete(localRoom.notesClients, c)
	localRoom.clientsMutex.Unlock()

	s.roomsMutex.Lock()
	if len(localRoom.editorClients) == 0 &&
		len(localRoom.webrtcClients) == 0 &&
		len(localRoom.chatClients) == 0 &&
		len(localRoom.notesClients) == 0 {
		delete(s.rooms, roomID)
		logger.Info("Room closed", zap.String("roomID", roomID))
	}
	s.roomsMutex.Unlock()

	logger.Info("Notes client disconnected", zap.String("roomID", roomID))
}
