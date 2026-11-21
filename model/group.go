package model

import "encoding/json"

type GroupSetting struct {
	BlockName        int `json:"blockName"`
	SignAdminMsg     int `json:"signAdminMsg"`
	AddMemberOnly    int `json:"addMemberOnly"`
	SetTopicOnly     int `json:"setTopicOnly"`
	EnableMsgHistory int `json:"enableMsgHistory"`
	LockCreatePost   int `json:"lockCreatePost"`
	LockCreatePoll   int `json:"lockCreatePoll"`
	JoinAppr         int `json:"joinAppr"`
	BannFeature      int `json:"bannFeature"`
	DirtyMedia       int `json:"dirtyMedia"`
	BanDuration      int `json:"banDuration"`
	LockSendMsg      int `json:"lockSendMsg"`
	LockViewMember   int `json:"lockViewMember"`
}

type GroupInfo struct {
	GroupID      ID              `json:"groupId"`
	Name         string          `json:"name"`
	Desc         string          `json:"desc"`
	Type         int             `json:"type"`
	CreatorID    ID              `json:"creatorId"`
	Version      string          `json:"version"`
	Avatar       string          `json:"avt"`
	FullAvatar   string          `json:"fullAvt"`
	AdminIDs     []ID            `json:"adminIds"`
	MemberIDs    []ID            `json:"memberIds"`
	TotalMember  int             `json:"totalMember"`
	MaxMember    int             `json:"maxMember"`
	Setting      GroupSetting    `json:"setting"`
	CreatedTime  int64           `json:"createdTime"`
	InviteLink   string          `json:"link,omitempty"`
	Raw          json.RawMessage `json:"raw,omitempty"`
}

type GroupSummary struct {
	GroupID ID     `json:"groupId"`
	Version string `json:"version"`
}

type PendingMember struct {
	UID         ID     `json:"uid"`
	DisplayName string `json:"dpn"`
	Avatar      string `json:"avatar"`
	ReqTime     int64  `json:"time"`
}

type GroupLink struct {
	Link           string          `json:"link"`
	ExpirationDate int64           `json:"expiration_date"`
	Enabled        int             `json:"enabled"`
	Raw            json.RawMessage `json:"raw,omitempty"`
}

type GroupInviteItem struct {
	GroupID     ID              `json:"groupId"`
	GroupName   string          `json:"name"`
	InviterUID  ID              `json:"inviterId"`
	ExpiredTime int64           `json:"expiredTime"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}
