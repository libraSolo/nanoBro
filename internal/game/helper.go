package game

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/lonng/nano/session"
	"github.com/lonng/nanoserver/pkg/errutil"
)

// 通过session获取玩家
func playerWithSession(s *session.Session) (*Player, error) {
	p, ok := s.Value(kCurPlayer).(*Player)
	if !ok {
		return nil, errutil.ErrPlayerNotFound
	}
	return p, nil
}

// 生成随机房间ID
func generateRoomID() string {
	return fmt.Sprintf("room-%d-%d", time.Now().Unix(), rand.Intn(10000))
}

// 生成随机桌子ID
func generateTableID() string {
	return fmt.Sprintf("table-%d-%d", time.Now().Unix(), rand.Intn(10000))
}
