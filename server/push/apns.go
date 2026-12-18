package push

import (
	"context"
	"crypto/ecdsa"
	"fmt"

	"github.com/cheng-alvin/esplanade/server/config"
	"github.com/sideshow/apns2"
	"github.com/sideshow/apns2/token"
)

type APNSSender struct {
	client *apns2.Client
	topic  string
}

func newAPNSSender(cfg *config.Config) (*APNSSender, error) {
	configured := cfg.APNSKeyPath != "" || cfg.APNSKeyPEM != "" ||
		cfg.APNSKeyID != "" || cfg.APNSTeamID != "" || cfg.APNSBundleID != ""
	if !configured {
		return nil, nil
	}
	if cfg.APNSKeyPath != "" && cfg.APNSKeyPEM != "" {
		return nil, fmt.Errorf("push: configure only one of apns_key_path and apns_key_pem")
	}
	if cfg.APNSKeyID == "" || cfg.APNSTeamID == "" || cfg.APNSBundleID == "" ||
		(cfg.APNSKeyPath == "" && cfg.APNSKeyPEM == "") {
		return nil, fmt.Errorf(
			"push: apns requires a key, key id, team id, and bundle id",
		)
	}

	var (
		authKey *ecdsa.PrivateKey
		err     error
	)
	if cfg.APNSKeyPath != "" {
		authKey, err = token.AuthKeyFromFile(cfg.APNSKeyPath)
	} else {
		authKey, err = token.AuthKeyFromBytes([]byte(cfg.APNSKeyPEM))
	}
	if err != nil {
		return nil, fmt.Errorf("push: loading apns key: %w", err)
	}

	client := apns2.NewTokenClient(&token.Token{
		AuthKey: authKey,
		KeyID:   cfg.APNSKeyID,
		TeamID:  cfg.APNSTeamID,
	})
	switch cfg.APNSEnvironment {
	case "sandbox":
		client.Development()
	case "production":
		client.Production()
	default:
		return nil, fmt.Errorf("push: apns_environment must be sandbox or production")
	}
	return &APNSSender{client: client, topic: cfg.APNSBundleID}, nil
}

func (s *APNSSender) Send(
	ctx context.Context,
	deviceToken string,
	wake Wake,
) error {
	payload := map[string]any{
		"aps": map[string]any{"content-available": 1},
	}
	for key, value := range wakeData(wake) {
		payload[key] = value
	}
	response, err := s.client.PushWithContext(ctx, &apns2.Notification{
		DeviceToken: deviceToken,
		Topic:       s.topic,
		Payload:     payload,
		ApnsID:      wake.EventID,
		PushType:    apns2.PushTypeBackground,
		Priority:    apns2.PriorityLow,
	})
	if err != nil {
		return fmt.Errorf("push: sending apns wake-up: %w", err)
	}
	if response == nil {
		return fmt.Errorf("push: apns returned no response")
	}
	if response.Sent() {
		return nil
	}
	if apnsTokenInvalid(response.Reason) {
		return fmt.Errorf("%w: apns reason %s", ErrTokenUnregistered, response.Reason)
	}
	return fmt.Errorf(
		"push: apns rejected wake-up with status %d: %s",
		response.StatusCode,
		response.Reason,
	)
}

func apnsTokenInvalid(reason string) bool {
	switch reason {
	case apns2.ReasonBadDeviceToken,
		apns2.ReasonDeviceTokenNotForTopic,
		apns2.ReasonExpiredToken,
		apns2.ReasonUnregistered:
		return true
	default:
		return false
	}
}
