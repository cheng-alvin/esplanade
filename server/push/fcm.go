package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cheng-alvin/esplanade/server/config"
	fcmapi "google.golang.org/api/fcm/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

type FCMSender struct {
	service   *fcmapi.Service
	projectID string
}

func newFCMSender(
	ctx context.Context,
	cfg *config.Config,
) (*FCMSender, error) {
	configured := cfg.FCMCredentialsPath != "" ||
		cfg.FCMCredentialsJSON != "" || cfg.FCMProjectID != ""
	if !configured {
		return nil, nil
	}
	if cfg.FCMCredentialsPath != "" && cfg.FCMCredentialsJSON != "" {
		return nil, fmt.Errorf(
			"push: configure only one of fcm_credentials_path and fcm_credentials_json",
		)
	}
	if cfg.FCMProjectID == "" ||
		(cfg.FCMCredentialsPath == "" && cfg.FCMCredentialsJSON == "") {
		return nil, fmt.Errorf("push: fcm requires credentials and a project id")
	}

	opts := []option.ClientOption{
		option.WithScopes(fcmapi.FirebaseMessagingScope),
	}
	if cfg.FCMCredentialsPath != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.FCMCredentialsPath))
	} else {
		opts = append(opts, option.WithCredentialsJSON(
			[]byte(cfg.FCMCredentialsJSON),
		))
	}
	service, err := fcmapi.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("push: configuring fcm: %w", err)
	}
	return &FCMSender{service: service, projectID: cfg.FCMProjectID}, nil
}

func (s *FCMSender) Send(
	ctx context.Context,
	deviceToken string,
	wake Wake,
) error {
	_, err := s.service.Projects.Messages.Send(
		"projects/"+s.projectID,
		&fcmapi.SendMessageRequest{Message: &fcmapi.Message{
			Token: deviceToken,
			Data:  wakeData(wake),
			Android: &fcmapi.AndroidConfig{
				Priority: "HIGH",
			},
		}},
	).Context(ctx).Do()
	if err == nil {
		return nil
	}
	if fcmTokenInvalid(err) {
		return ErrTokenUnregistered
	}
	return fmt.Errorf("push: sending fcm wake-up: %w", err)
}

func fcmTokenInvalid(err error) bool {
	var apiErr *googleapi.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	var body struct {
		Error struct {
			Details []struct {
				Type      string `json:"@type"`
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(apiErr.Body), &body); err != nil {
		return false
	}
	for _, detail := range body.Error.Details {
		if detail.Type != "type.googleapis.com/google.firebase.fcm.v1.FcmError" {
			continue
		}
		switch detail.ErrorCode {
		case "UNREGISTERED", "SENDER_ID_MISMATCH":
			return true
		}
	}
	return false
}
