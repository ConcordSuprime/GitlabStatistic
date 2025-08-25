package gitlab

import (
	"fmt"
	"time"
)

// mapToUser конвертирует map[string]interface{} в User
func mapToUser(data map[string]interface{}) User {
	toString := func(v interface{}) string {
		if v == nil {
			return ""
		}
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprintf("%v", v)
	}

	toStringPtr := func(v interface{}) *string {
		if v == nil {
			return nil
		}
		s := toString(v)
		return &s
	}

	toBool := func(v interface{}) bool {
		if b, ok := v.(bool); ok {
			return b
		}
		return false
	}

	toInt := func(v interface{}) int {
		if f, ok := v.(float64); ok {
			return int(f)
		}
		return 0
	}

	toInt64 := func(v interface{}) int64 {
		if f, ok := v.(float64); ok {
			return int64(f)
		}
		return 0
	}

	toTimePtr := func(v interface{}) *time.Time {
		if v == nil {
			return nil
		}
		if s, ok := v.(string); ok && s != "" {
			t, err := time.Parse(time.RFC3339, s)
			if err == nil {
				return &t
			}
		}
		return nil
	}

	var identities []interface{}
	if idents, ok := data["identities"].([]interface{}); ok {
		identities = idents
	}

	var createdBy map[string]interface{}
	if cb, ok := data["created_by"].(map[string]interface{}); ok {
		createdBy = cb
	}

	return User{
		ID:                  toInt64(data["id"]),
		Name:                toString(data["name"]),
		Username:            toString(data["username"]),
		Email:               toString(data["email"]),
		State:               toString(data["state"]),
		WebURL:              toString(data["web_url"]),
		IsAdmin:             toBool(data["is_admin"]),
		AvatarURL:           toString(data["avatar_url"]),
		Bio:                 toString(data["bio"]),
		Bot:                 toBool(data["bot"]),
		ConfirmedAt:         toTimePtr(data["confirmed_at"]),
		CanCreateProject:    toBool(data["can_create_project"]),
		PrivateProfile:      toBool(data["private_profile"]),
		External:            toBool(data["external"]),
		PublicEmail:         toStringPtr(data["public_email"]),
		Skype:               toString(data["skype"]),
		Following:           toInt(data["following"]),
		LocalTime:           toStringPtr(data["local_time"]),
		LastSignInAt:        toTimePtr(data["last_sign_in_at"]),
		ThemeID:             toInt(data["theme_id"]),
		CommitEmail:         toString(data["commit_email"]),
		JobTitle:            toString(data["job_title"]),
		IsFollowed:          toBool(data["is_followed"]),
		ColorSchemeID:       toInt(data["color_scheme_id"]),
		Locked:              toBool(data["locked"]),
		CreatedAt:           toTimePtr(data["created_at"]),
		ProjectsLimit:       toInt(data["projects_limit"]),
		CanCreateGroup:      toBool(data["can_create_group"]),
		WorkInformation:     toStringPtr(data["work_information"]),
		TwoFactorEnabled:    toBool(data["two_factor_enabled"]),
		Location:            toString(data["location"]),
		Discord:             toString(data["discord"]),
		Pronouns:            toStringPtr(data["pronouns"]),
		LastActivityOn:      toStringPtr(data["last_activity_on"]),
		Identities:          identities,
		Note:                toString(data["note"]),
		Linkedin:            toString(data["linkedin"]),
		Organization:        toString(data["organization"]),
		Followers:           toInt(data["followers"]),
		CurrentSignInAt:     toTimePtr(data["current_sign_in_at"]),
		NamespaceID:         toInt64(data["namespace_id"]),
		CreatedBy:           createdBy,
		EmailResetOfferedAt: toTimePtr(data["email_reset_offered_at"]),
	}
}
