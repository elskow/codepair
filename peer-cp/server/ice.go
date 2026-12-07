package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/elskow/codepair/peer-cp/config"
	"github.com/pion/webrtc/v4"
	"go.uber.org/zap"
)

const cloudflareTurnURL = "https://rtc.live.cloudflare.com/v1/turn/keys/%s/credentials/generate-ice-servers"

type iceProvider struct {
	config  config.Config
	logger  *zap.Logger
	client  *http.Client
	mu      sync.Mutex
	servers []webrtc.ICEServer
	expires time.Time
}

func newICEProvider(cfg config.Config, logger *zap.Logger) *iceProvider {
	return &iceProvider{
		config: cfg,
		logger: logger,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *iceProvider) Servers(ctx context.Context) []webrtc.ICEServer {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.config.Turn.URLs) > 0 {
		return p.withStun([]webrtc.ICEServer{{
			URLs:           p.config.Turn.URLs,
			Username:       p.config.Turn.Username,
			Credential:     p.config.Turn.Credential,
			CredentialType: webrtc.ICECredentialTypePassword,
		}})
	}

	if p.config.Turn.KeyID == "" || p.config.Turn.APIToken == "" {
		return p.withStun(nil)
	}

	if len(p.servers) > 0 && time.Now().Before(p.expires) {
		return p.servers
	}

	servers, err := p.mint(ctx)
	if err != nil {
		p.logger.Error("Failed to generate TURN credentials", zap.Error(err))
		if len(p.servers) > 0 {
			return p.servers
		}
		return p.withStun(nil)
	}

	p.servers = servers
	p.expires = time.Now().Add(p.config.Turn.TTL / 2)
	return servers
}

func (p *iceProvider) mint(ctx context.Context) ([]webrtc.ICEServer, error) {
	body, err := json.Marshal(map[string]int64{"ttl": int64(p.config.Turn.TTL.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}

	endpoint := fmt.Sprintf(cloudflareTurnURL, p.config.Turn.KeyID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.config.Turn.APIToken)
	req.Header.Set("Content-Type", "application/json")

	response, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call cloudflare: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("cloudflare returned %s", response.Status)
	}

	var payload struct {
		IceServers []struct {
			URLs       []string `json:"urls"`
			Username   string   `json:"username"`
			Credential string   `json:"credential"`
		} `json:"iceServers"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	servers := make([]webrtc.ICEServer, 0, len(payload.IceServers))
	for _, server := range payload.IceServers {
		servers = append(servers, webrtc.ICEServer{
			URLs:           server.URLs,
			Username:       server.Username,
			Credential:     server.Credential,
			CredentialType: webrtc.ICECredentialTypePassword,
		})
	}
	return servers, nil
}

func (p *iceProvider) withStun(servers []webrtc.ICEServer) []webrtc.ICEServer {
	stun := p.config.Server.StunServerURL
	if stun == "" {
		return servers
	}
	for _, server := range servers {
		for _, url := range server.URLs {
			if len(url) >= 5 && url[:5] == "stun:" {
				return servers
			}
		}
	}
	return append([]webrtc.ICEServer{{URLs: []string{stun}}}, servers...)
}
