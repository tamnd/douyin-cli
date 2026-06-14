package douyin

// The clean records. Each is a flat struct whose json tags set the wire shape
// and the default column order, and whose url field feeds `-o url`.
//
// The kit tags make a record addressable when a host such as ant drives the
// package: kit:"id" is the key a resource URI and the --db record store use,
// and kit:"body" is the long text `ant cat` prints. A table:",truncate" tag only
// shortens the on-screen table on a terminal; json, csv, and tsv carry the full
// value.

// Topic is one hot-search billboard entry, ranked 1-based.
type Topic struct {
	Rank     int    `json:"rank"`
	Word     string `json:"word" kit:"id" table:"word,truncate"`
	HotValue int64  `json:"hot_value"`
	Label    string `json:"label"`
	Tab      string `json:"tab"`
	URL      string `json:"url"`
}

// Video is a single aweme with its author, music, and counters.
type Video struct {
	ID           string `json:"id" kit:"id"`
	Desc         string `json:"desc" kit:"body" table:"desc,truncate"`
	CreateTime   int64  `json:"create_time"`
	Author       string `json:"author"`
	AuthorSecUID string `json:"author_sec_uid"`
	AuthorNick   string `json:"author_nick"`
	MusicID      string `json:"music_id"`
	MusicTitle   string `json:"music_title" table:"music_title,truncate"`
	MusicAuthor  string `json:"music_author"`
	Duration     int64  `json:"duration"`
	Cover        string `json:"cover"`
	PlayAddr     string `json:"play_addr"`
	Width        int64  `json:"width"`
	Height       int64  `json:"height"`
	DiggCount    int64  `json:"digg_count"`
	ShareCount   int64  `json:"share_count"`
	CommentCount int64  `json:"comment_count"`
	PlayCount    int64  `json:"play_count"`
	CollectCount int64  `json:"collect_count"`
	URL          string `json:"url"`
}

// User is a public profile, addressed by its sec_uid.
type User struct {
	SecUID         string `json:"sec_uid" kit:"id"`
	UID            string `json:"uid"`
	Nickname       string `json:"nickname"`
	UniqueID       string `json:"unique_id"`
	Signature      string `json:"signature" kit:"body" table:"signature,truncate"`
	Verified       bool   `json:"verified"`
	Private        bool   `json:"private"`
	Region         string `json:"region"`
	FollowerCount  int64  `json:"follower_count"`
	FollowingCount int64  `json:"following_count"`
	TotalFavorited int64  `json:"total_favorited"`
	AwemeCount     int64  `json:"aweme_count"`
	FavoritingNum  int64  `json:"favoriting_count"`
	Avatar         string `json:"avatar"`
	URL            string `json:"url"`
}

// Comment is one comment under a video, with its parent id for replies.
type Comment struct {
	ID         string `json:"id" kit:"id"`
	VideoID    string `json:"video_id"`
	Text       string `json:"text" kit:"body" table:"text,truncate"`
	Author     string `json:"author"`
	AuthorID   string `json:"author_id"`
	AuthorNick string `json:"author_nick"`
	CreateTime int64  `json:"create_time"`
	LikeCount  int64  `json:"like_count"`
	ReplyCount int64  `json:"reply_count"`
	ParentID   string `json:"parent_id"`
	URL        string `json:"url"`
}

// SearchHit is a thin, normalized search result row.
type SearchHit struct {
	Type   string `json:"type"`
	ID     string `json:"id" kit:"id"`
	Title  string `json:"title" table:"title,truncate"`
	Author string `json:"author"`
	URL    string `json:"url"`
}
