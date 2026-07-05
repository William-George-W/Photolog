package seeder

import (
	articleModels "blog/internal/modules/article/models"
	userModels "blog/internal/modules/user/models"
	"blog/pkg/database"
	"golang.org/x/crypto/bcrypt"
	"log"
	"time"
)

func Seed() {
	db := database.Connection()

	// 清理已有的测试数据，重置自增 ID，避免重复
	db.Exec("SET FOREIGN_KEY_CHECKS = 0;")
	db.Exec("TRUNCATE TABLE comments;")
	db.Exec("TRUNCATE TABLE articles;")
	db.Exec("TRUNCATE TABLE users;")
	db.Exec("SET FOREIGN_KEY_CHECKS = 1;")

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("secret"), 12)
	if err != nil {
		log.Fatal("hashed password error")
		return
	}

	// 1. 创建 6 位不同的作者用户
	users := []userModels.User{
		{
			Name:         "王哥",
			Email:        "wangge@example.com",
			Password:     string(hashedPassword),
			Avatar:       "/assets/img/default-img.jpg",
			Introduction: "一个热爱生活、痴迷光影与手冲咖啡的自由摄影师。用镜头记录每一个温暖的瞬间，分享生活的美好。",
		},
		{
			Name:         "李风",
			Email:        "lifeng@example.com",
			Password:     string(hashedPassword),
			Avatar:       "https://ui-avatars.com/api/?name=Li+Feng&background=4f46e5&color=fff",
			Introduction: "风光及星空摄影师，视觉中国签约摄影师。终年在世界各地追逐极致的自然奇观与浩瀚星空。",
		},
		{
			Name:         "小雅",
			Email:        "xiaoya@example.com",
			Password:     string(hashedPassword),
			Avatar:       "https://ui-avatars.com/api/?name=Xiao+Ya&background=06b6d4&color=fff",
			Introduction: "独立纪实摄影师，常年以街头为创作源泉。热爱城市漫步，坚信最动人的故事往往藏在最平凡的日常里。",
		},
		{
			Name:         "张华",
			Email:        "zhanghua@example.com",
			Password:     string(hashedPassword),
			Avatar:       "https://ui-avatars.com/api/?name=Zhang+Hua&background=8b5cf6&color=fff",
			Introduction: "资深平面设计师，极简美学推崇者。擅长通过摄影剥离喧嚣，在空白与线条中探索宁静的画面。",
		},
		{
			Name:         "陈晨",
			Email:        "chenchen@example.com",
			Password:     string(hashedPassword),
			Avatar:       "https://ui-avatars.com/api/?name=Chen+Chen&background=ec4899&color=fff",
			Introduction: "人像摄影师兼心理学爱好者。喜欢透过镜头阅读人性的温度，让每一张面孔讲述其背后的深刻往事。",
		},
		{
			Name:         "阿明",
			Email:        "aming@example.com",
			Password:     string(hashedPassword),
			Avatar:       "https://ui-avatars.com/api/?name=Ah+Ming&background=f59e0b&color=fff",
			Introduction: "环球旅行家，行摄撰稿人。已走过50多个国家，专注于用文字与光影记录世界各地的异国风情与人文景观。",
		},
	}

	for i := range users {
		db.Create(&users[i])
		log.Printf("User created successfully: %s (%s)\n", users[i].Name, users[i].Email)
	}

	// 2. 创建 12 篇分配给不同作者的文章
	articles := []articleModels.Article{
		{
			Title:   "探索光影的奥秘：风光摄影入门指南",
			Image:   "/assets/img/demopic/1.jpg",
			Content: "风光摄影是记录大自然壮丽景色的一门艺术。要想拍出震撼人心的风光照片，我们需要关注以下几个核心要素：\n\n首先是寻找最合适的光线，比如清晨的黄金时刻或黄昏 of 蓝调时刻，此时的光线柔和且富有色彩变化；其次是合理的构图，多使用三分法则或引导线来增强画面的空间感与层次感；最后是耐心，很多时候一张完美的风光照片需要数小时乃至数天的等待。\n\n让我们一起拿起相机，走进自然，用镜头捕捉那些转瞬即逝的绝美瞬间。",
			UserID:  users[1].ID, // 李风
		},
		{
			Title:   "城市漫步：如何用镜头捕捉街头温度",
			Image:   "/assets/img/demopic/2.jpg",
			Content: "街头摄影（Street Photography）的魅力在于其真实性与不确定性。当我们穿梭在城市的街头巷尾，每个转角都可能遇到令人心动的画面。\n\n街头摄影不需要昂贵的器材，一部轻便的微单相机甚至是手机，就能让我们轻松融入人群。在拍摄时，要时刻保持敏锐的观察力，捕捉路人的眼神、肢体语言，或是斑驳光影下的城市纹理。尊重被摄者，记录下最真实的市井温情与城市记忆。",
			UserID:  users[2].ID, // 小雅
		},
		{
			Title:   "慢下来，去生活：我的山野露营与手冲咖啡日记",
			Image:   "/assets/img/demopic/3.jpg",
			Content: "在忙碌 of 都市生活中，我们常常渴望寻得一片宁静。这个周末，我驱车前往大山深处，搭建起一顶小小的帐篷。\n\n当日落的余晖洒满山谷，点起一盏微弱的煤油灯，烧一壶山泉水，细细研磨咖啡豆。当热水缓缓注入滤纸，浓郁 of 咖啡香气瞬间在空气中弥漫开来。在星空下，听着虫鸣，喝着温暖的手冲咖啡，这一刻，生活终于慢了下来，所有的焦虑与疲惫都烟消云散。",
			UserID:  users[0].ID, // 王哥
		},
		{
			Title:   "极简主义摄影：留白的艺术与视觉诗意",
			Image:   "/assets/img/demopic/4.jpg",
			Content: "极简主义摄影倡导“少即是多”的创作理念。它通过大量的留白、简洁的线条、单纯的色彩以及强烈对比的几何形状，来营造一种宁静、深邃且富有诗意的画面氛围。\n\n在极简构图中，我们要学会做减法，剥离掉画面中一切冗余的元素，只保留最核心的视觉主体。无论是一棵孤立在雪地中的树，还是地平线上路线掠过的一只飞鸟，都能在广阔的背景中散发出独特的生命力与细碎美。",
			UserID:  users[3].ID, // 张华
		},
		{
			Title:   "人像摄影的心灵沟通：让每一张面孔都说故事",
			Image:   "/assets/img/demopic/5.jpg",
			Content: "一张优秀的人像摄影作品，不仅能精准记录被摄者的外貌，更能穿透表象，传达其内心世界。拍摄人像的关键在于建立信任与沟通。\n\n在按下快门前，试着与对方聊天，倾听他们的故事，观察他们在不经意间流露出的真实情感。当他们感到放松和舒适时，眼神与表情才会最为自然。无论是沧桑老人的深刻皱纹，还是纯真孩童的灿烂笑容，都是时间刻画在脸上的绝美诗篇。",
			UserID:  users[4].ID, // 陈晨
		},
		{
			Title:   "雨后的色彩美学：微距镜头下的晶莹世界",
			Image:   "/assets/img/demopic/6.jpg",
			Content: "一场秋雨过后，大自然仿佛被重新洗涤了一遍。带上微距镜头，你会发现一个平时极易被忽略的微观世界。\n\n花瓣上残留的晶莹雨滴，像是一颗颗天然的珍珠，折射着周围 of 五彩斑斓；叶片上细腻的脉络，在逆光下呈现出生命的韵律。微距摄影需要极大的耐心和对焦点、景深的精确控制。通过极浅的景深，将背景完美虚化，让每一个微小的雨滴都成为画面的主角，美得令人窒息。",
			UserID:  users[4].ID, // 陈晨
		},
		{
			Title:   "旅途中的瞬间：那些直击心灵的异国风情",
			Image:   "/assets/img/demopic/7.jpg",
			Content: "旅行的意义，不仅在于观赏风景，更在于体验截然不同的人生与文化。在漫长的旅途中，我曾走过喧嚣的古老集市，拜访过隐秘的山顶村落，也与无数陌生人擦肩而过。\n\n这些旅途中的瞬间，被我用镜头定格下来：是清晨尼泊尔寺庙前鸽子飞起的身影，是土耳其热气球升空时的朝阳，是陌生旅人相视一笑的温暖。这些照片拼贴出世界的多元与美好，也成为了我生命中最珍贵的财富。",
			UserID:  users[5].ID, // 阿明
		},
		{
			Title:   "胶片的情怀：用时间沉淀的颗粒与复古质感",
			Image:   "/assets/img/demopic/8.jpg",
			Content: "在这个数码影像泛滥的时代，胶片摄影却依然散发着独特的魅力。胶片那温暖的色调、迷人的暗角以及颗粒感，带有一种无法被数码滤镜完全复制的温度。\n\n每一次拉动过片扳手、每一次对焦，都充满了仪式感。由于拍摄数量有限，我们不得不放慢速度，更加谨慎、专注地对待每一次快门。当你满怀期待地等待底片冲洗出来的那一刻，那种未知带来的惊喜与感动，是胶片摄影最迷人的地方。",
			UserID:  users[0].ID, // 王哥
		},
		{
			Title:   "光影交织的协奏曲：建筑摄影的线条与形式美",
			Image:   "/assets/img/demopic/9.jpg",
			Content: "建筑是凝固的音乐，而建筑摄影则是用镜头去重新谱写这首乐曲。杰出的建筑师通过钢筋水泥塑造了空间，而摄影师的任务则是利用光影去突出它的线条、质感与量感。\n\n在不同的时间段，阳光以不同的角度照射在建筑物表面，产生千变万化的阴影与反光。我们可以选择清晨的侧逆光来强调立面的纹理，也可以利用局部特写来表现纯粹的几何形式感，用冷暖对比的手法为冰冷的建筑注入情感与灵魂。",
			UserID:  users[3].ID, // 张华
		},
		{
			Title:   "星空之下：追逐银河与浩瀚宇宙的梦想",
			Image:   "/assets/img/demopic/starry_sky.jpg",
			Content: "当我们远离光污染严重的城市，在深夜仰望苍穹，那条横跨天际的璀璨银河总会让人心生敬畏。星空摄影是与黑暗的博弈，也是对未知的探索。\n\n为了拍到完美的星轨或银河，我们需要使用大光圈广角镜头，将相机稳固在三脚架上，使用高感光度进行数十秒 of 曝光。当相机的屏幕上亮起繁星漫天的画面，所有的寒冷与等待在这一刻都值了。那一颗颗遥远的恒星不仅照亮了夜空，也照亮了人类探索宇宙的永恒梦想。",
			UserID:  users[1].ID, // 李风
		},
		{
			Title:   "建筑的诗篇：现代城市的几何结构之美",
			Image:   "/assets/img/demopic/11.jpg",
			Content: "走在现代大都市中，林立的摩天大楼常常给我们带来视觉冲击。现代建筑不仅仅是冰冷的玻璃和钢筋，它们是空间几何与光影共舞的结晶。\n\n在拍摄现代建筑时，寻找简洁对称的线条至关重要。利用天空和周围建筑玻璃的反射，我们可以创造出抽象、超现实的几何画面。无论是折弯的螺旋楼梯，还是交汇的立面钢梁，都展现着人类对结构力学与形式美学的不懈探索。它们像是一首首无声的现代几何史诗，回荡在城市的天空下。",
			UserID:  users[2].ID, // 小雅
		},
		{
			Title:   "隐秘的角落：寻找那些尚未被游客占领的秘境",
			Image:   "/assets/img/demopic/12.jpg",
			Content: "当热门景点挤满了手持自拍杆的游人，旅行的真实感往往被消磨殆尽。为了寻找真正的宁静与原始之美，我们需要把目光移向地图上那些不起eg 的隐秘角落。\n\n避开常规路线，去探访密林深处布满青苔的溪谷，或是悬崖边上遗世独立的小山村。在这些地方，时间仿佛静止了，水流潺潺，晨雾轻拂。没有商业化的喧嚣，只有大自然最原始的呼吸。在这里定格的每一帧画面，都带有一种未经雕琢的野性与纯真，带给我们直击心灵的治愈感。",
			UserID:  users[5].ID, // 阿明
		},
	}

	baseTime := time.Date(2025, 1, 1, 10, 30, 0, 0, time.Local)
	for i, article := range articles {
		article.CreatedAt = baseTime.Add(time.Hour * 24 * time.Duration(i*28+12))
		db.Create(&article)
		log.Printf("Article created successfully with title %s at %s\n", article.Title, article.CreatedAt)
	}

	log.Println("Seeding completed successfully")
}
