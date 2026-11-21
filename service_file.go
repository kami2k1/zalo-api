package zalo

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

type FileService struct {
	client *Client
}

func (s *FileService) resolveTargetUID(toUID model.ID) model.ID {
	if s != nil && s.client != nil {
		if toUID == "0" || toUID == s.client.SelfID() {
			if send2Me := s.client.SendToMeID(); !send2Me.IsEmpty() {
				return send2Me
			}
		}
	}
	return toUID
}

func uploadTypeParam(isGroup bool) map[string]string {
	if isGroup {
		return map[string]string{"type": "11"}
	}
	return map[string]string{"type": "2"}
}

type UploadChunkReq struct {
	TargetID   model.ID
	IsGroup    bool
	FileName   string
	Content    []byte
	ChunkID    int
	TotalChunk int
	TotalSize  int64
	ClientID   string
	FeatureID  int
	FileType   string
}

type SendPhotoReq struct {
	TargetID    model.ID
	IsGroup     bool
	PhotoID     model.ID
	ClientID    string
	NormalURL   string
	HDURL       string
	ThumbURL    string
	OriURL      string
	RawURL      string
	Width       int
	Height      int
	HDSize      int64
	FileSize    int64
	ThumbSize   int64
	Caption     string
	TTL         int64
	ZSource     int
	MentionInfo string
	FileName    string
	Content     []byte
}

type SendPhotoURLReq struct {
	TargetID model.ID
	IsGroup  bool
	URL      string
	ThumbURL string
	Width    int
	Height   int
	Caption  string
	TTL      int64
	ClientID string
}

type SendFileReq struct {
	TargetID model.ID
	IsGroup  bool
	FileID   string
	FileURL  string
	FileName string
	FileSize int64
	Checksum string
	Ext      string
	FType    int
	SubType  int
	TTL      int64
	ClientID string
	Content  []byte
}

type SendVoiceReq struct {
	TargetID model.ID
	IsGroup  bool
	VoiceURL string
	FileSize int64
	TTL      int64
	ClientID string
	MsgInfo  string
	FileName string
	Content  []byte
}

type SendVideoReq struct {
	TargetID      model.ID
	IsGroup       bool
	Title         string
	VideoURL      string
	ThumbURL      string
	Duration      int64
	Width         int
	Height        int
	FileSize      int64
	VideoRotation int
	TTL           int64
	ClientID      string
	MsgInfo       string
	FileName      string
	Content       []byte
	ThumbFileName string
	ThumbContent  []byte
}

type MediaStoreListReq struct {
	TargetID  model.ID
	IsGroup   bool
	Type      int
	Limit     int
	StartTime int64
	EndTime   int64
	LastMsgID model.ID
}

type MediaStoreRemoveReq struct {
	TargetID model.ID
	IsGroup  bool
	MsgIDs   []model.ID
}

func (s *FileService) UploadPhoto(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error) {
	return s.uploadPhotoDomain(ctx, endpoints.DomainPhoto, "/api/message/upload/photo", "/api/group/upload/photo", 12651, 12652, req)
}

func (s *FileService) UploadPhotoZCloud(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error) {
	return s.uploadPhotoDomain(ctx, endpoints.DomainPhotoOriginal, "/api/message/zcloud-upload/photo", "/api/group/zcloud-upload/photo", 12671, 12672, req)
}

func (s *FileService) UploadPhotoOriginal(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error) {
	return s.uploadPhotoDomain(ctx, endpoints.DomainFile, "/api/message/photo_original/upload", "/api/group/photo_original/upload", 11772, 11820, req)
}

func (s *FileService) uploadPhotoDomain(ctx context.Context, domain string, dmPath string, groupPath string, dmCmd int, groupCmd int, req UploadChunkReq) (*model.UploadedPhoto, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() || len(req.Content) == 0 {
		return nil, errors.New("zalo: target ID and content are required")
	}
	payload, path, cmd := s.buildChunkPayload(req, dmPath, groupPath, dmCmd, groupCmd)
	query := uploadTypeParam(req.IsGroup)
	mpFile := httpclient.MultipartFile{
		FieldName: "chunkContent",
		FileName:  req.FileName,
		Content:   req.Content,
	}
	env, err := s.client.http.SessionPostMultipart(ctx, domain, path, payload, query, mpFile)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var uploaded model.UploadedPhoto
	if err := json.Unmarshal(data, &uploaded); err != nil {
		return nil, fmt.Errorf("zalo: decode uploaded photo: %w", err)
	}
	populateUploadedPhotoFields(&uploaded, data)
	if (!uploaded.ClientID.IsEmpty() || uploaded.Finished != 0) && uploaded.NormalURL == "" && uploaded.HDURL == "" {
		replayEnv, replayErr := s.client.http.SessionPostMultipart(ctx, domain, path, payload, query, mpFile)
		if replayErr == nil && checkEnvelope(replayEnv, cmd) == nil {
			if replayData, err := responseData(replayEnv.Data); err == nil {
				var replayed model.UploadedPhoto
				if json.Unmarshal(replayData, &replayed) == nil {
					populateUploadedPhotoFields(&replayed, replayData)
					if replayed.NormalURL != "" || replayed.HDURL != "" || !replayed.PhotoID.IsEmpty() {
						if replayed.PhotoID.IsEmpty() {
							replayed.PhotoID = uploaded.PhotoID
						}
						if replayed.ClientID.IsEmpty() {
							replayed.ClientID = uploaded.ClientID
						}
						uploaded = replayed
						data = replayData
					}
				}
			}
		}
	}
	uploaded.Raw = append(json.RawMessage(nil), data...)
	return &uploaded, nil
}

func populateUploadedPhotoFields(u *model.UploadedPhoto, raw json.RawMessage) {
	if u == nil {
		return
	}
	if u.NormalURL == "" {
		u.NormalURL = fieldString(raw, "normalUrl", "org", "fileUrl", "url", "hd", "hdUrl")
	}
	if u.HDURL == "" {
		u.HDURL = fieldString(raw, "hdUrl", "hd", "org", "normalUrl", "fileUrl", "url")
	}
	if u.ThumbURL == "" {
		u.ThumbURL = fieldString(raw, "thumbUrl", "thumb", "normalUrl", "org", "hdUrl", "hd")
	}
	if u.OriURL == "" {
		u.OriURL = fieldString(raw, "oriUrl", "org", "normalUrl", "hdUrl", "hd")
	}
	if u.PhotoID.IsEmpty() && !u.ClientID.IsEmpty() {
		u.PhotoID = u.ClientID
	}
}

func (s *FileService) SendPhotoOriginal(ctx context.Context, req SendPhotoReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() {
		return nil, errors.New("zalo: target ID is required")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	normalURL := req.NormalURL
	if normalURL == "" {
		normalURL = req.OriURL
	}
	if normalURL == "" {
		normalURL = req.HDURL
	}
	hdURL := req.HDURL
	if hdURL == "" {
		hdURL = normalURL
	}
	oriURL := req.OriURL
	if oriURL == "" {
		oriURL = normalURL
	}
	rawURL := req.RawURL
	if rawURL == "" {
		rawURL = normalURL
	}
	thumbURL := req.ThumbURL
	if thumbURL == "" {
		thumbURL = normalURL
	}
	zsource := req.ZSource
	if zsource == 0 {
		zsource = -1
	}
	width := req.Width
	if width <= 0 {
		width = 200
	}
	height := req.Height
	if height <= 0 {
		height = 200
	}
	payload := map[string]any{
		"photoId":   parseCliMsgIDInt(req.PhotoID.String()),
		"clientId":  cidVal,
		"oriUrl":    oriURL,
		"normalUrl": normalURL,
		"hdUrl":     hdURL,
		"thumbUrl":  thumbURL,
		"rawUrl":    rawURL,
		"width":     width,
		"height":    height,
		"desc":      req.Caption,
		"ttl":       req.TTL,
		"zsource":   zsource,
		"imei":      imei,
		"language":  language,
	}
	if req.HDSize > 0 {
		payload["hdSize"] = req.HDSize
	}
	if req.FileSize > 0 {
		payload["fileSize"] = req.FileSize
	}
	if req.ThumbSize > 0 {
		payload["thumbSize"] = req.ThumbSize
	}
	path := "/api/message/photo_original/send"
	cmd := 11773
	if req.IsGroup {
		path = "/api/group/photo_original/send"
		cmd = 11826
		payload["grid"] = req.TargetID.StripGroupPrefix()
		if req.MentionInfo != "" {
			payload["mentionInfo"] = req.MentionInfo
		}
	} else {
		target := s.resolveTargetUID(req.TargetID).String()
		payload["toid"] = target
		payload["toId"] = target
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *FileService) SendPhoto(ctx context.Context, req SendPhotoReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() {
		return nil, errors.New("zalo: target ID is required")
	}
	if len(req.Content) == 0 {
		return s.SendPhotoOriginal(ctx, req)
	}
	if up, upErr := s.UploadPhoto(ctx, UploadChunkReq{
		TargetID: req.TargetID,
		IsGroup:  req.IsGroup,
		FileName: req.FileName,
		Content:  req.Content,
		ClientID: req.ClientID,
	}); upErr == nil && (up.NormalURL != "" || up.HDURL != "") {
		origReq := req
		origReq.PhotoID = up.PhotoID
		origReq.NormalURL = up.NormalURL
		origReq.HDURL = up.HDURL
		origReq.ThumbURL = up.ThumbURL
		origReq.OriURL = up.OriURL
		if origReq.FileSize <= 0 {
			origReq.FileSize = int64(len(req.Content))
		}
		return s.SendPhotoOriginal(ctx, origReq)
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	width := req.Width
	if width <= 0 {
		width = 200
	}
	height := req.Height
	if height <= 0 {
		height = 200
	}
	payload := map[string]any{
		"clientId": cidVal,
		"desc":     req.Caption,
		"width":    width,
		"height":   height,
		"ttl":      req.TTL,
	}
	path := "/api/message/photo"
	cmd := 11152
	if req.IsGroup {
		path = "/api/group/sendpt"
		cmd = 11164
		payload["grid"] = req.TargetID.StripGroupPrefix()
		payload["visibility"] = 0
		if req.MentionInfo != "" {
			payload["mentionInfo"] = req.MentionInfo
		}
	} else {
		payload["toid"] = s.resolveTargetUID(req.TargetID).String()
	}
	fileName := req.FileName
	if fileName == "" {
		fileName = "photo.png"
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, uploadTypeParam(req.IsGroup), httpclient.MultipartFile{
		FieldName: "fileContent",
		FileName:  fileName,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *FileService) SendPhotoURL(ctx context.Context, req SendPhotoURLReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() || req.URL == "" {
		return nil, errors.New("zalo: target ID and photo URL are required")
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	thumb := req.ThumbURL
	if thumb == "" {
		thumb = req.URL
	}
	width := req.Width
	if width <= 0 {
		width = 200
	}
	height := req.Height
	if height <= 0 {
		height = 200
	}
	payload := map[string]any{
		"clientId":   cidVal,
		"title":      req.Caption,
		"oriUrl":     req.URL,
		"thumbUrl":   thumb,
		"hdUrl":      req.URL,
		"width":      width,
		"height":     height,
		"properties": `{"color":-1,"size":-1,"type":1003,"subType":0,"ext":"{}"}`,
		"zsource":    -1,
		"ttl":        req.TTL,
	}
	path := "/api/message/photo_url"
	cmd := 11775
	if req.IsGroup {
		path = "/api/group/photo_url"
		cmd = 11830
		payload["grid"] = req.TargetID.StripGroupPrefix()
		payload["visibility"] = 0
	} else {
		payload["toId"] = s.resolveTargetUID(req.TargetID).String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *FileService) UploadThumb(ctx context.Context, fileName string, content []byte, clientID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if len(content) == 0 {
		return nil, errors.New("zalo: thumbnail content is required")
	}
	cidVal, _ := resolveClientID(clientID)
	payload := map[string]any{"clientId": cidVal, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, "/api/message/upthumb", payload, nil, httpclient.MultipartFile{
		FieldName: "fileContent",
		FileName:  fileName,
		Content:   content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11293); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) UploadAsyncChunk(ctx context.Context, req UploadChunkReq) (json.RawMessage, error) {
	return s.uploadChunks(ctx, req, "/api/message/asyncfile/upload", "/api/group/asyncfile/upload", 11776, 13000)
}

func (s *FileService) uploadChunks(ctx context.Context, req UploadChunkReq, dmPath string, groupPath string, dmCmd int, groupCmd int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() || len(req.Content) == 0 {
		return nil, errors.New("zalo: target ID and content are required")
	}
	const maxChunkSize = 2 * 1024 * 1024
	if req.TotalChunk <= 0 && req.ChunkID <= 0 && len(req.Content) > maxChunkSize {
		totalSize := req.TotalSize
		if totalSize <= 0 {
			totalSize = int64(len(req.Content))
		}
		totalChunk := (len(req.Content) + maxChunkSize - 1) / maxChunkSize
		_, cidStr := resolveClientID(req.ClientID)
		var lastData json.RawMessage
		for i := 0; i < totalChunk; i++ {
			start := i * maxChunkSize
			end := start + maxChunkSize
			if end > len(req.Content) {
				end = len(req.Content)
			}
			chunkReq := req
			chunkReq.Content = req.Content[start:end]
			chunkReq.ChunkID = i + 1
			chunkReq.TotalChunk = totalChunk
			chunkReq.TotalSize = totalSize
			chunkReq.ClientID = cidStr
			data, err := s.uploadSingleChunk(ctx, chunkReq, dmPath, groupPath, dmCmd, groupCmd)
			if err != nil {
				return nil, err
			}
			lastData = data
		}
		return lastData, nil
	}
	return s.uploadSingleChunk(ctx, req, dmPath, groupPath, dmCmd, groupCmd)
}

func (s *FileService) uploadSingleChunk(ctx context.Context, req UploadChunkReq, dmPath string, groupPath string, dmCmd int, groupCmd int) (json.RawMessage, error) {
	payload, path, cmd := s.buildChunkPayload(req, dmPath, groupPath, dmCmd, groupCmd)
	query := uploadTypeParam(req.IsGroup)
	mpFile := httpclient.MultipartFile{
		FieldName: "chunkContent",
		FileName:  req.FileName,
		Content:   req.Content,
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, query, mpFile)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	isLastChunk := req.TotalChunk <= 1 || req.ChunkID == req.TotalChunk
	if isLastChunk && fieldString(env.Data, "url", "fileUrl", "hdUrl", "normalUrl", "thumbUrl") == "" {
		fid := fieldString(env.Data, "fileId")
		for attempt := 0; attempt < 10; attempt++ {
			if fid != "" {
				if v, ok := s.client.asyncFiles.Load(fid); ok {
					if raw, ok := v.(json.RawMessage); ok && fieldString(raw, "url", "fileUrl", "hdUrl", "normalUrl", "thumbUrl") != "" {
						return raw, nil
					}
				}
			}
			if attempt > 0 {
				time.Sleep(400 * time.Millisecond)
			}
			if fid != "" {
				if v, ok := s.client.asyncFiles.Load(fid); ok {
					if raw, ok := v.(json.RawMessage); ok && fieldString(raw, "url", "fileUrl", "hdUrl", "normalUrl", "thumbUrl") != "" {
						return raw, nil
					}
				}
			}
			replayEnv, replayErr := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, query, mpFile)
			if replayErr == nil && checkEnvelope(replayEnv, cmd) == nil {
				if fieldString(replayEnv.Data, "url", "fileUrl", "hdUrl", "normalUrl", "thumbUrl") != "" {
					return replayEnv.Data, nil
				}
			}
		}
	}
	return env.Data, nil
}

func (s *FileService) SendAsyncFile(ctx context.Context, req SendFileReq) (*model.SendResult, error) {
	return s.sendFilePath(ctx, req, "/api/message/asyncfile/msg", "/api/group/asyncfile/msg", 11777, 13001)
}

func (s *FileService) SendFile(ctx context.Context, req SendFileReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if len(req.Content) > 0 {
		if req.TargetID.IsEmpty() {
			return nil, errors.New("zalo: target ID is required")
		}
		_, cidStr := resolveClientID(req.ClientID)
		payload := map[string]any{"clientId": cidStr}
		path := "/api/message/sharefile_full"
		cmd := 11146
		if req.IsGroup {
			path = "/api/group/sharefile_full"
			cmd = 11191
			payload["grid"] = req.TargetID.StripGroupPrefix()
		} else {
			payload["toid"] = s.resolveTargetUID(req.TargetID).String()
		}
		fileName := req.FileName
		if fileName == "" {
			fileName = "file.bin"
		}
		env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, uploadTypeParam(req.IsGroup), httpclient.MultipartFile{
			FieldName: "fileContent",
			FileName:  fileName,
			Content:   req.Content,
		})
		if err != nil {
			return nil, err
		}
		if err := checkEnvelope(env, cmd); err != nil {
			return nil, err
		}
		return decodeSendResult(env.Data, cidStr)
	}
	return s.sendFilePath(ctx, req, "/api/message/sharefile_full", "/api/group/sharefile_full", 11146, 11191)
}

func (s *FileService) ShareFile(ctx context.Context, req SendFileReq) (*model.SendResult, error) {
	return s.sendFilePath(ctx, req, "/api/message/sharefile", "/api/group/sharefile", 11145, 11190)
}

func (s *FileService) sendFilePath(ctx context.Context, req SendFileReq, dmPath string, groupPath string, dmCmd int, groupCmd int) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() || req.FileURL == "" {
		return nil, errors.New("zalo: target ID and file URL are required")
	}
	imei, _, _, _ := s.client.http.Identity()
	cidVal, cidStr := resolveClientID(req.ClientID)
	ext := req.Ext
	if ext == "" && req.FileName != "" {
		ext = strings.TrimPrefix(filepath.Ext(req.FileName), ".")
	}
	fType := req.FType
	if fType == 0 {
		fType = 1
	}
	fileIDVal := parseCliMsgIDInt(req.FileID)
	payload := map[string]any{
		"fileId":      fileIDVal,
		"fileUrl":     req.FileURL,
		"fileName":    req.FileName,
		"totalSize":   req.FileSize,
		"fileSize":    req.FileSize,
		"checksum":    req.Checksum,
		"checksumSha": "",
		"extension":   ext,
		"ext":         ext,
		"clientId":    cidVal,
		"fType":       fType,
		"subType":     req.SubType,
		"fileCount":   0,
		"fdata":       "[]",
		"zsource":     -1,
		"ttl":         req.TTL,
		"imei":        imei,
	}
	path := dmPath
	cmd := dmCmd
	if req.IsGroup {
		path = groupPath
		cmd = groupCmd
		payload["grid"] = req.TargetID.StripGroupPrefix()
	} else {
		payload["toid"] = s.resolveTargetUID(req.TargetID).String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *FileService) UploadVideo(ctx context.Context, req UploadChunkReq) (json.RawMessage, error) {
	return s.uploadChunks(ctx, req, "/api/message/video/file/upload", "/api/group/video/file/upload", 12058, 12061)
}

func (s *FileService) SendVideo(ctx context.Context, req SendVideoReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() {
		return nil, errors.New("zalo: target ID is required")
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	videoURL := req.VideoURL
	thumbURL := req.ThumbURL
	fileSize := req.FileSize
	if videoURL == "" && req.MsgInfo == "" && len(req.Content) > 0 {
		fileName := req.FileName
		if fileName == "" {
			fileName = "video.mp4"
		}
		upRaw, upErr := s.UploadVideo(ctx, UploadChunkReq{
			TargetID: req.TargetID,
			IsGroup:  req.IsGroup,
			FileName: fileName,
			Content:  req.Content,
		})
		if upErr != nil {
			return nil, upErr
		}
		videoURL = fieldString(upRaw, "fileUrl", "url", "normalUrl", "hdUrl")
		if fileSize <= 0 {
			fileSize = int64(len(req.Content))
		}
	}
	if thumbURL == "" && len(req.ThumbContent) > 0 {
		thumbName := req.ThumbFileName
		if thumbName == "" {
			thumbName = "thumb.jpg"
		}
		thumbRaw, thumbErr := s.UploadVideoThumb(ctx, req.TargetID, req.IsGroup, thumbName, req.ThumbContent, "")
		if thumbErr == nil {
			thumbURL = fieldString(thumbRaw, "hdUrl", "normalUrl", "thumbUrl", "url", "fileUrl")
		}
	}
	if videoURL == "" && req.MsgInfo == "" {
		return nil, errors.New("zalo: video content or video URL is required")
	}
	msgInfo := req.MsgInfo
	if msgInfo == "" {
		width := req.Width
		if width <= 0 {
			width = 540
		}
		height := req.Height
		if height <= 0 {
			height = 960
		}
		duration := req.Duration
		if duration <= 0 {
			duration = 1000
		}
		encoded, err := json.Marshal(map[string]any{
			"title":         req.Title,
			"videoUrl":      videoURL,
			"thumbUrl":      thumbURL,
			"duration":      duration,
			"width":         width,
			"height":        height,
			"fileSize":      fileSize,
			"properties":    `{"color":-1,"size":-1,"type":1003,"subType":0,"ext":"{}"}`,
			"videoRotation": req.VideoRotation,
		})
		if err != nil {
			return nil, err
		}
		msgInfo = string(encoded)
	}
	imei, _, _, _ := s.client.http.Identity()
	payload := map[string]any{
		"msgType":  5,
		"msgInfo":  msgInfo,
		"clientId": cidVal,
		"imei":     imei,
		"ttl":      req.TTL,
		"zsource":  -1,
	}
	path := "/api/message/forward"
	cmd := 11199
	if req.IsGroup {
		path = "/api/group/forward"
		cmd = 11818
		payload["grid"] = req.TargetID.StripGroupPrefix()
		payload["visibility"] = 0
	} else {
		payload["toId"] = s.resolveTargetUID(req.TargetID).String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *FileService) UploadVideoThumb(ctx context.Context, targetID model.ID, isGroup bool, fileName string, content []byte, clientID string) (json.RawMessage, error) {
	if fileName == "" {
		fileName = "thumb.jpg"
	}
	return s.uploadChunks(ctx, UploadChunkReq{
		TargetID: targetID,
		IsGroup:  isGroup,
		FileName: fileName,
		Content:  content,
		ClientID: clientID,
	}, "/api/message/video/thumb/upload", "/api/group/video/thumb/upload", 12059, 12062)
}

func (s *FileService) UploadVoice(ctx context.Context, req UploadChunkReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() || len(req.Content) == 0 {
		return nil, errors.New("zalo: target ID and content are required")
	}
	if req.FileType == "" {
		if strings.HasSuffix(strings.ToLower(req.FileName), ".amr") {
			req.FileType = "amr"
		} else {
			req.FileType = "aac"
		}
	}
	payload, path, cmd := s.buildChunkPayload(req, "/api/message/voice/upload", "/api/group/voice/upload", 12060, 12063)
	query := uploadTypeParam(req.IsGroup)
	mpFile := httpclient.MultipartFile{
		FieldName: "chunkContent",
		FileName:  req.FileName,
		Content:   req.Content,
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, query, mpFile)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	if fieldString(env.Data, "fileId") != "" && fieldString(env.Data, "url", "fileUrl", "aac", "amr") == "" {
		if replayEnv, replayErr := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, path, payload, query, mpFile); replayErr == nil && checkEnvelope(replayEnv, cmd) == nil {
			if fieldString(replayEnv.Data, "url", "fileUrl", "aac", "amr", "fileId") != "" {
				return replayEnv.Data, nil
			}
		}
	}
	return env.Data, nil
}

func (s *FileService) SendVoice(ctx context.Context, req SendVoiceReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	if req.TargetID.IsEmpty() {
		return nil, errors.New("zalo: target ID is required")
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	voiceURL := req.VoiceURL
	m4aURL := req.VoiceURL
	fileSize := req.FileSize
	if voiceURL == "" && req.MsgInfo == "" && len(req.Content) > 0 {
		fileName := req.FileName
		if fileName == "" {
			fileName = "voice.aac"
		}
		upRaw, upErr := s.UploadVoice(ctx, UploadChunkReq{
			TargetID: req.TargetID,
			IsGroup:  req.IsGroup,
			FileName: fileName,
			Content:  req.Content,
			ClientID: req.ClientID,
		})
		if upErr != nil {
			return nil, upErr
		}
		voiceURL = fieldString(upRaw, "url", "amr", "aac", "fileUrl")
		m4aURL = fieldString(upRaw, "aac", "url", "amr", "fileUrl")
		if fileSize <= 0 {
			fileSize = int64(len(req.Content))
		}
	}
	if voiceURL != "" || req.MsgInfo != "" {
		msgInfo := req.MsgInfo
		if msgInfo == "" {
			if m4aURL == "" {
				m4aURL = voiceURL
			}
			encoded, err := json.Marshal(map[string]any{
				"voiceUrl": voiceURL,
				"m4aUrl":   m4aURL,
				"fileSize": fileSize,
			})
			if err != nil {
				return nil, err
			}
			msgInfo = string(encoded)
		}
		imei, _, _, _ := s.client.http.Identity()
		payload := map[string]any{
			"msgType":  3,
			"msgInfo":  msgInfo,
			"clientId": cidVal,
			"imei":     imei,
			"ttl":      req.TTL,
			"zsource":  -1,
		}
		path := "/api/message/forward"
		cmd := 11199
		if req.IsGroup {
			path = "/api/group/forward"
			cmd = 11818
			payload["grid"] = req.TargetID.StripGroupPrefix()
			payload["visibility"] = 0
		} else {
			payload["toId"] = s.resolveTargetUID(req.TargetID).String()
		}
		env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, path, cmd, payload, nil)
		if err != nil {
			return nil, err
		}
		if err := checkEnvelope(env, cmd); err != nil {
			return nil, err
		}
		return decodeSendResult(env.Data, cidStr)
	}
	return nil, errors.New("zalo: voice content or voice URL is required")
}

func (s *FileService) ListMediaStore(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreListPayload(req)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainMediaStore, "/api/mediastore/list", 11841, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11841); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) PreviewMediaStore(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreListPayload(req)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainMediaStore, "/api/mediastore/preview", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11843); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) RemoveMediaStore(ctx context.Context, req MediaStoreRemoveReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreRemovePayload(req)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainMediaStore, "/api/mediastore/remove", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11842); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) ListOneOneMedia(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreListPayload(req)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainMediaStoreSendMe, "/api/media/oneone/list", 12220, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12220); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) PreviewOneOneMedia(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreListPayload(req)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainMediaStoreSendMe, "/api/media/oneone/preview", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12221); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FileService) RemoveOneOneMedia(ctx context.Context, req MediaStoreRemoveReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: file service is unavailable")
	}
	payload := s.buildMediaStoreRemovePayload(req)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainMediaStoreSendMe, "/api/media/oneone/remove", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12222); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func FileMD5Checksum(content []byte) string {
	sum := md5.Sum(content)
	return hex.EncodeToString(sum[:])
}

func (s *FileService) buildChunkPayload(req UploadChunkReq, dmPath string, groupPath string, dmCmd int, groupCmd int) (map[string]any, string, int) {
	chunkID := req.ChunkID
	if chunkID <= 0 {
		chunkID = 1
	}
	totalChunk := req.TotalChunk
	if totalChunk <= 0 {
		totalChunk = 1
	}
	totalSize := req.TotalSize
	if totalSize <= 0 {
		totalSize = int64(len(req.Content))
	}
	cidVal, _ := resolveClientID(req.ClientID)
	fileName := req.FileName
	if fileName == "" {
		fileName = "upload.bin"
	}
	payload := map[string]any{
		"totalChunk": totalChunk,
		"fileName":   fileName,
		"clientId":   cidVal,
		"totalSize":  totalSize,
		"imei":       identityIMEI(s.client),
		"chunkId":    chunkID,
		"isE2EE":     0,
	}
	if req.FeatureID > 0 {
		payload["featureId"] = req.FeatureID
	}
	if req.FileType != "" {
		payload["fileType"] = req.FileType
	}
	if req.IsGroup {
		payload["grid"] = req.TargetID.StripGroupPrefix()
		return payload, groupPath, groupCmd
	}
	payload["toid"] = s.resolveTargetUID(req.TargetID).String()
	return payload, dmPath, dmCmd
}

func (s *FileService) buildMediaStoreListPayload(req MediaStoreListReq) map[string]any {
	limit := req.Limit
	if limit <= 0 {
		limit = 30
	}
	payload := map[string]any{
		"type":      req.Type,
		"limit":     limit,
		"startTime": req.StartTime,
		"endTime":   req.EndTime,
		"lastMsgId": req.LastMsgID,
		"imei":      identityIMEI(s.client),
	}
	if req.IsGroup {
		payload["grid"] = req.TargetID.StripGroupPrefix()
		payload["group_id"] = req.TargetID.StripGroupPrefix()
	} else {
		payload["toid"] = req.TargetID
	}
	return payload
}

func (s *FileService) buildMediaStoreRemovePayload(req MediaStoreRemoveReq) map[string]any {
	payload := map[string]any{
		"msgIds": model.StringsFromIDs(req.MsgIDs),
		"imei":   identityIMEI(s.client),
	}
	if req.IsGroup {
		payload["grid"] = req.TargetID.StripGroupPrefix()
		payload["group_id"] = req.TargetID.StripGroupPrefix()
	} else {
		payload["toid"] = req.TargetID
	}
	return payload
}
