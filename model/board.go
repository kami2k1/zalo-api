package model

import "encoding/json"

type PollOption struct {
	OptionID int64    `json:"option_id"`
	Content  string   `json:"content"`
	Votes    int      `json:"vote"`
	Voters   []ID     `json:"voters,omitempty"`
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
	ID          int      `json:"id"`
	Weight      int      `json:"weight"`
	Enable      bool     `json:"enable"`
	Content     string   `json:"content"`
	StartTime   int64    `json:"startTime"`
	EndTime     int64    `json:"endTime"`
	Scope       int      `json:"scope"`
	UIDs        []ID     `json:"uids,omitempty"`
	Recurrence  []string `json:"recurrence,omitempty"`
	CreatedTime int64    `json:"createdTime"`
	ModifiedTime int64   `json:"modifiedTime"`
}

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
}

type StickerCategory struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Desc        string `json:"desc"`
	TotalImage  int    `json:"totalImage"`
	ThumbImg    string `json:"thumbImg"`
	Source      int    `json:"source"`
}
