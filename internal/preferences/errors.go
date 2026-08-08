package preferences

import "errors"

var (
	ErrPreferenceNotFound = errors.New("preference override not found")
	ErrQuietHoursNotFound = errors.New("quiet hours not found")
)
