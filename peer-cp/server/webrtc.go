package server

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"go.uber.org/zap"
)

// WebRTCClient represents a client connected for video chat
type WebRTCClient struct {
	conn           *websocket.Conn
	pc             *webrtc.PeerConnection
	videoSender    *webrtc.RTPSender
	audioSender    *webrtc.RTPSender
	writeMutex     sync.Mutex
	candidates     []webrtc.ICECandidateInit
	ctx            context.Context
	cancel         context.CancelFunc
	roomID         string
	keyframeSource *webrtc.PeerConnection
	keyframeSSRC   uint32
}

func (s *Server) createPeerConnection(iceServers []webrtc.ICEServer) (*webrtc.PeerConnection, *webrtc.RTPSender, *webrtc.RTPSender, error) {
	config := webrtc.Configuration{
		ICEServers: iceServers,
	}
	if s.config.Server.ICETransportPolicy == "relay" {
		config.ICETransportPolicy = webrtc.ICETransportPolicyRelay
	}

	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to register default codecs: %w", err)
	}

	api := webrtc.NewAPI(webrtc.WithMediaEngine(m))
	pc, err := api.NewPeerConnection(config)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create peer connection: %w", err)
	}

	videoTransceiver, err := pc.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo, webrtc.RTPTransceiverInit{
		Direction: webrtc.RTPTransceiverDirectionSendrecv,
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to add video transceiver: %w", err)
	}

	audioTransceiver, err := pc.AddTransceiverFromKind(webrtc.RTPCodecTypeAudio, webrtc.RTPTransceiverInit{
		Direction: webrtc.RTPTransceiverDirectionSendrecv,
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to add audio transceiver: %w", err)
	}

	return pc, videoTransceiver.Sender(), audioTransceiver.Sender(), nil
}

func (s *Server) handleSDP(ctx context.Context, client *WebRTCClient, sdp map[string]interface{}) error {
	logger := s.getLogger(ctx)
	logger.Debug("Handling SDP", zap.Any("type", sdp["type"]))

	sdpJSON, err := json.Marshal(sdp)
	if err != nil {
		logger.Error("Failed to marshal SDP", zap.Error(err))
		return fmt.Errorf("failed to marshal SDP: %w", err)
	}

	var sessionDesc webrtc.SessionDescription
	if err := json.Unmarshal(sdpJSON, &sessionDesc); err != nil {
		logger.Error("Failed to parse SDP", zap.Error(err))
		return fmt.Errorf("failed to parse SDP: %w", err)
	}

	logger.Debug("Setting remote description")
	if err := client.pc.SetRemoteDescription(sessionDesc); err != nil {
		logger.Error("Failed to set remote description", zap.Error(err))
		return fmt.Errorf("failed to set remote description: %w", err)
	}

	if sessionDesc.Type == webrtc.SDPTypeOffer {
		logger.Debug("Creating answer")
		answer, err := client.pc.CreateAnswer(nil)
		if err != nil {
			logger.Error("Failed to create answer", zap.Error(err))
			return fmt.Errorf("failed to create answer: %w", err)
		}

		logger.Debug("Setting local description")
		if err := client.pc.SetLocalDescription(answer); err != nil {
			logger.Error("Failed to set local description", zap.Error(err))
			return fmt.Errorf("failed to set local description: %w", err)
		}

		client.writeMutex.Lock()
		defer client.writeMutex.Unlock()

		logger.Debug("Sending answer")
		if err := client.conn.WriteJSON(map[string]interface{}{
			"type": "answer",
			"sdp":  answer.SDP,
		}); err != nil {
			logger.Error("Failed to send answer", zap.Error(err))
			return fmt.Errorf("failed to send answer: %w", err)
		}

		go s.requestKeyframeWhenConnected(client)
	}

	return nil
}

func (s *Server) requestKeyframeWhenConnected(client *WebRTCClient) {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if client.pc.ConnectionState() == webrtc.PeerConnectionStateConnected {
			time.Sleep(500 * time.Millisecond)
			s.requestVideoKeyframe(client)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (s *Server) forwardPLI(client *WebRTCClient, sender *webrtc.RTPSender) {
	buf := make([]byte, 1500)
	for {
		n, _, err := sender.Read(buf)
		if err != nil {
			return
		}
		packets, err := rtcp.Unmarshal(buf[:n])
		if err != nil {
			continue
		}
		for _, packet := range packets {
			switch packet.(type) {
			case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
				s.requestVideoKeyframe(client)
			}
		}
	}
}

func (s *Server) requestVideoKeyframe(client *WebRTCClient) {
	s.roomsMutex.RLock()
	source := client.keyframeSource
	ssrc := client.keyframeSSRC
	s.roomsMutex.RUnlock()
	if source == nil || ssrc == 0 {
		return
	}
	if err := source.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: ssrc}}); err != nil {
		s.logger.Error("Failed to request video keyframe", zap.Error(err))
	}
}

func (s *Server) handleICECandidate(ctx context.Context, client *WebRTCClient, candidate map[string]interface{}) error {
	logger := s.getLogger(ctx)
	logger.Debug("Handling ICE candidate")

	candidateJSON, err := json.Marshal(candidate)
	if err != nil {
		logger.Error("Failed to marshal ICE candidate", zap.Error(err))
		return fmt.Errorf("failed to marshal ICE candidate: %w", err)
	}

	var iceCandidate webrtc.ICECandidateInit
	if err := json.Unmarshal(candidateJSON, &iceCandidate); err != nil {
		logger.Error("Failed to parse ICE candidate", zap.Error(err))
		return fmt.Errorf("failed to parse ICE candidate: %w", err)
	}

	if client.pc.RemoteDescription() == nil {
		logger.Debug("Storing ICE candidate for later")
		client.candidates = append(client.candidates, iceCandidate)
		return nil
	}

	logger.Debug("Adding ICE candidate")
	if err := client.pc.AddICECandidate(iceCandidate); err != nil {
		logger.Error("Failed to add ICE candidate", zap.Error(err))
		return fmt.Errorf("failed to add ICE candidate: %w", err)
	}

	return nil
}

func (s *Server) broadcastToRoom(roomID string, sender *websocket.Conn, message []byte) {
	s.roomsMutex.RLock()
	defer s.roomsMutex.RUnlock()

	if room, exists := s.rooms[roomID]; exists {
		for client, wc := range room.webrtcClients {
			if client != sender {
				wc.writeMutex.Lock()
				err := client.WriteMessage(websocket.TextMessage, message)
				wc.writeMutex.Unlock()

				if err != nil {
					s.logger.Error("Failed to broadcast message to client",
						zap.Error(err),
						zap.String("roomID", roomID))
				}
			}
		}
	}
}
