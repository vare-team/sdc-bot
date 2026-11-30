package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sdc/store"
	"sdc/utils"
)

const (
	vkAPI        = "https://api.vk.com/method/wall.post"
	vkAPIVersion = "5.131"
	vkMaxRunes   = 16000
	tgMaxRunes   = 4096
)

// Channel posts one guild announcement.
type Channel interface {
	Name() string
	Send(ctx context.Context, item store.PublishCandidate, message string) error
}

type VK struct {
	Token   string
	OwnerID string
	Client  *http.Client
}

func (v VK) Name() string { return "VK" }

func (v VK) Send(ctx context.Context, item store.PublishCandidate, _ string) error {
	message := ClipMessage(item.Name, item.Description, item.ID, item.LegacyTags, vkMaxRunes)
	link := "https://server-discord.com/" + item.ID
	// VK rejects a link attachment when the page has no preview photo
	// (error 100, link_photo_sizing_rule). The URL is already in the text.
	postID, err := v.wallPost(ctx, message, link)
	if isVKLinkPhotoError(err) {
		utils.Log("Publish: VK link preview skipped for %s: %v", item.ID, err)
		postID, err = v.wallPost(ctx, message, "")
	}
	if err != nil {
		return err
	}
	utils.Log("Publish: VK post about %s (%s), id %d", item.Name, item.ID, postID)
	return nil
}

func (v VK) wallPost(ctx context.Context, message, attachment string) (int64, error) {
	form := url.Values{}
	form.Set("owner_id", v.OwnerID)
	form.Set("from_group", "1")
	form.Set("message", message)
	if attachment != "" {
		form.Set("attachments", attachment)
	}
	form.Set("access_token", v.Token)
	form.Set("v", vkAPIVersion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, vkAPI, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("status %d", resp.StatusCode)
	}
	return parseVKPostID(body)
}

func isVKLinkPhotoError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "link_photo_sizing_rule")
}

func parseVKPostID(body []byte) (int64, error) {
	var parsed struct {
		Response struct {
			PostID int64 `json:"post_id"`
		} `json:"response"`
		Error *struct {
			Code int    `json:"error_code"`
			Msg  string `json:"error_msg"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, fmt.Errorf("vk response: %w", err)
	}
	if parsed.Error != nil {
		return 0, fmt.Errorf("vk %d: %s", parsed.Error.Code, parsed.Error.Msg)
	}
	if parsed.Response.PostID == 0 {
		return 0, fmt.Errorf("vk response has no post_id")
	}
	return parsed.Response.PostID, nil
}

type Telegram struct {
	Token  string
	ChatID string
	Client *http.Client
}

func (t Telegram) Name() string { return "Telegram" }

func (t Telegram) Send(ctx context.Context, item store.PublishCandidate, _ string) error {
	payload, err := json.Marshal(map[string]string{
		"chat_id": t.ChatID,
		"text":    ClipMessage(item.Name, item.Description, item.ID, item.LegacyTags, tgMaxRunes),
	})
	if err != nil {
		return err
	}
	endpoint := "https://api.telegram.org/bot" + t.Token + "/sendMessage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(payload)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if err := parseTelegramOK(body, resp.StatusCode); err != nil {
		return err
	}
	utils.Log("Publish: Telegram post about %s (%s) sent", item.Name, item.ID)
	return nil
}

func parseTelegramOK(body []byte, status int) error {
	var parsed struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		if status >= 300 {
			return fmt.Errorf("status %d", status)
		}
		return fmt.Errorf("telegram response: %w", err)
	}
	if !parsed.OK {
		if parsed.Description == "" {
			return fmt.Errorf("status %d", status)
		}
		return fmt.Errorf("%s", parsed.Description)
	}
	return nil
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second}
}
