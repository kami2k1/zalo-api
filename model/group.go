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

type GroupOAInfo struct {
	ID         ID     `json:"id"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar,omitempty"`
	IsVerified bool   `json:"isVerified,omitempty"`
}

func (o *GroupOAInfo) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID         ID              `json:"id"`
		Name       string          `json:"name"`
		Avatar     string          `json:"avatar"`
		IsVerified json.RawMessage `json:"isVerified"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	verified, _ := parseModelBoolOK(raw.IsVerified)
	*o = GroupOAInfo{
		ID:         raw.ID,
		Name:       raw.Name,
		Avatar:     raw.Avatar,
		IsVerified: verified,
	}
	return nil
}

type GroupInfo struct {
	GroupID       ID              `json:"groupId"`
	Name          string          `json:"name"`
	Desc          string          `json:"desc"`
	Type          int             `json:"type"`
	CreatorID     ID              `json:"creatorId"`
	Version       string          `json:"version"`
	Avatar        string          `json:"avt"`
	FullAvatar    string          `json:"fullAvt"`
	AdminIDs      []ID            `json:"adminIds"`
	MemberIDs     []ID            `json:"memberIds"`
	CurrentMems   []MiniProfile   `json:"currentMems,omitempty"`
	Admins        []MiniProfile   `json:"admins,omitempty"`
	HasMoreMember int             `json:"hasMoreMember,omitempty"`
	OAInfo        *GroupOAInfo    `json:"oaInfo,omitempty"`
	TotalMember   int             `json:"totalMember"`
	MaxMember     int             `json:"maxMember"`
	Setting       GroupSetting    `json:"setting"`
	CreatedTime   int64           `json:"createdTime"`
	InviteLink    string          `json:"link,omitempty"`
	Raw           json.RawMessage `json:"raw,omitempty"`
}

// Group metadata can carry a quoted version or an integer larger than 2^53.
// Preserve its decimal spelling and keep the existing public string field.
func (g *GroupInfo) UnmarshalJSON(data []byte) error {
	type fields GroupInfo
	var wire struct {
		fields
		Version       ID              `json:"version"`
		Grid          ID              `json:"grid"`
		HasMoreMember json.RawMessage `json:"hasMoreMember"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*g = GroupInfo(wire.fields)
	g.Version = wire.Version.String()
	if g.GroupID.IsEmpty() {
		g.GroupID = wire.Grid
	}
	if hm, ok := parseModelIntOK(wire.HasMoreMember); ok {
		g.HasMoreMember = hm
	}
	return nil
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
