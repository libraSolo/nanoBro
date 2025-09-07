package protocol

// MatchRequest 匹配请求
type MatchRequest struct {
	PlayerID int64  `json:"player_id"`
	Name     string `json:"name"`
	Rating   int    `json:"rating"` // 玩家评分，用于匹配算法
}

// MatchResponse 匹配响应
type MatchResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Status  string `json:"status"` // matching:匹配中, matched:已匹配
}

// RoomCreatedNotify 房间创建通知
type RoomCreatedNotify struct {
	RoomID   string       `json:"room_id"`
	RoomName string       `json:"room_name"`
	Players  []PlayerInfo `json:"players"`
	TableID  string       `json:"table_id"`
}

// PlayerInfo 玩家信息
type PlayerInfo struct {
	PlayerID int64  `json:"player_id"`
	Name     string `json:"name"`
	Rating   int    `json:"rating"`
}

// JoinTableRequest 加入桌子请求
type JoinTableRequest struct {
	RoomID   string `json:"room_id"`
	PlayerID int64  `json:"player_id"`
}

// JoinTableResponse 加入桌子响应
type JoinTableResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
