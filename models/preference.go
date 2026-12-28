package models

import "time"

type UserPreference struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Locale    string    `json:"locale"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
