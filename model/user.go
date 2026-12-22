package model

import (
	"encoding/json"
	"strconv"
)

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

// OAInfoField holds a localized label/value pair inside Zalo's oaInfo payload
// (category, hotline, website, address, openTime; compact-app-pc.pretty.js:610088-610138).
type OAInfoField struct {
	Label string `json:"label,omitempty"`
	Value string `json:"value,omitempty"`
}

// OAInfo holds Official Account metadata returned inside /api/social/friend/getprofiles/v2.
type OAInfo struct {
	Description string       `json:"description,omitempty"`
	AppURL      string       `json:"appUrl,omitempty"`
	Category    *OAInfoField `json:"category,omitempty"`
	Hotline     *OAInfoField `json:"hotline,omitempty"`
	Website     *OAInfoField `json:"website,omitempty"`
	Address     *OAInfoField `json:"address,omitempty"`
	OpenTime    *OAInfoField `json:"openTime,omitempty"`
	GroupMsg    *int         `json:"group_msg,omitempty"`
}

// OAStatus holds Official Account block status returned in profile.oa_status
// (compact-app-pc.pretty.js:418461-418462, 418659-418662).
type OAStatus struct {
	Blocked int `json:"blocked,omitempty"`
}

func (s *OAStatus) UnmarshalJSON(data []byte) error {
	var raw struct {
		Blocked json.RawMessage `json:"blocked"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	s.Blocked = parseModelInt(raw.Blocked)
	return nil
}

// OAProfile holds Official Account profile details fetched via
// POST /api/social/friend/getprofiles/v2 (cmd 11140).
type OAProfile struct {
	UID         ID              `json:"userId"`
	DisplayName string          `json:"displayName"`
	ZaloName    string          `json:"zaloName"`
	Avatar      string          `json:"avatar"`
	Cover       string          `json:"cover"`
	Type        int             `json:"type"`
	OAInfo      *OAInfo         `json:"oaInfo,omitempty"`
	OAStatus    *OAStatus       `json:"oa_status,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

// IsVerified matches Real Zalo PC isOAVerifiedByInfo
// (compact-app-pc.pretty.js:418634-418640): binary representation of type has
// length >= 3 and bit index 2 (from MSB) == '1'.
func (o OAProfile) IsVerified() bool {
	return IsOAVerifiedType(o.Type)
}

// IsZaloBot matches Real Zalo PC isZaloBotByInfo
// (compact-app-pc.pretty.js:418645-418651): binary representation of type has
// length >= 4 and MSB == '1'.
func (o OAProfile) IsZaloBot() bool {
	return IsZaloBotType(o.Type)
}

// IsBlocked reports whether oa_status.blocked is non-zero.
func (o OAProfile) IsBlocked() bool {
	return o.OAStatus != nil && o.OAStatus.Blocked != 0
}

// IsOAVerifiedType reports whether a Zalo profile.type integer encodes a
// verified Official Account (matching compact-app-pc.pretty.js:418634-418640).
func IsOAVerifiedType(profileType int) bool {
	if profileType <= 0 {
		return false
	}
	bits := strconv.FormatInt(int64(profileType), 2)
	return len(bits) >= 3 && bits[2] == '1'
}

// IsZaloBotType reports whether a Zalo profile.type integer encodes a Zalo Bot
// account (matching compact-app-pc.pretty.js:418645-418657).
func IsZaloBotType(profileType int) bool {
	if profileType <= 0 {
		return false
	}
	bits := strconv.FormatInt(int64(profileType), 2)
	return len(bits) >= 4 && bits[0] == '1'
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
	Type        int             `json:"type,omitempty"`
	OAInfo      *OAInfo         `json:"oaInfo,omitempty"`
	OAStatus    *OAStatus       `json:"oa_status,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

// UnmarshalJSON accepts both camelCase (getprofiles/v2, getfriends) and
// snake_case (friend/profile/get, friend/search/by-user-name) wire payloads.
func (u *UserProfile) UnmarshalJSON(data []byte) error {
	type fields UserProfile
	var wire struct {
		fields
		UIDSnake        ID              `json:"uid"`
		UserIDSnake     ID              `json:"user_id"`
		IDAlt           ID              `json:"id"`
		UsernameSnake   string          `json:"user_name"`
		DisplaySnake    string          `json:"display_name"`
		DNameAlt        string          `json:"dName"`
		DPNAlt          string          `json:"dpn"`
		ZaloNameSnake   string          `json:"zalo_name"`
		AvatarAlt       string          `json:"avt"`
		SDobAlt         string          `json:"sDob"`
		PhoneSnake      string          `json:"phone_number"`
		PhoneAlt        string          `json:"phone"`
		IsFrCamel       json.RawMessage `json:"isFr"`
		IsFrSnake       json.RawMessage `json:"is_fr"`
		IsFriendAlt     json.RawMessage `json:"isFriend"`
		IsBlockedCamel  json.RawMessage `json:"isBlocked"`
		IsBlockedSnake  json.RawMessage `json:"is_blocked"`
		LastActionCamel json.RawMessage `json:"lastActionTime"`
		LastActionSnake json.RawMessage `json:"last_action_time"`
		LastUpdateCamel json.RawMessage `json:"lastUpdateTime"`
		LastUpdateSnake json.RawMessage `json:"last_update_time"`
		GlobalIDSnake   string          `json:"global_id"`
		GenderRaw       json.RawMessage `json:"gender"`
		DOBRaw          json.RawMessage `json:"dob"`
		TypeRaw         json.RawMessage `json:"type"`
		OAInfoSnake     *OAInfo         `json:"oa_info"`
		OAStatusCamel   *OAStatus       `json:"oaStatus"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*u = UserProfile(wire.fields)
	if u.UID.IsEmpty() {
		u.UID = wire.UIDSnake
	}
	if u.UID.IsEmpty() {
		u.UID = wire.UserIDSnake
	}
	if u.UID.IsEmpty() {
		u.UID = wire.IDAlt
	}
	if u.Username == "" {
		u.Username = wire.UsernameSnake
	}
	if u.DisplayName == "" {
		u.DisplayName = firstNonEmptyStr(wire.DisplaySnake, wire.DNameAlt, wire.DPNAlt)
	}
	if u.ZaloName == "" {
		u.ZaloName = wire.ZaloNameSnake
	}
	if u.Avatar == "" {
		u.Avatar = wire.AvatarAlt
	}
	if u.SDob == "" {
		u.SDob = wire.SDobAlt
	}
	if u.PhoneNumber == "" {
		u.PhoneNumber = firstNonEmptyStr(wire.PhoneSnake, wire.PhoneAlt)
	}
	if v, ok := parseModelIntOK(wire.IsFrCamel); ok {
		u.IsFr = v
	} else if v, ok := parseModelIntOK(wire.IsFrSnake); ok {
		u.IsFr = v
	} else if v, ok := parseModelIntOK(wire.IsFriendAlt); ok {
		u.IsFr = v
	}
	if v, ok := parseModelIntOK(wire.IsBlockedCamel); ok {
		u.IsBlocked = v
	} else if v, ok := parseModelIntOK(wire.IsBlockedSnake); ok {
		u.IsBlocked = v
	}
	if v, ok := parseModelInt64OK(wire.LastActionCamel); ok {
		u.LastAction = v
	} else if v, ok := parseModelInt64OK(wire.LastActionSnake); ok {
		u.LastAction = v
	}
	if v, ok := parseModelInt64OK(wire.LastUpdateCamel); ok {
		u.LastUpdate = v
	} else if v, ok := parseModelInt64OK(wire.LastUpdateSnake); ok {
		u.LastUpdate = v
	}
	if u.GlobalID == "" {
		u.GlobalID = wire.GlobalIDSnake
	}
	if v, ok := parseModelIntOK(wire.GenderRaw); ok {
		u.Gender = v
	}
	if v, ok := parseModelInt64OK(wire.DOBRaw); ok {
		u.DOB = v
	}
	if v, ok := parseModelIntOK(wire.TypeRaw); ok {
		u.Type = v
	}
	if u.OAInfo == nil {
		u.OAInfo = wire.OAInfoSnake
	}
	if u.OAStatus == nil {
		u.OAStatus = wire.OAStatusCamel
	}
	return nil
}

type MiniProfile struct {
	UID         ID              `json:"id"`
	DisplayName string          `json:"dName"`
	ZaloName    string          `json:"zaloName"`
	Avatar      string          `json:"avatar"`
	AccountStt  int             `json:"accountStatus"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

func (m *MiniProfile) UnmarshalJSON(data []byte) error {
	type fields MiniProfile
	var wire struct {
		fields
		UserID       ID              `json:"userId"`
		UIDSnake     ID              `json:"uid"`
		DisplayName  string          `json:"displayName"`
		DisplaySnake string          `json:"display_name"`
		ZaloSnake    string          `json:"zalo_name"`
		AccountStt   json.RawMessage `json:"accountStatus"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*m = MiniProfile(wire.fields)
	if m.UID.IsEmpty() {
		m.UID = wire.UserID
	}
	if m.UID.IsEmpty() {
		m.UID = wire.UIDSnake
	}
	if m.DisplayName == "" {
		m.DisplayName = firstNonEmptyStr(wire.DisplayName, wire.DisplaySnake)
	}
	if m.ZaloName == "" {
		m.ZaloName = wire.ZaloSnake
	}
	if v, ok := parseModelIntOK(wire.AccountStt); ok {
		m.AccountStt = v
	}
	return nil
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
