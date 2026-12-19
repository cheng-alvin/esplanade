package push

import (
	"context"
	"errors"
	"fmt"

	"github.com/cheng-alvin/esplanade/server/config"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.uber.org/zap"
)

var ErrTokenUnregistered = errors.New("push: registration token is no longer valid")

// Wake identifies a realtime event without exposing its payload to a push
// provider.
type Wake struct {
	EventID   string
	EventType string
}

type wakeSender interface {
	Send(ctx context.Context, token string, wake Wake) error
}

// Notifier dispatches wake-ups to a user's registered native devices.
type Notifier struct {
	registrations *RegistrationStore
	apns          wakeSender
	fcm           wakeSender
}

// NewNotifier configures each provider independently. Providers with no
// settings are disabled; an incomplete provider configuration is an error.
func NewNotifier(
	ctx context.Context,
	cfg *config.Config,
	registrations *RegistrationStore,
	logger *zap.Logger,
) (*Notifier, error) {
	apnsSender, err := newAPNSSender(cfg)
	if err != nil {
		return nil, err
	}
	fcmSender, err := newFCMSender(ctx, cfg)
	if err != nil {
		return nil, err
	}

	var apns wakeSender
	if apnsSender != nil {
		apns = apnsSender
	}
	var fcm wakeSender
	if fcmSender != nil {
		fcm = fcmSender
	}
	if apns == nil && fcm == nil {
		logger.Warn(
			"push providers not configured; push wake-ups disabled; realtime remains available over SSE",
		)
	} else if apns == nil {
		logger.Warn("apns not configured; ios push wake-ups disabled")
	} else if fcm == nil {
		logger.Warn("fcm not configured; android push wake-ups disabled")
	}

	return &Notifier{
		registrations: registrations,
		apns:          apns,
		fcm:           fcm,
	}, nil
}

func (n *Notifier) Register(
	ctx context.Context,
	userID, deviceID string,
	platform Platform,
	token string,
) error {
	return n.registrations.Replace(ctx, userID, deviceID, platform, token)
}

func (n *Notifier) Unregister(
	ctx context.Context,
	userID, deviceID string,
	platform Platform,
) error {
	return n.registrations.Delete(ctx, userID, deviceID, platform)
}

// Notify sends to every registered device not listed in excludeDeviceIDs. It
// attempts all recipients and returns their joined failures.
func (n *Notifier) Notify(
	ctx context.Context,
	userID string,
	wake Wake,
	excludeDeviceIDs []string,
) error {
	if n.apns == nil && n.fcm == nil {
		return nil
	}
	registrations, err := n.registrations.FindActiveForUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("push: listing registrations: %w", err)
	}

	excluded := make(map[string]struct{}, len(excludeDeviceIDs))
	for _, deviceID := range excludeDeviceIDs {
		excluded[deviceID] = struct{}{}
	}

	var failures []error
	for _, registration := range registrations {
		if _, ok := excluded[registration.DeviceID]; ok {
			continue
		}
		sender := n.senderFor(registration.Platform)
		if sender == nil {
			continue
		}
		if err := sender.Send(ctx, registration.Token, wake); err != nil {
			failures = append(failures, err)
			if errors.Is(err, ErrTokenUnregistered) {
				failures = append(failures, n.invalidate(ctx, registration)...)
			}
		}
	}
	return errors.Join(failures...)
}

func (n *Notifier) senderFor(platform Platform) wakeSender {
	switch platform {
	case PlatformAPNS:
		return n.apns
	case PlatformFCM:
		return n.fcm
	default:
		return nil
	}
}

func (n *Notifier) invalidate(
	ctx context.Context,
	registration *PushRegistration,
) []error {
	err := n.registrations.Invalidate(
		ctx,
		registration.ID(),
		registration.Token,
	)
	if err == nil || errors.Is(err, esmongo.ErrNotFound) {
		return nil
	}
	return []error{fmt.Errorf("push: invalidating registration: %w", err)}
}

func wakeData(wake Wake) map[string]string {
	// Vendor wake-ups carry routing metadata only, never realtime payload content.
	return map[string]string{
		"event_id":   wake.EventID,
		"event_type": wake.EventType,
	}
}
