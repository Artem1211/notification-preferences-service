package domain

import (
	"regexp"
	"time"

	"github.com/go-playground/validator/v10"
)

var timeRegex = regexp.MustCompile(`^(0[0-9]|1[0-9]|2[0-3]):[0-5][0-9]$`)

func RegisterValidators(v *validator.Validate) error {
	if err := v.RegisterValidation("hhmm", validateHHMM); err != nil {
		return err
	}
	if err := v.RegisterValidation("tzvalid", validateTimezone); err != nil {
		return err
	}
	if err := v.RegisterValidation("iso8601", validateISO8601); err != nil {
		return err
	}
	return v.RegisterValidation("typechannel", validateTypeChannelPair)
}

func validateHHMM(fl validator.FieldLevel) bool {
	return timeRegex.MatchString(fl.Field().String())
}

func validateTimezone(fl validator.FieldLevel) bool {
	_, err := time.LoadLocation(fl.Field().String())
	return err == nil
}

func validateISO8601(fl validator.FieldLevel) bool {
	_, err := ParseISO8601(fl.Field().String())
	return err == nil
}

func ParseISO8601(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, value)
}

func validateTypeChannelPair(fl validator.FieldLevel) bool {
	notificationType := NotificationType(fl.Field().String())

	channelField := fl.Parent().FieldByName(fl.Param())
	if !channelField.IsValid() {
		return true
	}
	channel := Channel(channelField.String())

	if notificationType == "" || channel == "" {
		return true
	}

	return IsValidTypeChannelPair(notificationType, channel)
}
