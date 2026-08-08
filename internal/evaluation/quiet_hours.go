package evaluation

import (
	"time"

	"notification-preferences-service/internal/domain"
	"notification-preferences-service/internal/preferences"
)

func isInQuietHours(qh preferences.QuietHours, datetime string) (bool, error) {
	date, err := domain.ParseISO8601(datetime)
	if err != nil {
		return false, err
	}

	loc, err := time.LoadLocation(qh.Timezone)
	if err != nil {
		return false, err
	}

	currentTime := date.In(loc).Format("15:04")
	start, end := qh.Start, qh.End

	if start <= end {
		return currentTime >= start && currentTime < end, nil
	}
	return currentTime >= start || currentTime < end, nil
}
