package protocol

type LoginToGameServerRequest struct {
	Uid  int64  `json:"uid"`
	Name string `json:"name"`
}

type LoginToGameServerResponse struct {
	Uid  int64  `json:"uid"`
	Name string `json:"name"`
}
