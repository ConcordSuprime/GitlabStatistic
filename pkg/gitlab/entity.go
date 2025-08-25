package gitlab

import "time"

type User struct {
	ID                  int64                  `json:"id"`
	Name                string                 `json:"name"`
	Username            string                 `json:"username"`
	Email               string                 `json:"email"`
	State               string                 `json:"state"`
	WebURL              string                 `json:"web_url"`
	IsAdmin             bool                   `json:"is_admin"`
	AvatarURL           string                 `json:"avatar_url"`
	Bio                 string                 `json:"bio"`
	Bot                 bool                   `json:"bot"`
	ConfirmedAt         *time.Time             `json:"confirmed_at"`
	CanCreateProject    bool                   `json:"can_create_project"`
	PrivateProfile      bool                   `json:"private_profile"`
	External            bool                   `json:"external"`
	PublicEmail         *string                `json:"public_email"`
	Skype               string                 `json:"skype"`
	Following           int                    `json:"following"`
	LocalTime           *string                `json:"local_time"`
	LastSignInAt        *time.Time             `json:"last_sign_in_at"`
	ThemeID             int                    `json:"theme_id"`
	CommitEmail         string                 `json:"commit_email"`
	JobTitle            string                 `json:"job_title"`
	IsFollowed          bool                   `json:"is_followed"`
	ColorSchemeID       int                    `json:"color_scheme_id"`
	Locked              bool                   `json:"locked"`
	CreatedAt           *time.Time             `json:"created_at"`
	ProjectsLimit       int                    `json:"projects_limit"`
	CanCreateGroup      bool                   `json:"can_create_group"`
	WorkInformation     *string                `json:"work_information"`
	TwoFactorEnabled    bool                   `json:"two_factor_enabled"`
	Location            string                 `json:"location"`
	Discord             string                 `json:"discord"`
	Pronouns            *string                `json:"pronouns"`
	LastActivityOn      *string                `json:"last_activity_on"`
	Identities          []interface{}          `json:"identities"`
	Note                string                 `json:"note"`
	Linkedin            string                 `json:"linkedin"`
	Organization        string                 `json:"organization"`
	Followers           int                    `json:"followers"`
	CurrentSignInAt     *time.Time             `json:"current_sign_in_at"`
	NamespaceID         int64                  `json:"namespace_id"`
	CreatedBy           map[string]interface{} `json:"created_by"`
	EmailResetOfferedAt *time.Time             `json:"email_reset_offered_at"`
}
