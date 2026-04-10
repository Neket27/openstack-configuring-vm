package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"openstack-configuring-vm/internal/config"
	"openstack-configuring-vm/internal/domain"
	"openstack-configuring-vm/pkg/logger"
)

type NovaClient struct {
	httpClient HTTPDoer
	baseURL    string
	cfg        *config.Config
}

func NewNovaClient(cfg *config.Config, httpClient HTTPDoer) *NovaClient {
	return &NovaClient{
		httpClient: httpClient,
		baseURL:    cfg.NovaURL,
		cfg:        cfg,
	}
}

func (n *NovaClient) CreateServer(ctx context.Context, token string) (*domain.ServerResponse, error) {
	reqBody := domain.CreateServerRequest{
		Server: domain.ServerBody{
			Name:      n.cfg.VMName,
			ImageRef:  n.cfg.ImageID,
			FlavorRef: n.cfg.FlavorID,
			Networks:  []domain.Network{{UUID: n.cfg.NetworkID}},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal server request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.baseURL+"/servers", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-Token", token)
	req.Header.Set("X-Subject-Token", token)

	resp, err := DoWithContext(ctx, n.httpClient, req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusAccepted {
		logger.LogErrorWithCtx(ctx, "create server failed",
			fmt.Errorf("status %d", resp.StatusCode),
			slog.String("response", string(respBody)),
		)
		return nil, fmt.Errorf("create failed: %d - %s", resp.StatusCode, string(respBody))
	}

	var result domain.ServerResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	server, _ := n.GetServer(ctx, token, result.Server.ID)

	logger.Log.InfoContext(ctx, "server created",
		slog.String("server_id", server.ID),
		slog.String("server_name", server.Name),
	)
	return &result, nil
}

func (n *NovaClient) GetServer(ctx context.Context, token, id string) (*domain.Server, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, n.baseURL+"/servers/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("X-Auth-Token", token)

	resp, err := DoWithContext(ctx, n.httpClient, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get server failed: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		Server domain.Server `json:"server"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result.Server, nil
}
