package douyin

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// flexInt decodes a counter Douyin sends sometimes as a JSON number and
// sometimes as a quoted string. Both shapes land here as int64.
type flexInt int64

func (f *flexInt) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		*f = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s == "" {
			*f = 0
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			*f = 0
			return nil
		}
		*f = flexInt(n)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	v, err := n.Int64()
	if err != nil {
		*f = 0
		return nil
	}
	*f = flexInt(v)
	return nil
}

// The raw wire shapes. They mirror the parts of the Douyin JSON the tool reads
// and ignore the rest.

// --- hot billboard (open, no signing) ---

type rawHotWord struct {
	StatusCode flexInt `json:"status_code"`
	WordList   []struct {
		Word     string  `json:"word"`
		HotValue flexInt `json:"hot_value"`
		Label    flexInt `json:"label"`
	} `json:"word_list"`
	ActiveTime string `json:"active_time"`
}

type rawHotAweme struct {
	StatusCode flexInt   `json:"status_code"`
	AwemeList  []rawItem `json:"aweme_list"`
}

type rawHotMusic struct {
	StatusCode flexInt `json:"status_code"`
	MusicList  []struct {
		MusicInfo rawMusic `json:"music_info"`
		HotValue  flexInt  `json:"hot_value"`
	} `json:"music_list"`
}

type rawHotStar struct {
	StatusCode flexInt `json:"status_code"`
	StarList   []struct {
		StarInfo struct {
			Nickname string  `json:"nickname"`
			SecUID   string  `json:"sec_uid"`
			HotValue flexInt `json:"hot_value"`
		} `json:"star_info"`
		HotValue flexInt `json:"hot_value"`
	} `json:"star_list"`
}

// --- signed web API ---

type rawAuthor struct {
	UID            string  `json:"uid"`
	SecUID         string  `json:"sec_uid"`
	Nickname       string  `json:"nickname"`
	UniqueID       string  `json:"unique_id"`
	Signature      string  `json:"signature"`
	CustomVerify   string  `json:"custom_verify"`
	EnterpriseFlag flexInt `json:"enterprise_verify_reason_flag"`
	Verify         flexInt `json:"verification_type"`
	Secret         flexInt `json:"secret"`
	Region         string  `json:"region"`
	FollowerCount  flexInt `json:"follower_count"`
	FollowingCount flexInt `json:"following_count"`
	TotalFavorited flexInt `json:"total_favorited"`
	AwemeCount     flexInt `json:"aweme_count"`
	FavoritingNum  flexInt `json:"favoriting_count"`
	Avatar         struct {
		URLList []string `json:"url_list"`
	} `json:"avatar_larger"`
	AvatarThumb struct {
		URLList []string `json:"url_list"`
	} `json:"avatar_thumb"`
}

type rawMusic struct {
	ID       flexInt `json:"id"`
	IDStr    string  `json:"id_str"`
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	Duration flexInt `json:"duration"`
	PlayURL  struct {
		URI     string   `json:"uri"`
		URLList []string `json:"url_list"`
	} `json:"play_url"`
}

type rawStats struct {
	DiggCount    flexInt `json:"digg_count"`
	ShareCount   flexInt `json:"share_count"`
	CommentCount flexInt `json:"comment_count"`
	PlayCount    flexInt `json:"play_count"`
	CollectCount flexInt `json:"collect_count"`
}

type rawVideoMedia struct {
	Duration flexInt `json:"duration"`
	Width    flexInt `json:"width"`
	Height   flexInt `json:"height"`
	Cover    struct {
		URLList []string `json:"url_list"`
	} `json:"cover"`
	PlayAddr struct {
		URLList []string `json:"url_list"`
	} `json:"play_addr"`
}

type rawItem struct {
	AwemeID    string        `json:"aweme_id"`
	Desc       string        `json:"desc"`
	CreateTime flexInt       `json:"create_time"`
	Author     rawAuthor     `json:"author"`
	Music      rawMusic      `json:"music"`
	Video      rawVideoMedia `json:"video"`
	Duration   flexInt       `json:"duration"`
	Statistics rawStats      `json:"statistics"`
}

type rawAwemeDetail struct {
	StatusCode  flexInt `json:"status_code"`
	AwemeDetail rawItem `json:"aweme_detail"`
}

type rawUserProfile struct {
	StatusCode flexInt   `json:"status_code"`
	User       rawAuthor `json:"user"`
}

type rawPostList struct {
	StatusCode flexInt   `json:"status_code"`
	AwemeList  []rawItem `json:"aweme_list"`
	MaxCursor  flexInt   `json:"max_cursor"`
	HasMore    flexInt   `json:"has_more"`
}

type rawComment struct {
	CID        string  `json:"cid"`
	AwemeID    string  `json:"aweme_id"`
	Text       string  `json:"text"`
	CreateTime flexInt `json:"create_time"`
	DiggCount  flexInt `json:"digg_count"`
	ReplyTotal flexInt `json:"reply_comment_total"`
	ReplyID    string  `json:"reply_id"`
	User       struct {
		UID      string `json:"uid"`
		SecUID   string `json:"sec_uid"`
		Nickname string `json:"nickname"`
		UniqueID string `json:"unique_id"`
	} `json:"user"`
}

type rawCommentList struct {
	StatusCode flexInt      `json:"status_code"`
	Comments   []rawComment `json:"comments"`
	Cursor     flexInt      `json:"cursor"`
	HasMore    flexInt      `json:"has_more"`
	Total      flexInt      `json:"total"`
}

type rawSearch struct {
	StatusCode flexInt `json:"status_code"`
	Data       []struct {
		Type      flexInt `json:"type"`
		AwemeInfo rawItem `json:"aweme_info"`
		UserList  []struct {
			UserInfo rawAuthor `json:"user_info"`
		} `json:"user_list"`
	} `json:"data"`
	Cursor  flexInt `json:"cursor"`
	HasMore flexInt `json:"has_more"`
}

// Mappers from raw wire structs to the clean records. They centralize the
// counter fallbacks and the url building so every path agrees.

func first(s []string) string {
	if len(s) > 0 {
		return s[0]
	}
	return ""
}

func authorVerified(a rawAuthor) bool {
	return a.CustomVerify != "" || a.EnterpriseFlag != 0 || a.Verify != 0
}

func userFrom(a rawAuthor) User {
	avatar := first(a.Avatar.URLList)
	if avatar == "" {
		avatar = first(a.AvatarThumb.URLList)
	}
	return User{
		SecUID:         a.SecUID,
		UID:            a.UID,
		Nickname:       a.Nickname,
		UniqueID:       a.UniqueID,
		Signature:      a.Signature,
		Verified:       authorVerified(a),
		Private:        a.Secret != 0,
		Region:         a.Region,
		FollowerCount:  int64(a.FollowerCount),
		FollowingCount: int64(a.FollowingCount),
		TotalFavorited: int64(a.TotalFavorited),
		AwemeCount:     int64(a.AwemeCount),
		FavoritingNum:  int64(a.FavoritingNum),
		Avatar:         avatar,
		URL:            userURL(a.SecUID),
	}
}

func musicID(m rawMusic) string {
	if m.IDStr != "" {
		return m.IDStr
	}
	if m.ID != 0 {
		return strconv.FormatInt(int64(m.ID), 10)
	}
	return ""
}

func videoFrom(it rawItem) Video {
	duration := it.Video.Duration
	if duration == 0 {
		duration = it.Duration
	}
	return Video{
		ID:           it.AwemeID,
		Desc:         it.Desc,
		CreateTime:   int64(it.CreateTime),
		Author:       it.Author.UniqueID,
		AuthorSecUID: it.Author.SecUID,
		AuthorNick:   it.Author.Nickname,
		MusicID:      musicID(it.Music),
		MusicTitle:   it.Music.Title,
		MusicAuthor:  it.Music.Author,
		Duration:     int64(duration),
		Cover:        first(it.Video.Cover.URLList),
		PlayAddr:     first(it.Video.PlayAddr.URLList),
		Width:        int64(it.Video.Width),
		Height:       int64(it.Video.Height),
		DiggCount:    int64(it.Statistics.DiggCount),
		ShareCount:   int64(it.Statistics.ShareCount),
		CommentCount: int64(it.Statistics.CommentCount),
		PlayCount:    int64(it.Statistics.PlayCount),
		CollectCount: int64(it.Statistics.CollectCount),
		URL:          videoURL(it.AwemeID),
	}
}

func commentFrom(c rawComment) Comment {
	return Comment{
		ID:         c.CID,
		VideoID:    c.AwemeID,
		Text:       c.Text,
		Author:     c.User.UniqueID,
		AuthorID:   c.User.UID,
		AuthorNick: c.User.Nickname,
		CreateTime: int64(c.CreateTime),
		LikeCount:  int64(c.DiggCount),
		ReplyCount: int64(c.ReplyTotal),
		ParentID:   "",
		URL:        videoURL(c.AwemeID),
	}
}
