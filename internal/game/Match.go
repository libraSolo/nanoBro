package game

import (
	"bro/protocol"
	"fmt"
	"sync"
	"time"

	"github.com/lonng/nano/component"
	"github.com/lonng/nano/session"
	log "github.com/sirupsen/logrus"
)

var matchManager = NewMatch()

type Match struct {
	component.Base
	matchingPlayers []*Player    // 正在匹配的玩家
	matchQueue      chan *Player // 匹配队列
	mutex           sync.Mutex
}

func NewMatch() *Match {
	h := &Match{
		matchQueue: make(chan *Player, 100),
	}

	// 启动匹配协程
	go h.matchWorker()

	return h
}

// 匹配工作协程
func (h *Match) matchWorker() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			h.tryMatchPlayers()
		}
	}
}

// Match 开始匹配
func (h *Match) Match(s *session.Session, req *protocol.MatchRequest) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	log.Printf("玩家开始匹配: ID=%d, Name=%s, Rating=%d", req.PlayerID, req.Name, req.Rating)

	// 检查是否已经在匹配中
	for _, player := range h.matchingPlayers {
		if player.uid == req.PlayerID {
			return s.Response(&protocol.MatchResponse{
				Success: false,
				Message: "您已经在匹配队列中",
				Status:  "matching",
			})
		}
	}

	// 创建匹配玩家
	player, ok := playerManager.getPlayer(req.PlayerID)
	if !ok {
		return s.Response(&protocol.MatchResponse{
			Success: false,
			Message: "玩家不在线",
			Status:  "matching",
		})
	}

	// 添加到匹配列表和队列
	h.matchingPlayers = append(h.matchingPlayers, player)
	h.matchQueue <- player

	// 设置session数据
	//s.Set("player_id", req.PlayerID)
	//s.Set("name", req.Name)

	return s.Response(&protocol.MatchResponse{
		Success: true,
		Message: "已加入匹配队列",
		Status:  "matching",
	})
}

// CancelMatch 取消匹配
func (h *Match) CancelMatch(s *session.Session, req *struct{ PlayerID int64 }) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for i, player := range h.matchingPlayers {
		if player.uid == req.PlayerID {
			// 从匹配列表中移除
			h.matchingPlayers = append(h.matchingPlayers[:i], h.matchingPlayers[i+1:]...)

			log.Printf("玩家取消匹配: ID=%d", req.PlayerID)

			return s.Response(&protocol.MatchResponse{
				Success: true,
				Message: "已取消匹配",
				Status:  "cancelled",
			})
		}
	}

	return s.Response(&protocol.MatchResponse{
		Success: false,
		Message: "您不在匹配队列中",
	})
}

// 尝试匹配玩家
func (h *Match) tryMatchPlayers() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if len(h.matchingPlayers) < 4 {
		return
	}

	// 简单的匹配算法：按评分相近分组
	// 这里使用简单的前4个玩家，实际可以根据评分算法优化
	matchedPlayers := make([]*Player, 4)
	copy(matchedPlayers, h.matchingPlayers[:4])

	// 从匹配列表中移除这4个玩家
	h.matchingPlayers = h.matchingPlayers[4:]

	// 创建房间并通知玩家
	go h.createRoomAndNotify(matchedPlayers)
}

// 创建房间并通知玩家
func (h *Match) createRoomAndNotify(players []*Player) {
	// 生成房间ID和桌子ID
	roomID := generateRoomID()
	tableID := generateTableID()

	// 收集玩家信息
	playerInfos := make([]protocol.PlayerInfo, len(players))
	for i, player := range players {
		playerInfos[i] = protocol.PlayerInfo{
			PlayerID: player.uid,
			Name:     player.name,
		}
	}

	// 创建房间通知
	notify := &protocol.RoomCreatedNotify{
		RoomID:   roomID,
		RoomName: fmt.Sprintf("房间-%s", roomID[:6]),
		Players:  playerInfos,
		TableID:  tableID,
	}

	log.Printf("创建房间: ID=%s, 玩家人数=%d", roomID, len(players))

	// 通知所有匹配成功的玩家
	for _, player := range players {
		if player.session != nil {
			err := player.session.Push("onRoomCreated", notify)
			if err != nil {
				log.Printf("通知玩家失败: ID=%d, Error=%v", player.uid, err)
			} else {
				log.Printf("通知玩家进入房间: ID=%d, Room=%s", player.uid, roomID)
			}
		}
	}
}

// JoinTable 加入桌子
func (h *Match) JoinTable(s *session.Session, req *protocol.JoinTableRequest) error {
	log.Printf("玩家加入桌子: PlayerID=%d, RoomID=%s", req.PlayerID, req.RoomID)

	// 这里可以添加加入桌子的逻辑验证
	// 比如检查房间是否存在，玩家是否有权限加入等

	return s.Response(&protocol.JoinTableResponse{
		Success: true,
		Message: "成功加入桌子",
	})
}

// Init 初始化
func (h *Match) Init() {
	log.Println("Match initialized")
}

// AfterInit 连接建立后
func (h *Match) AfterInit() {
	log.Println("Match after init")
}
