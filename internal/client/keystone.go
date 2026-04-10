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

type KeystoneClient struct {
	httpClient HTTPDoer
	baseURL    string
	cfg        *config.Config
}

func NewKeystoneClient(cfg *config.Config, httpClient HTTPDoer) *KeystoneClient {
	return &KeystoneClient{
		httpClient: httpClient,
		baseURL:    cfg.KeystoneURL,
		cfg:        cfg,
	}
}

func (k *KeystoneClient) GetToken(ctx context.Context) (string, error) {
	authReq := domain.AuthRequest{
		Auth: domain.AuthBody{
			Identity: domain.Identity{
				Methods: []string{"password"},
				Password: domain.Password{
					User: domain.User{
						Name:     k.cfg.AuthUser,
						Domain:   domain.Domain{ID: k.cfg.AuthDomain},
						Password: k.cfg.AuthPassword,
					},
				},
			},
			Scope: domain.Scope{
				Project: domain.Project{
					Name:   k.cfg.AuthProject,
					Domain: domain.Domain{ID: k.cfg.AuthDomain},
				},
			},
		},
	}

	body, err := json.Marshal(authReq)
	if err != nil {
		return "", fmt.Errorf("marshal auth request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k.baseURL+"/auth/tokens", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := DoWithContext(ctx, k.httpClient, req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		logger.LogErrorWithCtx(ctx, "keystone auth failed",
			fmt.Errorf("status %d", resp.StatusCode),
			slog.String("response", string(respBody)),
		)
		return "", fmt.Errorf("auth failed: %d", resp.StatusCode)
	}

	token := resp.Header.Get("X-Subject-Token")
	if token == "" {
		return "", fmt.Errorf("X-Subject-Token header not found")
	}

	logger.Log.InfoContext(ctx, "token received",
		slog.String("token_preview", logger.MaskToken(token)),
	)
	return token, nil
}
