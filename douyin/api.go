package douyin

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
)

// commonParams is the device and browser block every signed Douyin web call
// carries. The web client appends these to every /aweme/v1/web/* request before
// signing.
func commonParams() url.Values {
	v := url.Values{}
	v.Set("device_platform", "webapp")
	v.Set("aid", "6383")
	v.Set("channel", "channel_pc_web")
	v.Set("pc_client_type", "1")
	v.Set("version_code", "290100")
	v.Set("version_name", "29.1.0")
	v.Set("cookie_enabled", "true")
	v.Set("screen_width", "1920")
	v.Set("screen_height", "1080")
	v.Set("browser_language", "zh-CN")
	v.Set("browser_platform", "MacIntel")
	v.Set("browser_name", "Chrome")
	v.Set("browser_version", "124.0.0.0")
	v.Set("browser_online", "true")
	v.Set("engine_name", "Blink")
	v.Set("engine_version", "124.0.0.0")
	v.Set("os_name", "Mac OS")
	v.Set("os_version", "10.15.7")
	v.Set("platform", "PC")
	v.Set("downlink", "10")
	v.Set("effective_type", "4g")
	v.Set("round_trip_time", "50")
	return v
}

// Hot fetches the realtime word billboard. It is open and needs no signing.
func (c *Client) Hot(ctx context.Context, limit int) ([]Topic, error) {
	body, err := c.GetHot(ctx, "/web/api/v2/hotsearch/billboard/word/", "")
	if err != nil {
		return nil, err
	}
	var res rawHotWord
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	out := make([]Topic, 0, len(res.WordList))
	for i, w := range res.WordList {
		out = append(out, Topic{
			Rank:     i + 1,
			Word:     w.Word,
			HotValue: int64(w.HotValue),
			Label:    strconv.FormatInt(int64(w.Label), 10),
			Tab:      "realtime",
			URL:      Host + "/search/" + url.PathEscape(w.Word),
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// HotVideo fetches the trending-video billboard. It is open and needs no
// signing. The entries are awemes, which collapse to thin Topic rows.
func (c *Client) HotVideo(ctx context.Context, limit int) ([]Topic, error) {
	body, err := c.GetHot(ctx, "/web/api/v2/hotsearch/aweme/", "")
	if err != nil {
		return nil, err
	}
	var res rawHotAweme
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	out := make([]Topic, 0, len(res.AwemeList))
	for i, it := range res.AwemeList {
		out = append(out, Topic{
			Rank:     i + 1,
			Word:     it.Desc,
			HotValue: int64(it.Statistics.DiggCount),
			Label:    "video",
			Tab:      "video",
			URL:      videoURL(it.AwemeID),
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// HotMusic fetches the trending-music billboard. It is open and needs no
// signing.
func (c *Client) HotMusic(ctx context.Context, limit int) ([]Topic, error) {
	body, err := c.GetHot(ctx, "/web/api/v2/hotsearch/music/", "")
	if err != nil {
		return nil, err
	}
	var res rawHotMusic
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	out := make([]Topic, 0, len(res.MusicList))
	for i, m := range res.MusicList {
		hot := m.HotValue
		title := m.MusicInfo.Title
		out = append(out, Topic{
			Rank:     i + 1,
			Word:     title,
			HotValue: int64(hot),
			Label:    "music",
			Tab:      "music",
			URL:      Host,
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// HotStar fetches the star billboard. It is open and needs no signing.
func (c *Client) HotStar(ctx context.Context, limit int) ([]Topic, error) {
	body, err := c.GetHot(ctx, "/web/api/v2/hotsearch/star/", "")
	if err != nil {
		return nil, err
	}
	var res rawHotStar
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	out := make([]Topic, 0, len(res.StarList))
	for i, s := range res.StarList {
		hot := s.HotValue
		if hot == 0 {
			hot = s.StarInfo.HotValue
		}
		url := Host
		if s.StarInfo.SecUID != "" {
			url = userURL(s.StarInfo.SecUID)
		}
		out = append(out, Topic{
			Rank:     i + 1,
			Word:     s.StarInfo.Nickname,
			HotValue: int64(hot),
			Label:    "star",
			Tab:      "star",
			URL:      url,
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// VideoByID fetches one aweme detail record through the signed web API.
func (c *Client) VideoByID(ctx context.Context, id string) (Video, error) {
	v := commonParams()
	v.Set("aweme_id", id)
	body, err := c.GetAPI(ctx, "/aweme/v1/web/aweme/detail/", v.Encode())
	if err != nil {
		return Video{}, err
	}
	var res rawAwemeDetail
	if err := json.Unmarshal(body, &res); err != nil {
		return Video{}, err
	}
	if res.AwemeDetail.AwemeID == "" {
		return Video{}, ErrNotFound
	}
	return videoFrom(res.AwemeDetail), nil
}

// UserBySecUID fetches one profile record through the signed web API.
func (c *Client) UserBySecUID(ctx context.Context, secUID string) (User, error) {
	v := commonParams()
	v.Set("sec_user_id", secUID)
	body, err := c.GetAPI(ctx, "/aweme/v1/web/user/profile/other/", v.Encode())
	if err != nil {
		return User{}, err
	}
	var res rawUserProfile
	if err := json.Unmarshal(body, &res); err != nil {
		return User{}, err
	}
	if res.User.SecUID == "" && res.User.UID == "" {
		return User{}, ErrNotFound
	}
	return userFrom(res.User), nil
}

// Posts pages a user's videos through aweme/post. It returns up to limit videos
// (0 means one page).
func (c *Client) Posts(ctx context.Context, secUID string, limit int, cursor string) ([]Video, error) {
	var out []Video
	cur := cursor
	if cur == "" {
		cur = "0"
	}
	for {
		v := commonParams()
		v.Set("sec_user_id", secUID)
		v.Set("max_cursor", cur)
		v.Set("count", "20")
		body, err := c.GetAPI(ctx, "/aweme/v1/web/aweme/post/", v.Encode())
		if err != nil {
			return out, err
		}
		var list rawPostList
		if err := json.Unmarshal(body, &list); err != nil {
			return out, err
		}
		for _, it := range list.AwemeList {
			out = append(out, videoFrom(it))
			if limit > 0 && len(out) >= limit {
				return out[:limit], nil
			}
		}
		if list.HasMore == 0 || len(list.AwemeList) == 0 {
			break
		}
		cur = strconv.FormatInt(int64(list.MaxCursor), 10)
	}
	return out, nil
}

// Comments pages the comment list under a video.
func (c *Client) Comments(ctx context.Context, videoID string, limit int) ([]Comment, error) {
	var out []Comment
	cur := int64(0)
	for {
		v := commonParams()
		v.Set("aweme_id", videoID)
		v.Set("cursor", strconv.FormatInt(cur, 10))
		v.Set("count", "20")
		body, err := c.GetAPI(ctx, "/aweme/v1/web/comment/list/", v.Encode())
		if err != nil {
			return out, err
		}
		var list rawCommentList
		if err := json.Unmarshal(body, &list); err != nil {
			return out, err
		}
		for _, rc := range list.Comments {
			out = append(out, commentFrom(rc))
			if limit > 0 && len(out) >= limit {
				return out[:limit], nil
			}
		}
		if list.HasMore == 0 || len(list.Comments) == 0 {
			break
		}
		cur = int64(list.Cursor)
	}
	return out, nil
}

// Search runs a general search and returns thin, normalized hits.
func (c *Client) Search(ctx context.Context, keyword string, limit int) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}
	v := commonParams()
	v.Set("keyword", keyword)
	v.Set("search_channel", "aweme_general")
	v.Set("search_source", "normal_search")
	v.Set("query_correct_type", "1")
	v.Set("offset", "0")
	v.Set("count", strconv.Itoa(limit))
	body, err := c.GetAPI(ctx, "/aweme/v1/web/general/search/single/", v.Encode())
	if err != nil {
		return nil, err
	}
	var res rawSearch
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	out := make([]SearchHit, 0, len(res.Data))
	for _, d := range res.Data {
		switch {
		case d.AwemeInfo.AwemeID != "":
			it := d.AwemeInfo
			out = append(out, SearchHit{
				Type:   "video",
				ID:     it.AwemeID,
				Title:  it.Desc,
				Author: it.Author.Nickname,
				URL:    videoURL(it.AwemeID),
			})
		case len(d.UserList) > 0 && d.UserList[0].UserInfo.SecUID != "":
			u := d.UserList[0].UserInfo
			out = append(out, SearchHit{
				Type:   "user",
				ID:     u.SecUID,
				Title:  u.Nickname,
				Author: u.UniqueID,
				URL:    userURL(u.SecUID),
			})
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
