package douyin

// wireResponse is the top-level JSON envelope from iesdouyin.
type wireResponse struct {
	StatusCode int        `json:"status_code"`
	ActiveTime string     `json:"active_time"`
	WordList   []wireWord `json:"word_list"`
}

type wireWord struct {
	Word     string `json:"word"`
	HotValue int64  `json:"hot_value"`
	Label    int    `json:"label"`
}

// Topic is one Douyin hot-search entry as returned to callers.
type Topic struct {
	Rank     int    `json:"rank"`
	Word     string `json:"word"`
	HotValue int64  `json:"hot_value"`
	Label    string `json:"label"`
}
