package domain

import "strings"

type NotificationType string

const (
	NotificationTypeTransactionalEmail NotificationType = "transactional_email"
	NotificationTypeMarketingEmail     NotificationType = "marketing_email"
	NotificationTypeTransactionalSms   NotificationType = "transactional_sms"
	NotificationTypeMarketingSms       NotificationType = "marketing_sms"
	NotificationTypeTransactionalPush  NotificationType = "transactional_push"
	NotificationTypeMarketingPush      NotificationType = "marketing_push"
)

var NotificationTypes = []NotificationType{
	NotificationTypeTransactionalEmail,
	NotificationTypeMarketingEmail,
	NotificationTypeTransactionalSms,
	NotificationTypeMarketingSms,
	NotificationTypeTransactionalPush,
	NotificationTypeMarketingPush,
}

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSms   Channel = "sms"
	ChannelPush  Channel = "push"
)

var Channels = []Channel{ChannelEmail, ChannelSms, ChannelPush}

type Decision string

const (
	DecisionAllow Decision = "allow"
	DecisionDeny  Decision = "deny"
)

type EvaluationReason string

const (
	ReasonBlockedByGlobalPolicy     EvaluationReason = "blocked_by_global_policy"
	ReasonQuietHours                EvaluationReason = "quiet_hours"
	ReasonUserPreferenceDisabled    EvaluationReason = "user_preference_disabled"
	ReasonDefaultPreferenceDisabled EvaluationReason = "default_preference_disabled"
	ReasonUserPreferenceEnabled     EvaluationReason = "user_preference_enabled"
	ReasonDefaultAllowed            EvaluationReason = "default_allowed"
)

func IsMarketingType(t NotificationType) bool {
	return strings.HasPrefix(string(t), "marketing_")
}

func ChannelForType(t NotificationType) Channel {
	switch {
	case strings.HasSuffix(string(t), "_email"):
		return ChannelEmail
	case strings.HasSuffix(string(t), "_sms"):
		return ChannelSms
	default:
		return ChannelPush
	}
}

func IsValidTypeChannelPair(t NotificationType, c Channel) bool {
	return ChannelForType(t) == c
}

func (t NotificationType) Valid() bool {
	for _, v := range NotificationTypes {
		if v == t {
			return true
		}
	}
	return false
}

func (c Channel) Valid() bool {
	for _, v := range Channels {
		if v == c {
			return true
		}
	}
	return false
}
