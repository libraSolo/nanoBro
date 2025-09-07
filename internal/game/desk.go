package game

import (
	"github.com/lonng/nano"
	"github.com/lonng/nanoserver/pkg/constant"
	"github.com/pborman/uuid"
)

type Desk struct {
	deskID  string
	state   constant.DeskStatus // 状态
	group   *nano.Group         // 组播通道
	players []*Player
}

func NewDesk() *Desk {
	id := uuid.New()
	return &Desk{
		deskID:  id,
		state:   constant.DeskStatusCreate,
		group:   nano.NewGroup(id),
		players: make([]*Player, 0),
	}
}
