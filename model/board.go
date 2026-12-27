package model

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

type PollOption struct {
	OptionID int64  `json:"option_id"`
	Content  string `json:"content"`
	Votes    int    `json:"vote"`
	Voters   []ID   `json:"voters,omitempty"`
	// Voted is independent of Voters, which may be omitted for anonymous polls.
	// A nil value identifies older replies where only Voters is available.
	Voted *bool `json:"voted,omitempty"`
}

func (option *PollOption) UnmarshalJSON(data []byte) error {
	type legacy PollOption
	var wire struct {
		legacy
		Votes *int `json:"votes"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*option = PollOption(wire.legacy)
	if wire.Votes != nil {
		option.Votes = *wire.Votes
	}
	return nil
}

type Poll struct {
	PollID            int64           `json:"poll_id"`
	Creator           ID              `json:"creator"`
	Question          string          `json:"question"`
	Options           []PollOption    `json:"options"`
	Joined            bool            `json:"joined"`
	Closed            bool            `json:"closed"`
	PollType          int             `json:"poll_type"`
	AllowMultiChoices bool            `json:"allow_multi_choices"`
	AllowAddNewOption bool            `json:"allow_add_new_option"`
	HideVotePreview   bool            `json:"hide_vote_preview"`
	IsAnonymous       bool            `json:"is_anonymous"`
	CreatedTime       int64           `json:"created_time"`
	UpdatedTime       int64           `json:"updated_time"`
	ExpiredTime       int64           `json:"expired_time"`
	Raw               json.RawMessage `json:"raw,omitempty"`
}

// Keep accepting existing desktop archives while giving PC wire fields
// precedence even when the server explicitly sends false.
func (poll *Poll) UnmarshalJSON(data []byte) error {
	type legacy Poll
	var wire struct {
		legacy
		Hidden *bool `json:"is_hide_vote_preview"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*poll = Poll(wire.legacy)
	if wire.Hidden != nil {
		poll.HideVotePreview = *wire.Hidden
	}
	return nil
}

type BoardItem struct {
	ID          ID              `json:"id"`
	Type        int             `json:"type"`
	Color       int             `json:"color"`
	Emoji       string          `json:"emoji"`
	StartTime   int64           `json:"startTime"`
	Duration    int64           `json:"duration"`
	Params      json.RawMessage `json:"params"`
	CreatorID   ID              `json:"creatorId"`
	CreatedTime int64           `json:"createTime"`
	UpdatedTime int64           `json:"editTime"`
	Repeat      int             `json:"repeat"`
}

type TodoItem struct {
	ID          ID              `json:"id"`
	Title       string          `json:"title"`
	Content     string          `json:"content"`
	Status      int             `json:"status"`
	CreatorID   ID              `json:"creatorId"`
	Assignees   []ID            `json:"assignees"`
	DueDate     int64           `json:"dueDate"`
	CreatedTime int64           `json:"createdTime"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type Label struct {
	ID            int      `json:"id"`
	Text          string   `json:"text"`
	TextKey       string   `json:"textKey"`
	Conversations []string `json:"conversations"`
	Color         string   `json:"color"`
	Offset        int      `json:"offset"`
	Emoji         string   `json:"emoji"`
	CreateTime    int64    `json:"createTime"`
}

type AliasEntry struct {
	UserID ID     `json:"userId"`
	Alias  string `json:"alias"`
}

type QuickMessage struct {
	ID           int             `json:"id"`
	Keyword      string          `json:"keyword"`
	Type         int             `json:"type"`
	CreatedTime  int64           `json:"createdTime"`
	LastModified int64           `json:"lastModified"`
	Message      json.RawMessage `json:"message"`
	Media        json.RawMessage `json:"media,omitempty"`
}

type AutoReply struct {
	ID           int      `json:"id"`
	Weight       int      `json:"weight"`
	Enable       bool     `json:"enable"`
	Content      string   `json:"content"`
	StartTime    int64    `json:"startTime"`
	EndTime      int64    `json:"endTime"`
	Scope        int      `json:"scope"`
	UIDs         []ID     `json:"uids,omitempty"`
	Recurrence   []string `json:"recurrence,omitempty"`
	CreatedTime  int64    `json:"createdTime"`
	ModifiedTime int64    `json:"modifiedTime"`
}

// Sticker extension and source constants matching Real Zalo PC v26.10.20
// (compact-app-pc.pretty.js:72342-72347, 73252-73253).
const (
	StickerExtPNG  = 0
	StickerExtJPG  = 1
	StickerExtWEBP = 2

	StickerSourceZalo  = 0
	StickerSourceTenor = 1
)

type StickerItem struct {
	ID            int    `json:"id"`
	CateID        int    `json:"cateId"`
	Type          int    `json:"type"`
	Text          string `json:"text"`
	URI           string `json:"uri"`
	Fkey          int    `json:"fkey"`
	Status        int    `json:"status"`
	StickerURL    string `json:"stickerUrl"`
	StickerSprite string `json:"stickerSpriteUrl"`
	StickerWebp   string `json:"stickerWebpUrl"`
	StickerGifURL string `json:"stickerGifUrl,omitempty"`
	TotalFrames   int    `json:"totalFrames,omitempty"`
	Duration      int    `json:"duration,omitempty"`
	Ext           int    `json:"ext,omitempty"`
	EffectID      int    `json:"effectId,omitempty"`
	Checksum      string `json:"checksum,omitempty"`
	Version       int    `json:"version,omitempty"`
	Source        int    `json:"source,omitempty"`
	Fss           string `json:"fss,omitempty"`
	FssInfo       string `json:"fssInfo,omitempty"`
}

func (s *StickerItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID               json.RawMessage `json:"id"`
		CateID           json.RawMessage `json:"cateId"`
		CatID            json.RawMessage `json:"catId"`
		Type             json.RawMessage `json:"type"`
		Text             string          `json:"text"`
		URI              string          `json:"uri"`
		Fkey             json.RawMessage `json:"fkey"`
		Status           json.RawMessage `json:"status"`
		StickerURL       string          `json:"stickerUrl"`
		StickerURLSnake  string          `json:"sticker_url"`
		StickerSprite    string          `json:"stickerSpriteUrl"`
		StickerSpriteSnk string          `json:"sticker_sprite_url"`
		StickerWebp      string          `json:"stickerWebpUrl"`
		StickerWebpSnk   string          `json:"sticker_webp_url"`
		StickerGifURL    string          `json:"stickerGifUrl"`
		StickerGifSnk    string          `json:"sticker_gif_url"`
		TotalFrames      json.RawMessage `json:"totalFrames"`
		TotalFramesSnk   json.RawMessage `json:"total_frames"`
		Duration         json.RawMessage `json:"duration"`
		Ext              json.RawMessage `json:"ext"`
		EffectID         json.RawMessage `json:"effectId"`
		EffectIDSnk      json.RawMessage `json:"effect_id"`
		Checksum         string          `json:"checksum"`
		Version          json.RawMessage `json:"version"`
		Source           json.RawMessage `json:"source"`
		Fss              string          `json:"fss"`
		FssInfo          string          `json:"fssInfo"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*s = StickerItem{
		ID:            parseModelInt(raw.ID),
		CateID:        firstModelInt(raw.CateID, raw.CatID),
		Type:          parseModelInt(raw.Type),
		Text:          raw.Text,
		URI:           raw.URI,
		Fkey:          parseModelInt(raw.Fkey),
		Status:        parseModelInt(raw.Status),
		StickerURL:    firstNonEmptyStr(raw.StickerURL, raw.StickerURLSnake),
		StickerSprite: firstNonEmptyStr(raw.StickerSprite, raw.StickerSpriteSnk),
		StickerWebp:   firstNonEmptyStr(raw.StickerWebp, raw.StickerWebpSnk),
		StickerGifURL: firstNonEmptyStr(raw.StickerGifURL, raw.StickerGifSnk),
		TotalFrames:   firstModelInt(raw.TotalFrames, raw.TotalFramesSnk),
		Duration:      parseModelInt(raw.Duration),
		Ext:           parseModelInt(raw.Ext),
		EffectID:      firstModelInt(raw.EffectID, raw.EffectIDSnk),
		Checksum:      raw.Checksum,
		Version:       parseModelInt(raw.Version),
		Source:        parseModelInt(raw.Source),
		Fss:           raw.Fss,
		FssInfo:       raw.FssInfo,
	}
	return nil
}

type StickerCategory struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Desc       string `json:"desc"`
	TotalImage int    `json:"totalImage"`
	IconURL    string `json:"iconUrl,omitempty"`
	ThumbImg   string `json:"thumbImg"`
	Source     int    `json:"source"`
	Status     int    `json:"status,omitempty"`
	Type       int    `json:"type,omitempty"`
	Version    int    `json:"version,omitempty"`
	IsHidden   int    `json:"isHidden,omitempty"`
}

func (c *StickerCategory) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID            json.RawMessage `json:"id"`
		Name          string          `json:"name"`
		Desc          string          `json:"desc"`
		TotalImage    json.RawMessage `json:"totalImage"`
		TotalImageSnk json.RawMessage `json:"total_image"`
		IconURL       string          `json:"iconUrl"`
		IconURLSnk    string          `json:"icon_url"`
		ThumbImg      string          `json:"thumbImg"`
		ThumbImgSnk   string          `json:"thumb_img"`
		Source        json.RawMessage `json:"source"`
		Status        json.RawMessage `json:"status"`
		Type          json.RawMessage `json:"type"`
		Version       json.RawMessage `json:"version"`
		IsHidden      json.RawMessage `json:"isHidden"`
		IsHiddenSnk   json.RawMessage `json:"is_hidden"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*c = StickerCategory{
		ID:         parseModelInt(raw.ID),
		Name:       raw.Name,
		Desc:       raw.Desc,
		TotalImage: firstModelInt(raw.TotalImage, raw.TotalImageSnk),
		IconURL:    firstNonEmptyStr(raw.IconURL, raw.IconURLSnk),
		ThumbImg:   firstNonEmptyStr(raw.ThumbImg, raw.ThumbImgSnk),
		Source:     parseModelInt(raw.Source),
		Status:     parseModelInt(raw.Status),
		Type:       parseModelInt(raw.Type),
		Version:    parseModelInt(raw.Version),
		IsHidden:   firstModelInt(raw.IsHidden, raw.IsHiddenSnk),
	}
	return nil
}

// PersonalizedStickers holds the decoded response of
// /api/message/sticker/personalized/list (cmd 11745).
type PersonalizedStickers struct {
	Version       int   `json:"version,omitempty"`
	ExpiredTime   int64 `json:"expired_time,omitempty"`
	CateIDs       []int `json:"cateIds,omitempty"`
	RemoveSticker []int `json:"removeSticker,omitempty"`
}

func (p *PersonalizedStickers) UnmarshalJSON(data []byte) error {
	var raw struct {
		Version         json.RawMessage   `json:"version"`
		ExpiredTime     json.RawMessage   `json:"expired_time"`
		ExpiredTimeCam  json.RawMessage   `json:"expiredTime"`
		StickerCates    []json.RawMessage `json:"sticker_cates"`
		StickerCatesCam []json.RawMessage `json:"stickerCates"`
		CateIDs         []json.RawMessage `json:"cateIds"`
		CateIDsSnk      []json.RawMessage `json:"cate_ids"`
		RemoveSticker   []json.RawMessage `json:"removeSticker"`
		RemoveSnk       []json.RawMessage `json:"remove_sticker"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	cates := raw.StickerCates
	if len(cates) == 0 {
		cates = raw.StickerCatesCam
	}
	if len(cates) == 0 {
		cates = raw.CateIDs
	}
	if len(cates) == 0 {
		cates = raw.CateIDsSnk
	}
	removed := raw.RemoveSticker
	if len(removed) == 0 {
		removed = raw.RemoveSnk
	}
	exp := int64(parseModelInt(raw.ExpiredTime))
	if exp == 0 {
		exp = int64(parseModelInt(raw.ExpiredTimeCam))
	}
	*p = PersonalizedStickers{
		Version:       parseModelInt(raw.Version),
		ExpiredTime:   exp,
		CateIDs:       parseModelIntSlice(cates),
		RemoveSticker: parseRemovedStickerIDs(removed),
	}
	return nil
}

func parseRemovedStickerIDs(items []json.RawMessage) []int {
	if len(items) == 0 {
		return nil
	}
	out := make([]int, 0, len(items))
	for _, item := range items {
		if n, ok := parseModelIntOK(item); ok && n > 0 {
			out = append(out, n)
			continue
		}
		var obj struct {
			StickerID    json.RawMessage `json:"sticker_id"`
			StickerIDCam json.RawMessage `json:"stickerId"`
			ID           json.RawMessage `json:"id"`
		}
		if json.Unmarshal(item, &obj) == nil {
			for _, cand := range []json.RawMessage{obj.StickerID, obj.StickerIDCam, obj.ID} {
				if n, ok := parseModelIntOK(cand); ok && n > 0 {
					out = append(out, n)
					break
				}
			}
		}
	}
	return out
}

func parseModelInt(raw json.RawMessage) int {
	v, _ := parseModelIntOK(raw)
	return v
}

func parseModelIntOK(raw json.RawMessage) (int, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	var n int
	if json.Unmarshal(trimmed, &n) == nil {
		return n, true
	}
	var f float64
	if json.Unmarshal(trimmed, &f) == nil {
		return int(f), true
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		if b {
			return 1, true
		}
		return 0, true
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		s = strings.TrimSpace(strings.ToLower(s))
		switch s {
		case "":
			return 0, false
		case "true":
			return 1, true
		case "false":
			return 0, true
		default:
			if parsed, err := strconv.Atoi(s); err == nil {
				return parsed, true
			}
			if parsed, err := strconv.ParseFloat(s, 64); err == nil {
				return int(parsed), true
			}
		}
	}
	return 0, false
}

func firstModelInt(raws ...json.RawMessage) int {
	for _, r := range raws {
		if v, ok := parseModelIntOK(r); ok {
			return v
		}
	}
	return 0
}

func parseModelInt64OK(raw json.RawMessage) (int64, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	var n int64
	if json.Unmarshal(trimmed, &n) == nil {
		return n, true
	}
	var f float64
	if json.Unmarshal(trimmed, &f) == nil {
		return int64(f), true
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		s = strings.TrimSpace(s)
		if s == "" {
			return 0, false
		}
		if parsed, err := strconv.ParseInt(s, 10, 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

func parseModelBoolOK(raw json.RawMessage) (bool, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false, false
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		return b, true
	}
	if n, ok := parseModelIntOK(trimmed); ok {
		return n != 0, true
	}
	return false, false
}

func parseModelIntSlice(raws []json.RawMessage) []int {
	if len(raws) == 0 {
		return nil
	}
	out := make([]int, 0, len(raws))
	for _, r := range raws {
		if v, ok := parseModelIntOK(r); ok {
			out = append(out, v)
		}
	}
	return out
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
