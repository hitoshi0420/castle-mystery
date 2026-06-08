package game

import "time"

// 角色
type Character struct {
	ID          string
	Name        string
	Role        string
	Desc        string
	Personality string
	Avatar      string // emoji头像
	Dialogues   map[string]Dialogue
	Secret      string // 角色隐藏的秘密（玩家不知道）
	Alibi       string // 供词
}

// 对话
type Dialogue struct {
	Text      string   // 对话文本
	Condition string   // 解锁条件（空=始终可用）
	Clues     []string // 对话中透露的线索ID
	Topics    []string // 追问话题
}

// 线索
type Clue struct {
	ID     string
	Name   string
	Desc   string
	Source string // 从谁/哪里获得
	Key    bool   // 是否是关键证据
}

// 地点
type Location struct {
	ID   string
	Name string
	Desc string
	Clue string // 可以发现的线索ID
}

// 游戏状态
type GameState struct {
	Phase            string              // intro/investigate/accuse/ending
	PlayerName       string              // 侦探名
	Victim           string              // 死者
	Scenario         string              // 剧本ID
	ScenarioName     string              // 剧本名称
	StartTime        time.Time           // 开始时间
	EndTime          time.Time           // 结束时间
	Interactions     int                 // 交互次数
	Day              int                 // 第几天
	CluesFound       map[string]bool     // 已发现的线索ID
	TopicsUnlocked   map[string][]string // 角色 → 已解锁的话题
	DialoguesSeen    map[string]bool     // 已看过的对话
	Notebook         []string            // 玩家笔记
	AccusedPerson    string              // 指控对象
	AccusedEvidence  []string            // 指控使用的证据
	EndingResult     string              // 结局
	Characters        []CharacterData     // 角色列表（序列化用）
	Locations         []LocationData      // 地点列表
	AllClues          []ClueData          // 所有线索
}

// 序列化用的角色数据
type CharacterData struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Role        string   `json:"role"`
	Desc        string   `json:"desc"`
	Personality string   `json:"personality"`
	Avatar      string   `json:"avatar"`
	Alibi       string   `json:"alibi"`
	Topics      []string `json:"topics"` // 可询问的话题
}

// 序列化用的地点数据
type LocationData struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Searched bool   `json:"searched"`
	HasClue  bool   `json:"hasClue"`
}

// 序列化用的线索数据
type ClueData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Key  bool   `json:"key"`
}

// 对话请求
type DialogueRequest struct {
	CharacterID string `json:"characterId"`
	Topic       string `json:"topic"`
}

// 对话响应
type DialogueResponse struct {
	Text         string      `json:"text"`
	NewClues     []ClueData  `json:"newClues"`
	NewTopics    []string    `json:"newTopics"`
	Phase        string      `json:"phase"`
	Notebook     []string    `json:"notebook"`
	StateSummary string      `json:"stateSummary"`
}

// 搜查请求
type SearchRequest struct {
	LocationID string `json:"locationId"`
}

// 搜查响应
type SearchResponse struct {
	Desc     string     `json:"desc"`
	NewClue  *ClueData  `json:"newClue"`
}

// 指控请求
type AccuseRequest struct {
	CharacterID string   `json:"characterId"`
	EvidenceIDs []string `json:"evidenceIds"`
}

// 指控响应
type AccuseResponse struct {
	Correct   bool   `json:"correct"`
	Ending    string `json:"ending"`
	Story     string `json:"story"`
}
