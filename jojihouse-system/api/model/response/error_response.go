package response

// エラー時のレスポンス(APIドキュメント用)
type Error struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}
