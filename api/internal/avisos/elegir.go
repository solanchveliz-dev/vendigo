package avisos

import (
	"context"
	"log/slog"

	"github.com/solanchveliz-dev/vendigo/api/internal/config"
	"github.com/solanchveliz-dev/vendigo/api/internal/core"
)

// Elegir devuelve por dónde salen los SMS, según la configuración:
//   - OTP_CANAL=log: no salen; se escriben en la consola (solo para desarrollo).
//   - OTP_CANAL=sms y SMS_PROVEEDOR=twilio: Twilio.
//   - OTP_CANAL=sms y SMS_PROVEEDOR=sns: Amazon SNS.
//
// La API y el worker usan la misma elección.
func Elegir(ctx context.Context, cfg config.Config) (core.Notificador, error) {
	if cfg.OTPCanal != "sms" {
		return core.NotificadorConsola{}, nil
	}
	if cfg.SMSProveedor == "twilio" {
		t, err := NuevoTwilio(cfg.TwilioSID, cfg.TwilioToken, cfg.TwilioDesde, cfg.TwilioServicio, cfg.TwilioURL)
		if err != nil {
			return nil, err
		}
		slog.Info("sms: usando Twilio")
		return t, nil
	}
	s, err := NuevoSNS(ctx, cfg.SMSRegion)
	if err != nil {
		return nil, err
	}
	slog.Info("sms: usando Amazon SNS", "region", cfg.SMSRegion)
	return s, nil
}
