package game

import "github.com/lonng/nano/session"

const (
	kCurPlayer = "player"
)

type Player struct {
	uid  int64  // 用户ID
	head string // 头像地址
	name string // 玩家名字

	// 玩家数据
	session *session.Session
	desk    *Desk //当前桌
}

func NewPlayer(s *session.Session, uid int64, name, head string) *Player {
	player := Player{
		uid:  uid,
		head: head,
		name: name,
	}
	player.bindSession(s)
	return &player
}

func (p *Player) bindSession(s *session.Session) {
	p.session = s
	p.session.Set(kCurPlayer, p)
}

func (p *Player) removeSession() {
	p.session.Remove(kCurPlayer)
	p.session = nil
}
