package game

import "math/rand"

// 剧本定义
type Scenario struct {
	ID        string
	Name      string
	VictimID  string   // 死者
	KillerID  string   // 真凶
	Motive    string   // 动机描述
	Method    string   // 手法描述
	KeyClues  []string // 关键证据ID
	IntroText string   // 开场叙述
}

var scenarios = []Scenario{
	{
		ID: "butler_kills_master", Name: "忠仆反噬",
		VictimID: "master", KillerID: "butler",
		Motive: "管家多年来贪污老爷财产。案发前一天，老爷发现了账目异常，准备第二天将他送官。三十年忠诚换来一张解雇状，绝望之下，他在老爷的茶中下了毒。",
		Method:   "毒药掺入老爷每晚必喝的红茶。管家在送茶时下毒，茶杯中残留有毒物。",
		KeyClues: []string{"tea_cup", "butler_stain", "butler_suspicious", "master_butler_conflict", "butler_witness"},
		IntroText: "柳老爷被发现死在书房中。茶杯倒在书桌上，死因是中毒。作为被困在古堡中的侦探，你必须从九名嫌疑人中找出真凶。",
	},
	{
		ID: "lady_kills_master", Name: "红杏出墙",
		VictimID: "master", KillerID: "lady",
		Motive: "老爷发现了夫人与钢琴家的私情。晚饭后他在书房警告夫人——要么断绝关系，要么休了她一无所有。夫人不甘心失去一切，趁老爷不备在酒中下毒。",
		Method:   "毒药混入老爷书房中的威士忌。老爷有饭后小酌的习惯，酒瓶就在书架旁。夫人假装送茶实则下毒于酒中。",
		KeyClues: []string{"lady_secret", "lady_affair", "lady_wine", "pianist_knowledge", "wine_bottle"},
		IntroText: "柳老爷被发现死在书房中。威士忌酒杯摔碎在地毯上，死因是中毒。他的婚姻早已名存实亡——而今晚，有人不想再忍受下去了。",
	},
	{
		ID: "son_kills_master", Name: "逆子弑父",
		VictimID: "master", KillerID: "son",
		Motive: "少爷柳明轩欠下巨额赌债。案发当晚他去书房向父亲求助，却被告知遗嘱已被修改——他只能拿到极小份额。愤怒和绝望中，他将随身携带的毒药放入父亲的茶杯。",
		Method:   "少爷去书房和老爷争吵时，趁老爷不备将毒药放入茶中。毒药是他从黑市买来'以防万一'的。瓶子还藏在他房间。",
		KeyClues: []string{"son_debt", "son_argument", "son_poison", "will", "tea_cup"},
		IntroText: "柳老爷被发现死在书房中。死因是中毒。他生前最后一个见到的人是他的儿子——两人为钱激烈争吵。但争吵之后，还有谁进过书房？",
	},
}

var currentScenario Scenario

func InitScenario() Scenario {
	idx := rand.Intn(len(scenarios))
	currentScenario = scenarios[idx]
	return currentScenario
}

func GetScenario() Scenario {
	return currentScenario
}

// 根据剧本获取某个角色的对话变化
// 如果是凶手：增加谎言和矛盾
// 如果是目击者：增加暗示指向凶手
func IsKiller(charID string) bool {
	return charID == currentScenario.KillerID
}

func IsVictim(charID string) bool {
	return charID == currentScenario.VictimID
}

func MotiveText() string {
	return currentScenario.Motive
}

func MethodText() string {
	return currentScenario.Method
}

func IntroText() string {
	return currentScenario.IntroText
}

// 根据剧本修改的特定角色对话ID
func GetKillerVariantDialogue(charID, topic string) string {
	if !IsKiller(charID) {
		return ""
	}

	variants := map[string]map[string]string{
		"butler": {
			"alibi":   "七点三刻我送茶过去时老爷还好好的。之后我一直在巡视走廊……没错，我在走廊上站了一会儿，但我只是在检查窗户。雨太大了。",
			"victim":  "老爷他……（哽咽）我服侍了他三十年。他说过会照顾我和我的家人。但现在……什么都没有了。",
			"tea":     "茶是我送的没错。但茶具是厨师准备的，我只是负责端过去。老爷喝的时候我早已不在书房了。",
			"enemy":   "老爷最近心情不好。也许是因为生意上的事。也许是因为……发现了什么不该发现的事。（避开视线）",
			"accuse":  "（脸色惨白）你……你有什么证据？我在这个家三十年，你凭什么怀疑我？",
		},
		"lady": {
			"alibi":   "晚饭后我去书房找老爷谈话，八点不到就回卧室了。之后我一个人在房里看书。没有人能证明——但我也无法伪造证据。",
			"victim":  "我丈夫……（擦眼泪）他虽然严厉，但我们是结发夫妻。我只是个弱女子，怎么可能做出这种事？",
			"study_visit": "我只是去问他家里开销的事。他有些不耐烦，说自己有事要处理。我待了不到五分钟就走了。那时他还活着。",
			"secret":  "（神色慌张）我没有秘密。如果说我最近心不在焉，那是因为……因为我在为儿子的债务担心。和别的事无关。",
			"accuse":  "（冷笑）荒谬。我是他的妻子，不是他的仇人。侦探先生，你太让我失望了。",
		},
		"son": {
			"alibi":   "八点一刻我去找父亲。我们吵了一架，然后我回自己房间喝酒。我承认我脾气不好，但我没有杀人。我走的时候他还活着！",
			"victim":  "我父亲……（低头）我让他失望了。但我在努力改。我本来想今天再找他好好谈谈的……",
			"argument": "对，我们吵了架。我说了些难听的话。但我走的时候他还好好的！我没有碰他的茶——我甚至不知道茶在那里。",
			"debts":   "（愤怒）对，我欠了钱。但这和父亲的死有什么关系？我不会为了钱杀死自己的父亲！你根本不懂。",
			"accuse":  "（暴跳如雷）你疯了！我承认我欠债，我承认我和他吵架，但我不是杀人犯！你找错人了！",
		},
	}

	if charVariants, ok := variants[charID]; ok {
		if text, ok := charVariants[topic]; ok {
			return text
		}
	}
	return ""
}

// 剧本特定的额外线索
func GetScenarioSpecificClues() []Clue {
	switch currentScenario.ID {
	case "lady_kills_master":
		return []Clue{
			{ID: "lady_wine", Name: "酒瓶中的毒药", Desc: "老爷书房中的威士忌酒瓶内壁检测出毒物残留。老爷晚餐后习惯喝一杯威士忌。", Key: true},
			{ID: "wine_bottle", Name: "破碎的酒杯", Desc: "酒杯摔碎在地毯上，杯底残留毒药。酒瓶上只有夫人的指纹。", Key: true},
		}
	case "son_kills_master":
		return []Clue{
			{ID: "son_poison", Name: "少爷的毒药瓶", Desc: "在少爷房间床下发现了一个小药瓶，里面残留着和茶杯中相同的毒物。瓶子上有少爷的指纹。", Key: true},
		}
	}
	return nil
}
