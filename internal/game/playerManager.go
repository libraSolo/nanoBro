package game

import (
	"bro/protocol"

	"github.com/lonng/nano"
	"github.com/lonng/nano/component"
	"github.com/lonng/nano/session"
	log "github.com/sirupsen/logrus"
)

var playerManager = NewManager()

type Manager struct {
	component.Base
	group   *nano.Group       // 广播channel
	players map[int64]*Player // 所有的玩家
}

func NewManager() *Manager {
	return &Manager{
		group:   nano.NewGroup("_SYSTEM_MESSAGE_BROADCAST"),
		players: make(map[int64]*Player),
	}
}

func (m *Manager) AfterInit() {
	session.Lifetime.OnClosed(func(s *session.Session) {
		player, err := playerWithSession(s)

		if err != nil {
			log.Errorf("session close %s", err)
			return
		}
		log.Infof("玩家ID：%d 离开游戏", player.uid)
		m.group.Leave(s)
		m.offline(player.uid)

	})
}

// 登录
func (m *Manager) Login(s *session.Session, req *protocol.LoginToGameServerRequest) error {
	uid := req.Uid
	s.Bind(uid)

	log.Infof("玩家: %d登录: %+v", uid, req)
	if player, ok := m.players[uid]; !ok {
		log.Infof("玩家: %d不在线，创建新的玩家", uid)
		player = NewPlayer(s, uid, req.Name, "")
		m.setPlayer(uid, player)
	} else {
		log.Infof("玩家: %d已经在线", uid)

		if prevSession := player.session; prevSession != nil && prevSession != s {
			// 移除
			err := m.group.Leave(prevSession)
			if err != nil {
				log.Errorf("玩家: %d 移除此频道失败", uid)
			}
			// 如果之前房间存在，则退出来
			if p, err := playerWithSession(prevSession); err == nil && p != nil && p.desk != nil && p.desk.group != nil {
				p.desk.group.Leave(prevSession)
			}
			prevSession.Clear()
			prevSession.Close()

		}
		// 绑定新session
		player.bindSession(s)
	}
	// 添加到广播频道
	m.group.Add(s)

	res := &protocol.LoginToGameServerResponse{
		Code: 0,
		Uid:  s.UID(),
		Name: req.Name,
	}

	return s.Response(res)
}

func (m *Manager) setPlayer(uid int64, p *Player) {
	if _, ok := m.players[uid]; ok {
		log.Warnf("玩家已经存在，正在覆盖玩家， UID=%d", uid)
	}
	m.players[uid] = p
}

func (m *Manager) offline(uid int64) {
	delete(m.players, uid)
	log.Infof("玩家: %d从在线列表中删除, 剩余：%d", uid, len(m.players))
}

// 获取玩家
func (m *Manager) getPlayer(uid int64) (*Player, bool) {
	player, ok := m.players[uid]
	return player, ok
}
