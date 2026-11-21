package model

import "encoding/json"

type AccountInfo struct {
	UID         ID              `json:"userId"`
	Username    string          `json:"username"`
	DisplayName string          `json:"displayName"`
	ZaloName    string          `json:"zaloName"`
	Avatar      string          `json:"avatar"`
	BgAvatar    string          `json:"bgavatar"`
	Cover       string          `json:"cover"`
	Gender      int             `json:"gender"`
	DOB         int64           `json:"dob"`
	SDob        string          `json:"sdob"`
	Status      string          `json:"status"`
	PhoneNumber string          `json:"phoneNumber"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type UserProfile struct {
	UID         ID              `json:"userId"`
	Username    string          `json:"username"`
	DisplayName string          `json:"displayName"`
	ZaloName    string          `json:"zaloName"`
	Avatar      string          `json:"avatar"`
	Cover       string          `json:"cover"`
	Gender      int             `json:"gender"`
	DOB         int64           `json:"dob"`
	SDob        string          `json:"sdob"`
	Status      string          `json:"status"`
	PhoneNumber string          `json:"phoneNumber"`
	IsFr        int             `json:"isFr"`
	IsBlocked   int             `json:"isBlocked"`
	LastAction  int64           `json:"lastActionTime"`
	LastUpdate  int64           `json:"lastUpdateTime"`
	GlobalID    string          `json:"globalId,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type MiniProfile struct {
	UID         ID              `json:"id"`
	DisplayName string          `json:"dName"`
	ZaloName    string          `json:"zaloName"`
	Avatar      string          `json:"avatar"`
	AccountStt  int             `json:"accountStatus"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type FriendReq struct {
	UID         ID              `json:"userId"`
	DisplayName string          `json:"displayName"`
	Avatar      string          `json:"avatar"`
	Message     string          `json:"fReqInfo"`
	Time        int64           `json:"time"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type FriendRecommend struct {
	UID         ID              `json:"userId"`
	DisplayName string          `json:"displayName"`
	Avatar      string          `json:"avatar"`
	Source      int             `json:"recommSrc"`
	Type        int             `json:"recommType"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type OnlineStatus struct {
	UID    ID     `json:"userId"`
	Status string `json:"status"`
}

type MuteEntry struct {
	ID         ID    `json:"id"`
	Duration   int64 `json:"duration"`
	StartTime  int64 `json:"startTime"`
	SystemTime int64 `json:"systemTime"`
}

type ActiveDevice struct {
	DeviceName  string          `json:"deviceName"`
	Platform    string          `json:"platform"`
	LoginTime   int64           `json:"loginTime"`
	SessionInfo string          `json:"sessionInfo"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}
