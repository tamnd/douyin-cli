package douyin

// videoURL builds the canonical url for a video given its aweme id.
func videoURL(id string) string {
	return Host + "/video/" + id
}

// userURL builds the canonical url for a profile given its sec_uid.
func userURL(secUID string) string {
	return Host + "/user/" + secUID
}
