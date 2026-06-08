package game

// ============================================================
// 全部 10 个角色定义 + 对话树
// ============================================================

func AllCharacters() []Character {
	return []Character{
		characterButler(),
		characterLady(),
		characterMaster(), // 死者，但可以问别人关于他的事
		characterSon(),
		characterDaughterInLaw(),
		characterNanny(),
		characterServant(),
		characterPianist(),
		characterCarpenter(),
		characterChef(),
	}
}

func characterButler() Character {
	return Character{
		ID: "butler", Name: "莫先生", Role: "管家",
		Desc:      "年约五十，头发花白但梳理得一丝不苟。在古堡服务了三十年，对老爷忠心耿耿——至少表面如此。",
		Personality: "沉稳、恭敬，但眼神偶尔闪烁",
		Avatar:    "🤵",
		Secret:    "贪污了老爷的财产，并且暗恋夫人多年",
		Alibi:     "案发时我在书房给老爷送茶，然后就去巡视走廊了。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（深深鞠躬）侦探先生，欢迎来到布莱克伍德古堡。我是管家莫先生。发生这种事……真是令人悲痛。老爷他……（掏出手帕擦了擦眼角）我会全力配合您的调查。",
				Topics: []string{"victim", "alibi", "tea", "family"},
			},
			"victim": {
				Text:   "老爷是个好人。三十年来，他待我如家人。我实在想不出谁会对他下此毒手……（声音略微颤抖）",
				Topics: []string{"enemy", "will"},
			},
			"alibi": {
				Text:   "我七点三刻给老爷送茶，他那时还好好的。然后我按惯例巡视走廊，检查门窗是否关好——你知道，这么大的雨。八点半左右我回到自己房间，直到九点奶妈尖叫才出来。",
				Topics: []string{"tea", "corridor", "son"},
			},
			"tea": {
				Text:   "老爷每晚都要喝一杯红茶。厨师准备好茶具和茶叶，我负责在七点三刻送到书房。这是多年的惯例，从未出过差错。昨晚也不例外。",
				Clues:  []string{"tea_cup"},
				Topics: []string{"chef", "alibi"},
			},
			"family": {
				Text:   "（叹了口气）这个家……并不像表面那样和睦。少爷最近和老爷争吵不断。夫人……夫人也有自己的心事。但请别误解我的意思，他们都是好人。",
				Clues:  []string{"family_conflict"},
				Topics: []string{"son", "lady"},
			},
			"enemy": {
				Text: "老爷在商界有些对头，但那些人不可能进入古堡。至于古堡内部……（犹豫）我不愿背后说人坏话。",
			},
			"will": {
				Text: "（表情僵硬了一瞬）遗嘱？我不清楚老爷最近的安排。不过……我听说少爷最近手头很紧。",
				Clues: []string{"son_debt"},
			},
			"corridor": {
				Text:   "走廊很安静。不过我好像听到书房方向有争吵声——是少爷的声音。大概八点一刻左右。",
				Clues:  []string{"son_argument"},
				Topics: []string{"son"},
			},
			"son": {
				Text: "少爷最近常和老爷争吵。具体为什么我不清楚……但我想，可能是经济上的事。年轻人嘛。",
			},
			"chef": {
				Text: "厨师老王手艺很好，在古堡做了十年了。茶是他准备的，但茶叶和茶具都是干净的，我亲自检查过。",
			},
			"lady": {
				Text:   "（神色微变，语气变得柔和）夫人是位优雅的女士。她……她值得更好的生活。请别误会，我只是作为老仆人的关心。",
				Topics: []string{"lady_evening"},
			},
			"lady_evening": {
				Text: "夫人晚餐后去了书房，和老爷说了几句话。大概八点不到。我在走廊看到了她。",
			},
			"accuse": {
				Text: "（面色苍白）我？侦探先生，这太荒谬了。我服侍老爷三十年，我有什么理由害他？",
			},
		},
	}
}

func characterLady() Character {
	return Character{
		ID: "lady", Name: "柳夫人", Role: "老爷的妻子",
		Desc:      "四十出头，保养得体，穿着一袭黑色长裙。丈夫的死让她面色苍白，但眼神中似乎隐藏着什么。",
		Personality: "端庄优雅，但有些心不在焉",
		Avatar:    "👩‍🦰",
		Secret:    "与钢琴家有私情",
		Alibi:     "八点后我在自己的卧室休息，没有人能证明。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（用丝巾轻掩嘴角）侦探先生，请找出杀害我丈夫的凶手。这个家不该发生这种事……（眼眶泛红，但眼泪没有掉下来）",
				Topics: []string{"victim", "alibi", "family"},
			},
			"victim": {
				Text:   "我丈夫是个强势的人，但他不坏。他对家里人要求严格，但对外人很慷慨。我……我到现在还无法相信。",
				Topics: []string{"marriage", "will"},
			},
			"alibi": {
				Text:   "晚饭后我去书房找他说了几句话，大概八点不到。然后就回卧室了。我一个人，没有人能证明。但我真的没有……",
				Topics: []string{"study_visit"},
			},
			"family": {
				Text:   "这个家……（苦笑）表面风光，内里早已千疮百孔。我儿子欠了一屁股赌债，儿媳妇整天往外跑，管家……管家太忠心了，忠心到让人不自在。",
				Clues:  []string{"family_conflict", "son_debt"},
				Topics: []string{"son", "butler"},
			},
			"marriage": {
				Text:   "（沉默良久）我们的婚姻……早就名存实亡了。他整天忙着生意，我……我有自己的消遣。但我们彼此尊重。",
				Topics: []string{"secret"},
			},
			"will": {
				Text:   "他最近确实找过律师。具体内容我不清楚——他说等一切办妥了再告诉我。也许是在改遗嘱……我不知道。",
				Topics: []string{"son_debt"},
			},
			"study_visit": {
				Text:   "我只是问了他一些……家里的事。他看起来有些烦躁，说有事明天再谈。我就走了。那时候管家刚送完茶离开。",
				Topics: []string{"butler", "tea"},
			},
			"secret": {
				Text:   "（脸上闪过一丝惊慌）我没有秘密。至少……没有什么和这件事有关的秘密。（她下意识地看了一眼钢琴的方向）",
				Clues:  []string{"lady_secret"},
				Topics: []string{"pianist"},
			},
			"pianist": {
				Text:   "（面色绯红）周先生是个很有才华的钢琴家。我们只是……音乐上的朋友。请不要往别处想。",
				Clues:  []string{"lady_affair"},
				Topics: []string{"alibi"},
			},
			"son": {
				Text: "我儿子虽然脾气暴躁，但不会做这种事。他只是需要钱，不是坏人。",
			},
			"butler": {
				Text: "莫先生……（神情复杂）他是个称职的管家。但我总觉得他隐瞒着什么。有时候他看我的眼神……不太对劲。",
			},
			"tea": {
				Text: "老爷的茶是厨师准备的，管家负责送。每天都这样。不过最近管家似乎特别殷勤……",
			},
			"accuse": {
				Text: "（冷笑）荒谬。我为什么要杀自己的丈夫？只是为了自由？侦探先生，你的想象力太丰富了。",
			},
		},
	}
}

func characterMaster() Character {
	return Character{
		ID: "master", Name: "柳老爷", Role: "古堡主人（死者）",
		Desc:      "五十五岁，古堡的主人，富有的商人。被发现死在书房中，死因是中毒。",
		Personality: "威严、精明的商人，对家人严苛",
		Avatar:    "👨‍💼",
		Secret:    "发现了管家的贪污，准备第二天将其解雇并送官。同时改了遗嘱，削减了儿子的份额。",
		Alibi:     "已于昨晚八点半左右死亡。",
		Dialogues: map[string]Dialogue{}, // 死人不能说话，信息从其他角色获得
	}
}

func characterSon() Character {
	return Character{
		ID: "son", Name: "柳明轩", Role: "老爷的儿子",
		Desc:      "二十八岁，身材高大但面色憔悴，眼袋很重。父亲去世让他看起来既悲痛又焦虑。",
		Personality: "冲动、焦躁，但本质不坏",
		Avatar:    "🧑‍💼",
		Secret:    "欠了巨额赌债，急需继承遗产来还债",
		Alibi:     "八点到九点之间我在自己房间喝闷酒，没有人可以证明。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（语气激动）侦探先生，你一定要找出凶手！我父亲……他虽然严厉，但不该这样死！（一拳砸在桌上）",
				Topics: []string{"victim", "alibi", "argument"},
			},
			"victim": {
				Text:   "我父亲……我们最近关系不太好。但我从没想过他会……会这样离开。（低头，声音低沉）我们最后一次见面是在他的书房，我……我朝他发了脾气。",
				Topics: []string{"argument", "debts"},
			},
			"alibi": {
				Text:   "我在房间喝酒，一瓶白兰地，一个人。没有证人。我知道这听起来很可疑，但我真的没有离开房间。",
				Topics: []string{"argument", "servant"},
			},
			"argument": {
				Text:   "（深吸一口气）昨晚八点一刻左右我去找他。我需要钱。他不肯给，还说我让他失望。我们吵了一架。但我走的时候他还活着！我发誓！",
				Clues:  []string{"son_argument"},
				Topics: []string{"debts"},
			},
			"debts": {
				Text:   "（脸色发白）你听谁说的？……算了，反正瞒不住。是的，我欠了一笔债。赌桌上输的。如果拿不到遗产，我就完了。但我没有杀他！",
				Clues:  []string{"son_debt"},
				Topics: []string{"will"},
			},
			"will": {
				Text:   "我不知道父亲改遗嘱的事。但如果他削减了我的份额……（苦笑）也许是我活该吧。",
				Topics: []string{"servant"},
			},
			"servant": {
				Text:   "仆人小陈？昨晚我路过厨房时看到他在翻夫人的首饰盒。我懒得管闲事——自己的麻烦已经够多了。",
				Clues:  []string{"servant_theft"},
				Topics: []string{"accuse"},
			},
			"accuse": {
				Text: "（暴怒）你疯了！我承认我欠了债，我和他吵了架，但我没有杀他！你这是在浪费时间，真正的凶手还逍遥法外！",
			},
		},
	}
}

func characterDaughterInLaw() Character {
	return Character{
		ID: "daughter_in_law", Name: "林婉儿", Role: "老爷的儿媳妇",
		Desc:      "二十六岁，相貌秀丽但眉宇间带着忧虑。手指不停地绞着手帕，看起来非常紧张。",
		Personality: "温柔、敏感、善于观察",
		Avatar:    "👩",
		Secret:    "知道丈夫的赌债，但不知道他欠了多少。昨晚在花园里等待某人。",
		Alibi:     "晚饭后我在花园散步，虽然下着雨……然后我就回房了。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（声音很轻）侦探先生……请坐。这个家已经够乱了，我只希望能早点结束这一切。",
				Topics: []string{"victim", "alibi", "garden"},
			},
			"victim": {
				Text:   "公公对我不错。虽然有时候很严厉，但从没亏待过我。他的死……对明轩打击很大。",
				Topics: []string{"son", "family"},
			},
			"alibi": {
				Text:   "（停顿了一下）我在花园。是的，很奇怪的举动——下那么大的雨。但我需要……需要透透气。然后八点半左右我回了房间。",
				Topics: []string{"garden"},
			},
			"garden": {
				Text:   "（脸红了）我……我不是一个人。我在等木匠老赵。他答应帮我修一个首饰盒——不是什么见不得人的事！只是……不想让明轩多想。",
				Clues:  []string{"garden_meeting"},
				Topics: []string{"carpenter"},
			},
			"son": {
				Text:   "明轩最近压力很大。我知道他输了钱，但我不知道具体数额。他什么都不跟我说……我很担心。",
				Topics: []string{"debts", "family"},
			},
			"family": {
				Text: "这个家的人都在隐藏着什么。夫人心事重重，管家看夫人的眼神不太对，小陈（仆人）鬼鬼祟祟……每个人都很难相信。",
				Clues: []string{"family_conflict"},
			},
			"debts": {
				Text: "如果你们知道明轩欠了多少，也许会怀疑他。但我了解他——他没有那个胆量，也没有那么狠的心。",
			},
			"carpenter": {
				Text:   "老赵是个老实人。他在古堡干木工活很多年了。昨晚他确实来了花园，但没待多久就走了——因为雨太大了。",
				Topics: []string{"carpenter_saw"},
			},
			"carpenter_saw": {
				Text: "老赵说他从花园回来时经过书房窗下，看到有人影在书房里。但他没看清是谁——雨太大了。",
				Clues: []string{"carpenter_witness"},
			},
			"accuse": {
				Text: "（惊讶地睁大眼睛）我？不，不是我。我虽然不快乐，但我不恨他。",
			},
		},
	}
}

func characterNanny() Character {
	return Character{
		ID: "nanny", Name: "吴妈", Role: "奶妈",
		Desc:      "六十多岁，在古堡生活了四十年，把少爷从小带大。白发苍苍但目光敏锐。",
		Personality: "善良、传统，什么都看在眼里但嘴上不饶人",
		Avatar:    "👵",
		Secret:    "看到了管家在书房附近的可疑举动",
		Alibi:     "我在厨房帮厨师收拾，然后去自己房间。九点经过书房时发现了老爷。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（叹气）可怜的老爷……我看着他成家立业，如今却这样去了。侦探先生，我这老婆子眼睛虽然花了，但心里亮堂着。你想问什么？",
				Topics: []string{"victim", "discovery", "suspect"},
			},
			"victim": {
				Text:   "老爷这个人，嘴硬心软。对家里人凶，对外人好。最近他总是锁着眉头，尤其是看到少爷和管家的时候。",
				Topics: []string{"son", "butler"},
			},
			"discovery": {
				Text:   "九点整，我去书房想问问老爷要不要宵夜。门虚掩着，我推门进去——（声音哽咽）他趴在桌上，人已经凉了。茶杯倒在一边。我尖叫起来，管家第一个跑过来。",
				Clues:  []string{"tea_cup", "death_time"},
				Topics: []string{"butler", "tea"},
			},
			"suspect": {
				Text:   "（压低声音）侦探先生，有些话我不知道该不该说……昨晚七点三刻左右，我看到管家在准备茶具。他往茶壶里放了什么东西——我当时以为是茶叶，但现在想想……",
				Clues:  []string{"butler_suspicious"},
				Topics: []string{"butler"},
			},
			"butler": {
				Text:   "莫先生这个人，表面恭顺，内心深沉。他在古堡三十年，知道很多秘密。但我不喜欢他看夫人的眼神。不规矩。",
				Topics: []string{"lady", "tea"},
			},
			"tea": {
				Text: "老爷的茶每天都是厨师准备茶叶和茶具，管家负责泡茶和送茶。但昨晚我注意到管家在泡茶时多停留了一会儿。他平时不这样的。",
			},
			"son": {
				Text: "少爷虽然脾气不好，但他是我一手带大的。他不是坏人，不会害自己父亲。",
			},
			"lady": {
				Text: "夫人最近精神不太好。也许和钢琴家走得太近了……但这种事我不该多嘴。",
				Clues: []string{"lady_affair"},
			},
			"accuse": {
				Text: "（笑了）我一个老太婆，走路都费劲，怎么杀人？侦探先生，你应该查查别人。",
			},
		},
	}
}

func characterServant() Character {
	return Character{
		ID: "servant", Name: "小陈", Role: "仆人",
		Desc:      "二十出头，瘦小机灵但异常紧张。不时东张西望，说话结结巴巴。",
		Personality: "胆小、贪财、容易惊慌",
		Avatar:    "🧑",
		Secret:    "偷了夫人的首饰",
		Alibi:     "我一直在厨房帮厨师，哪儿都没去。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（浑身一抖）侦、侦探先生……我什么都不知道……我只是个仆人……",
				Topics: []string{"victim", "alibi", "what_do_you_know"},
			},
			"victim": {
				Text:   "老爷对我……还可以吧。至少没打过我。不过他对管家越来越不耐烦了。我听到他前天在书房吼管家，说'你这是在偷我的钱！'。我赶紧走开了。",
				Clues:  []string{"master_butler_conflict"},
				Topics: []string{"butler"},
			},
			"alibi": {
				Text:   "（眼神游移）我在厨房帮厨师老王收拾，然后巡了一圈楼下的房间。对，就是这样。哪儿都没去。",
				Topics: []string{"what_do_you_know"},
			},
			"what_do_you_know": {
				Text:   "（突然慌了）我什么都不知道！真的！我只是刚好路过看到了一些事——但我没有偷任何东西！等等，我没说偷……我是说……（满头大汗）",
				Topics: []string{"stolen", "son_argument"},
			},
			"stolen": {
				Text:   "（崩溃）好吧好吧！夫人的首饰是我拿的。我欠了外面的人钱，需要还。但我没有杀人！我发誓！我去夫人房间拿首饰的时候老爷还活着——因为我听到了他在书房咳嗽！",
				Clues:  []string{"servant_theft", "master_alive_at_8"},
				Topics: []string{"what_time"},
			},
			"what_time": {
				Text: "大概八点半左右。我听到老爷咳嗽，确定他在书房。然后我就回厨房了。九点奶妈就尖叫了。",
			},
			"son_argument": {
				Text: "我路过书房时听到少爷在和老爷争吵。那是八点一刻。少爷说'你不给我钱我就完了'。我不敢多听，赶紧走了。",
				Clues: []string{"son_argument"},
			},
			"butler": {
				Text: "管家？他很严厉，总是盯着我。不过昨晚他有点反常——平时他送完茶就回房了，但昨晚他在走廊上站了很久。",
				Clues: []string{"butler_lingering"},
			},
			"accuse": {
				Text: "（大哭）不是我！我承认我偷东西，但我没有杀人！求你别冤枉我！",
			},
		},
	}
}

func characterPianist() Character {
	return Character{
		ID: "pianist", Name: "周牧之", Role: "钢琴家",
		Desc:      "三十五岁，举止优雅，手指修长。曾经是音乐学院的教授，最近半年借住在古堡。",
		Personality: "冷静、善于分析，说话滴水不漏",
		Avatar:    "🎹",
		Secret:    "与夫人有私情；而且他曾经考过警校，有刑侦知识",
		Alibi:     "我在琴房练琴，琴声可以作证——虽然没有人真的在听。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（微微点头）侦探先生，久仰。我相信专业的人做专业的事。如果你需要任何帮助——分析、推理——我随时可以提供我的见解。",
				Topics: []string{"victim", "alibi", "background"},
			},
			"victim": {
				Text:   "柳老爷是个慷慨的赞助人。他资助了我的音乐研究，让我住在这里。我很感激他。他的死对音乐界也是一个损失。",
				Topics: []string{"lady", "enemy"},
			},
			"alibi": {
				Text:   "晚上八点到九点之间，我在琴房练肖邦的《雨滴前奏曲》。窗外下着大雨，这首曲子再应景不过。可惜没有人能给我作证。",
				Topics: []string{"heard_something"},
			},
			"background": {
				Text:   "（微笑）你可能不知道，我在成为钢琴家之前，通过了警校的入学考试。后来因为手指受伤才转了音乐。所以我对破案并非完全外行。",
				Clues:  []string{"pianist_knowledge"},
				Topics: []string{"analysis"},
			},
			"analysis": {
				Text: "根据我的观察：死者死于中毒，毒发时间约在八点半。凶手必须有机会接触茶杯。能接触茶杯的人有三个：厨师（准备茶具）、管家（泡茶送茶）、以及任何在管家送茶后进入书房的人。我建议你重点查这三类人。",
				Clues: []string{"analysis_clue"},
			},
			"lady": {
				Text:   "（神色微微一动）夫人是位懂得欣赏音乐的人。我们经常一起讨论音乐和艺术。仅此而已。",
				Topics: []string{"lady_secret"},
			},
			"enemy": {
				Text: "商场如战场。柳老爷得罪过一些人，但那些人不可能在雨夜潜入古堡。凶手一定在古堡内部。",
			},
			"heard_something": {
				Text: "练琴间隙，我隐约听到走廊有脚步声——不是一个人，而是两个人的脚步，一前一后。大概是八点左右。",
				Clues: []string{"footsteps"},
			},
			"lady_secret": {
				Text: "（沉默良久）有些事不适合由我来说。但我可以告诉你——夫人没有杀害老爷的动机。恰恰相反，她需要老爷活着。",
			},
			"accuse": {
				Text: "（冷静地）如果你怀疑我，我希望你有确凿的证据。否则，这个指控毫无意义。",
			},
		},
	}
}

func characterCarpenter() Character {
	return Character{
		ID: "carpenter", Name: "老赵", Role: "木匠",
		Desc:      "五十出头，双手粗糙布满老茧。沉默寡言，说话简短直接。",
		Personality: "老实、沉默，做事一板一眼",
		Avatar:    "🔨",
		Secret:    "从花园回来时经过书房窗下，看到有人在书房里——是管家的身影",
		Alibi:     "我在工具房修理家具，然后去花园找少奶奶——她让我修首饰盒。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（点了点头）嗯。问我什么。知道的不多。但不说谎。",
				Topics: []string{"victim", "alibi", "garden"},
			},
			"victim": {
				Text:   "老爷是好人。付工钱从不拖欠。可惜了。",
				Topics: []string{"suspect"},
			},
			"alibi": {
				Text:   "晚饭后一直在工具房。大概八点去了花园——少奶奶叫我修首饰盒。雨太大，没待多久就回来了。九点听说老爷死了。",
				Topics: []string{"garden", "what_saw"},
			},
			"garden": {
				Text:   "少奶奶在花园等我。她看起来有心事。我没多问——那是主人家的事。修完盒子就走了。",
				Topics: []string{"daughter_in_law"},
			},
			"what_saw": {
				Text:   "（沉思了一下）从花园回来的时候，路过书房窗外。窗帘没拉严。看到有个人在书房里——弯着腰，好像在往茶壶里放东西。",
				Clues:  []string{"carpenter_witness"},
				Topics: []string{"who_saw"},
			},
			"who_saw": {
				Text:   "看不清脸——雨太大了。但看身形……不是老爷。那人穿着深色外套，背有点驼。像……像管家。但不能确定。",
				Clues:  []string{"butler_witness"},
				Topics: []string{"butler", "time"},
			},
			"time": {
				Text: "大概七点五十分。我记得教堂的钟敲了八下的时候我已经回到工具房了。",
			},
			"suspect": {
				Text: "不知道。每个人都有秘密。但这个古堡里的人……都不简单。管家的秘密最大。",
			},
			"butler": {
				Text: "管家最近经常一个人发呆。有次我听到他在自言自语——说什么'三十年了，够了'。不懂什么意思。",
			},
			"daughter_in_law": {
				Text: "少奶奶是好人。她只是太孤独了。少爷整天不回家，老爷又严厉。她有时候来找我聊天，就是聊天而已。",
			},
			"accuse": {
				Text: "（愣了一下）我？为什么？我和老爷无冤无仇。我只是个木匠。",
			},
		},
	}
}

func characterChef() Character {
	return Character{
		ID: "chef", Name: "老王", Role: "厨师",
		Desc:      "四十五岁，身材圆润，脸上总是带着笑容。但今天的笑容有些勉强。",
		Personality: "开朗健谈，但遇到大事容易紧张",
		Avatar:    "👨‍🍳",
		Secret:    "知道有人在他离开厨房后碰过茶具",
		Alibi:     "我一直和仆人小陈在厨房收拾。他可以作证——虽然他自己也偷溜出去了几趟。",
		Dialogues: map[string]Dialogue{
			"greeting": {
				Text:   "（搓着手）侦探先生！请一定要尽快破案。大家都不敢吃饭了——当然我做的饭是干净的！（干笑）",
				Topics: []string{"victim", "alibi", "tea"},
			},
			"victim": {
				Text:   "老爷喜欢我的厨艺，尤其是甜点。昨晚晚饭他还好好的，怎么几个小时后人就没了呢……（摇头）",
				Topics: []string{"last_dinner"},
			},
			"alibi": {
				Text:   "晚饭后我和小陈在厨房收拾。大概七点半左右我准备好了茶具和茶叶，放在托盘上。管家七点三刻来取。然后我继续收拾，小陈也在——不过他中间出去过几趟。",
				Topics: []string{"tea", "servant"},
			},
			"tea": {
				Text:   "茶具是干净的，我亲手洗的。茶叶是上好的大吉岭红茶。管家来取茶的时候一切正常。但后来……大概八点左右，我看到管家又回厨房了。他说来看看还有什么需要收拾的。但我觉得他是在看茶具。",
				Clues:  []string{"butler_returned"},
				Topics: []string{"butler"},
			},
			"last_dinner": {
				Text:   "昨晚老爷吃的不多。他看起来有心事。夫人也很沉默。少爷几乎没动筷子。只有管家——管家一直在偷偷观察老爷。",
				Topics: []string{"butler"},
			},
			"servant": {
				Text: "小陈这孩子，手脚不太干净。我撞见过他偷拿厨房的食材。但他胆子小，不敢做什么大的坏事……至少我希望如此。",
			},
			"butler": {
				Text:   "管家最近有点怪。平常他很讲究，衣服一尘不染。但这几天他的外套袖口有奇怪的污渍——像是药粉之类的。我跟他不熟，没多问。",
				Clues:  []string{"butler_stain"},
				Topics: []string{"butler_returned"},
			},
			"butler_returned": {
				Text: "对，八点左右他回了厨房。他说来拿一块抹布。但抹布就在他手边——他根本没拿。他只是看了看茶具柜子就走了。",
			},
			"accuse": {
				Text: "（惊恐）不不不！我只是个厨子！茶是我准备的但我没下毒！管家来取的时候茶是好的！不信你问管家！",
			},
		},
	}
}
