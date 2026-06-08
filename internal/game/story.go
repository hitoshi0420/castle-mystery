package game

import (
	"fmt"
	"math/rand"
	"time"
)

var state *GameState

// 全部地点
var allLocations = []Location{
	{ID: "study", Name: "书房", Desc: "老爷的书房，也是案发现场。书桌上茶杯倒在一边，空气中还残留着淡淡的苦杏仁味。书架上摆满了老爷的商业文件和藏书。", Clue: "tea_cup"},
	{ID: "kitchen", Name: "厨房", Desc: "宽敞的厨房，各种厨具整齐排列。炉火还在燃烧，锅里还煮着今晚的汤。茶具柜在角落，茶具一应俱全。", Clue: "butler_stain"},
	{ID: "garden", Name: "花园", Desc: "古堡后花园，雨中的玫瑰低垂着头。石子小径被雨水冲刷得发亮，泥地上隐约可见几个脚印。", Clue: "garden_meeting"},
	{ID: "corridor", Name: "走廊", Desc: "长长的走廊连接着各个房间。墙上挂着历代主人的画像，在烛光下投下摇曳的阴影。", Clue: "footsteps"},
	{ID: "music_room", Name: "琴房", Desc: "一架三角钢琴占据了房间中央。窗外的雨声和琴声交织，乐谱架上摊开着一本肖邦的谱子。", Clue: "pianist_knowledge"},
	{ID: "tool_room", Name: "工具房", Desc: "木匠的工具房，刨花和木屑散落一地。墙角堆着半成品的家具，工作台上放着各式工具。", Clue: "carpenter_witness"},
	{ID: "bedroom_lady", Name: "夫人卧室", Desc: "夫人的闺房，梳妆台上摆满了名贵化妆品。床头柜上有一封未寄出的信，署名被水渍模糊了。", Clue: "lady_secret"},
	{ID: "bedroom_son", Name: "少爷房间", Desc: "少爷的卧室，桌上堆着空酒瓶。床铺凌乱，枕头下露出一角信封——也许是账单。", Clue: "son_debt"},
	{ID: "hall", Name: "大厅", Desc: "古堡的主厅，水晶吊灯投下柔和的光。壁炉里的火噼啪作响，但温暖驱不散今晚的寒意。墙上挂着家族徽章。", Clue: "family_conflict"},
}

// 全部线索
var allClues = []Clue{
	{ID: "tea_cup", Name: "有毒的茶杯", Desc: "老爷书桌上的茶杯中检测出毒药残留。毒药呈白色粉末状，混在红茶中几乎无法察觉。凶手显然知道老爷每晚喝红茶的习惯。", Source: "书房", Key: true},
	{ID: "family_conflict", Name: "家庭不和的证据", Desc: "多个仆人证实老爷家里矛盾重重：少爷欠赌债、夫人心事重重、管家行为反常。这个家远不如表面平静。", Source: "多人", Key: false},
	{ID: "son_debt", Name: "少爷的巨额赌债", Desc: "柳明轩欠了外面赌场一大笔钱，数额足以让他铤而走险。若拿不到遗产，他将面临严重威胁。", Source: "多人", Key: true},
	{ID: "son_argument", Name: "父子激烈争吵", Desc: "案发当晚八点一刻，少爷与老爷在书房激烈争吵。多名证人听到了争吵声。少爷承认自己说了难听的话。", Source: "多人", Key: true},
	{ID: "lady_secret", Name: "夫人的秘密", Desc: "夫人似乎隐瞒着什么。她提起钢琴家时神色慌张，下意识看向钢琴的方向。有人看到她经常出入琴房。", Source: "夫人", Key: true},
	{ID: "lady_affair", Name: "夫人与钢琴家的私情", Desc: "夫人与钢琴家周牧之之间关系暧昧。奶妈和仆人都注意到两人来往密切，远超一般的音乐交流。", Source: "奶妈", Key: true},
	{ID: "butler_suspicious", Name: "管家的可疑举动", Desc: "奶妈目击：案发当晚七点三刻，管家准备茶具时往茶壶里放了东西。他当时以为是茶叶，但现在想来十分可疑。", Source: "奶妈", Key: true},
	{ID: "butler_stain", Name: "管家袖口的药粉污渍", Desc: "厨师注意到管家最近外套袖口有奇怪的白色污渍——像是药粉。管家一向讲究衣着，这很不寻常。", Source: "厨师", Key: true},
	{ID: "butler_witness", Name: "木匠的目击", Desc: "木匠从花园回来时，透过书房窗帘缝隙看到一个人影在书房里弯腰往茶壶里放东西。身形很像管家。", Source: "木匠", Key: true},
	{ID: "butler_lingering", Name: "管家在走廊徘徊", Desc: "仆人小陈注意到管家送完茶后没有按惯例回房，而是在走廊上站了很久。管家平时不这样。", Source: "仆人", Key: false},
	{ID: "butler_returned", Name: "管家返回厨房", Desc: "八点左右管家返回厨房，说来找抹布——但抹布就在他手边，他根本没拿。他只是看了看茶具柜子就走了。", Source: "厨师", Key: false},
	{ID: "master_butler_conflict", Name: "老爷发现管家贪污", Desc: "仆人听到老爷前天在书房对管家大吼：'你这是在偷我的钱！'管家贪污的账目已被老爷发现。", Source: "仆人", Key: true},
	{ID: "servant_theft", Name: "仆人偷窃夫人首饰", Desc: "仆人小陈承认偷了夫人的首饰用来还债。案发当晚八点半左右他在夫人房间行窃时，听到了老爷在书房咳嗽。", Source: "仆人", Key: false},
	{ID: "master_alive_at_8", Name: "八点半老爷仍活着", Desc: "仆人小陈在八点半左右听到老爷在书房咳嗽。此证据将死亡时间缩短至八点半到九点之间。", Source: "仆人", Key: false},
	{ID: "pianist_knowledge", Name: "钢琴家的刑侦知识", Desc: "钢琴家周牧之透露自己考过警校，有刑侦知识。他对毒发时间的分析非常专业。他的冷静超乎寻常。", Source: "钢琴家", Key: true},
	{ID: "carpenter_witness", Name: "木匠的书房目击", Desc: "木匠从花园回来经过书房窗外，看到有人影在书房中。时间约在七点五十分。那人穿着深色外套，背微驼，很像管家。", Source: "木匠", Key: true},
	{ID: "garden_meeting", Name: "花园的私会", Desc: "少奶奶林婉儿在雨夜的花园等待木匠老赵，说为了修首饰盒。但这种天气在花园见面，理由似乎不够充分。", Source: "少奶奶", Key: false},
	{ID: "death_time", Name: "死亡时间确认", Desc: "奶妈于九点整发现老爷尸体。尸体已凉，毒发时间在八点半左右。死亡时间为当晚八点半。", Source: "奶妈", Key: false},
	{ID: "analysis_clue", Name: "下毒机会分析", Desc: "根据分析：能接触茶杯的有三人——厨师（准备茶具）、管家（泡茶送茶）、以及管家送茶后进入书房的任何人。", Source: "钢琴家", Key: false},
	{ID: "footsteps", Name: "走廊脚步声", Desc: "钢琴家在练琴间隙听到走廊有两个人的脚步声——一前一后，大约在八点左右。说明当时不止一人在书房附近活动。", Source: "钢琴家", Key: false},
	{ID: "will", Name: "被修改的遗嘱", Desc: "老爷最近找了律师修改遗嘱。少爷的继承份额被大幅削减。这对欠了赌债的少爷来说无异于雪上加霜。", Source: "多人", Key: true},
}

// 根据ID获取角色
func getCharacter(id string) *Character {
	for _, c := range AllCharacters() {
		if c.ID == id {
			return &c
		}
	}
	return nil
}

// 检查话题列表中是否包含指定话题
func containsTopic(topics []string, topic string) bool {
	for _, t := range topics {
		if t == topic {
			return true
		}
	}
	return false
}

func InitGame() *GameState {
	// 随机初始化剧本
	scenario := InitScenario()

	state = &GameState{
		Phase:          "intro",
		Victim:         scenario.VictimID,
		Scenario:       scenario.ID,
		ScenarioName:   scenario.Name,
		StartTime:      time.Now(),
		CluesFound:     make(map[string]bool),
		TopicsUnlocked: make(map[string][]string),
		DialoguesSeen:  make(map[string]bool),
	}

	// 初始话题
	for _, c := range AllCharacters() {
		state.TopicsUnlocked[c.ID] = []string{"greeting"}
	}

	return state
}

func GetState() *GameState {
	if state == nil {
		return InitGame()
	}
	return state
}

func GetCharacterData() []CharacterData {
	var chars []CharacterData
	for _, c := range AllCharacters() {
		if c.ID == "master" && GetScenario().VictimID != "master" {
			continue
		}
		topics := state.TopicsUnlocked[c.ID]
		if topics == nil {
			topics = []string{"greeting"}
		}
		chars = append(chars, CharacterData{
			ID:          c.ID,
			Name:        c.Name,
			Role:        c.Role,
			Desc:        c.Desc,
			Personality: c.Personality,
			Avatar:      c.Avatar,
			Alibi:       c.Alibi,
			Topics:      topics,
		})
	}
	return chars
}

func GetLocationData() []LocationData {
	scenario := GetScenario()
	var locs []LocationData

	for _, l := range allLocations {
		// 根据剧本调整部分地点
		desc := l.Desc
		clue := l.Clue
		if l.ID == "study" {
			if scenario.ID == "lady_kills_master" {
				desc = "老爷的书房，也是案发现场。书桌上威士忌酒杯摔碎在地毯上，空气中弥漫着苦杏仁味。书架旁的酒瓶似乎被人动过。"
				clue = "wine_bottle"
			} else if scenario.ID == "son_kills_master" {
				desc = "老爷的书房，案发现场。茶杯倒在书桌上，抽屉半开着——里面的遗嘱文件被翻动过。"
				clue = "tea_cup"
			}
		}

		locs = append(locs, LocationData{
			ID:       l.ID,
			Name:     l.Name,
			Desc:     desc,
			Searched: state.CluesFound[clue],
			HasClue:  clue != "",
		})
	}
	return locs
}

func GetAllClues() []Clue {
	base := allClues
	extra := GetScenarioSpecificClues()
	return append(base, extra...)
}

func GetClueData() []ClueData {
	var clues []ClueData
	for _, c := range GetAllClues() {
		if state.CluesFound[c.ID] {
			clues = append(clues, ClueData{ID: c.ID, Name: c.Name, Desc: c.Desc, Key: c.Key})
		}
	}
	return clues
}

func ProcessDialogue(characterID, topic string) DialogueResponse {
	char := getCharacter(characterID)
	if char == nil {
		return DialogueResponse{Text: "这个人不在这里。"}
	}

	dialogue, ok := char.Dialogues[topic]
	if !ok {
		return DialogueResponse{Text: "（对方不解地看着你）这个话题有什么意义？"}
	}

	// 如果是凶手，使用剧本变体对话
	text := dialogue.Text
	if IsKiller(characterID) {
		variant := GetKillerVariantDialogue(characterID, topic)
		if variant != "" {
			text = variant
		}
	}

	// 记录已看对话
	state.DialoguesSeen[characterID+"_"+topic] = true

	// 解锁新线索
	var newClues []ClueData
	for _, clueID := range dialogue.Clues {
		if !state.CluesFound[clueID] {
			state.CluesFound[clueID] = true
			for _, c := range GetAllClues() {
				if c.ID == clueID {
					newClues = append(newClues, ClueData{ID: c.ID, Name: c.Name, Desc: c.Desc, Key: c.Key})
					state.Notebook = append(state.Notebook, fmt.Sprintf("【%s】%s", c.Name, c.Desc))
					break
				}
			}
		}
	}

	// 解锁新话题
	var newTopics []string
	for _, t := range dialogue.Topics {
		if !containsTopic(state.TopicsUnlocked[characterID], t) {
			state.TopicsUnlocked[characterID] = append(state.TopicsUnlocked[characterID], t)
			newTopics = append(newTopics, t)
		}
	}

	state.Interactions++

	return DialogueResponse{
		Text:      text,
		NewClues:  newClues,
		NewTopics: newTopics,
		Notebook:  state.Notebook,
	}
}

func SearchLocation(locationID string) SearchResponse {
	scenario := GetScenario()
	for _, l := range allLocations {
		if l.ID == locationID {
			clueID := l.Clue
			// 剧本特定覆盖
			if l.ID == "study" && scenario.ID == "lady_kills_master" {
				clueID = "wine_bottle"
			}
			if l.ID == "study" && scenario.ID == "son_kills_master" {
				clueID = "tea_cup"
			}

			if clueID == "" {
				return SearchResponse{Desc: l.Desc}
			}

			if state.CluesFound[clueID] {
				return SearchResponse{Desc: "你已经仔细搜查过这里了，没有新的发现。"}
			}

			state.CluesFound[clueID] = true
			for _, c := range GetAllClues() {
				if c.ID == clueID {
					state.Notebook = append(state.Notebook, fmt.Sprintf("【%s】%s", c.Name, c.Desc))
					state.Interactions++
					return SearchResponse{
						Desc:    l.Desc,
						NewClue: &ClueData{ID: c.ID, Name: c.Name, Desc: c.Desc, Key: c.Key},
					}
				}
			}
		}
	}
	return SearchResponse{Desc: "没有这个地方。"}
}

func MakeAccusation(characterID string, evidenceIDs []string) AccuseResponse {
	scenario := GetScenario()
	correct := characterID == scenario.KillerID

	// 检查是否有关键证据
	keyCount := 0
	for _, id := range evidenceIDs {
		for _, kc := range scenario.KeyClues {
			if id == kc {
				keyCount++
			}
		}
	}

	state.AccusedPerson = characterID
	state.AccusedEvidence = evidenceIDs
	state.Phase = "ending"
	state.EndTime = time.Now()

	// 保存游戏记录
	SaveRecord(GameRecord{
		Time:          state.StartTime,
		EndTime:       state.EndTime,
		Scenario:      scenario.Name,
		Killer:        scenario.KillerID,
		Accused:       characterID,
		Correct:       correct,
		EvidenceCount: len(evidenceIDs),
		KeyCount:      keyCount,
		CluesFound:    len(state.CluesFound),
		Interactions:  state.Interactions,
	})

	if correct {
		if keyCount >= 3 && len(evidenceIDs) >= 3 {
			return AccuseResponse{
				Correct: true, Ending: "best",
				Story: fmt.Sprintf(`你指向了真正的凶手。

面对确凿的证据——%s——对方终于崩溃了。

"%s"

真相大白。雨渐渐小了，天边露出了第一缕晨光。你站在古堡的大厅中，将案件经过记录在笔记本上。

案件完美告破。你的侦探声誉将因这一案而更加显赫。`, scenario.Method, scenario.Motive),
			}
		}
		return AccuseResponse{
			Correct: true, Ending: "partial",
			Story: fmt.Sprintf(`你指出了真正的凶手。对方试图辩解，但你的推理击穿了防线。

然而，由于证据不够充分，案件的某些细节仍存在疑点。嫌疑人的供词含糊其辞，也许永远无法完全还原真相。

案件告破，但你合上笔记本时，总觉得遗漏了什么。

也许这就是侦探的宿命——真相有时比想象中更复杂。`),
		}
	}

	return AccuseResponse{
		Correct: false, Ending: "wrong",
		Story: `你指证了错误的嫌疑人。

对方激烈地否认。证据链存在漏洞，你的推理站不住脚。真正的凶手依然隐藏在黑暗之中，也许正在某个角落冷冷地注视着你。

雨还在下。古堡的大门依然紧锁。真相——随着你错误的指控——变得更加遥不可及。

也许下一次，你能做得更好。`,
	}
}

// 随机生成名字（用于凶手被发现时的戏剧性表达）
func RandomDramaticPhrase() string {
	phrases := []string{
		"冷汗顺着额头滴落",
		"双手微微颤抖",
		"眼神开始闪烁",
		"声音变得低沉嘶哑",
		"终于低下了头",
		"长叹一声，仿佛放下了千斤重担",
		"嘴角露出一丝苦笑",
	}
	return phrases[rand.Intn(len(phrases))]
}
