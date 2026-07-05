-- MySQL dump 10.13  Distrib 8.0.36, for Win64 (x86_64)
--
-- Host: localhost    Database: whn_blog
-- ------------------------------------------------------
-- Server version	8.0.36

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `articles`
--

DROP TABLE IF EXISTS `articles`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `articles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `title` longtext,
  `content` longtext,
  `image` longtext,
  `document` longtext,
  `user_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_articles_deleted_at` (`deleted_at`),
  KEY `fk_articles_user` (`user_id`),
  CONSTRAINT `fk_articles_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=13 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `articles`
--

LOCK TABLES `articles` WRITE;
/*!40000 ALTER TABLE `articles` DISABLE KEYS */;
INSERT INTO `articles` VALUES (1,'2025-01-13 10:30:00.000','2026-07-05 22:59:36.184',NULL,'探索光影的奥秘：风光摄影入门指南','风光摄影是记录大自然壮丽景色的一门艺术。要想拍出震撼人心的风光照片，我们需要关注以下几个核心要素：\n\n首先是寻找最合适的光线，比如清晨的黄金时刻或黄昏 of 蓝调时刻，此时的光线柔和且富有色彩变化；其次是合理的构图，多使用三分法则或引导线来增强画面的空间感与层次感；最后是耐心，很多时候一张完美的风光照片需要数小时乃至数天的等待。\n\n让我们一起拿起相机，走进自然，用镜头捕捉那些转瞬即逝的绝美瞬间。','/assets/img/demopic/1.jpg','',2),(2,'2025-02-10 10:30:00.000','2026-07-05 22:59:36.186',NULL,'城市漫步：如何用镜头捕捉街头温度','街头摄影（Street Photography）的魅力在于其真实性与不确定性。当我们穿梭在城市的街头巷尾，每个转角都可能遇到令人心动的画面。\n\n街头摄影不需要昂贵的器材，一部轻便的微单相机甚至是手机，就能让我们轻松融入人群。在拍摄时，要时刻保持敏锐的观察力，捕捉路人的眼神、肢体语言，或是斑驳光影下的城市纹理。尊重被摄者，记录下最真实的市井温情与城市记忆。','/assets/img/demopic/2.jpg','',3),(3,'2025-03-10 10:30:00.000','2026-07-05 22:59:36.187',NULL,'慢下来，去生活：我的山野露营与手冲咖啡日记','在忙碌 of 都市生活中，我们常常渴望寻得一片宁静。这个周末，我驱车前往大山深处，搭建起一顶小小的帐篷。\n\n当日落的余晖洒满山谷，点起一盏微弱的煤油灯，烧一壶山泉水，细细研磨咖啡豆。当热水缓缓注入滤纸，浓郁 of 咖啡香气瞬间在空气中弥漫开来。在星空下，听着虫鸣，喝着温暖的手冲咖啡，这一刻，生活终于慢了下来，所有的焦虑与疲惫都烟消云散。','/assets/img/demopic/3.jpg','',1),(4,'2025-04-07 10:30:00.000','2026-07-05 22:59:36.188',NULL,'极简主义摄影：留白的艺术与视觉诗意','极简主义摄影倡导“少即是多”的创作理念。它通过大量的留白、简洁的线条、单纯的色彩以及强烈对比的几何形状，来营造一种宁静、深邃且富有诗意的画面氛围。\n\n在极简构图中，我们要学会做减法，剥离掉画面中一切冗余的元素，只保留最核心的视觉主体。无论是一棵孤立在雪地中的树，还是地平线上路线掠过的一只飞鸟，都能在广阔的背景中散发出独特的生命力与细碎美。','/assets/img/demopic/4.jpg','',4),(5,'2025-05-05 10:30:00.000','2026-07-05 22:59:36.189',NULL,'人像摄影的心灵沟通：让每一张面孔都说故事','一张优秀的人像摄影作品，不仅能精准记录被摄者的外貌，更能穿透表象，传达其内心世界。拍摄人像的关键在于建立信任与沟通。\n\n在按下快门前，试着与对方聊天，倾听他们的故事，观察他们在不经意间流露出的真实情感。当他们感到放松和舒适时，眼神与表情才会最为自然。无论是沧桑老人的深刻皱纹，还是纯真孩童的灿烂笑容，都是时间刻画在脸上的绝美诗篇。','/assets/img/demopic/5.jpg','',5),(6,'2025-06-02 10:30:00.000','2026-07-05 22:59:36.190',NULL,'雨后的色彩美学：微距镜头下的晶莹世界','一场秋雨过后，大自然仿佛被重新洗涤了一遍。带上微距镜头，你会发现一个平时极易被忽略的微观世界。\n\n花瓣上残留的晶莹雨滴，像是一颗颗天然的珍珠，折射着周围 of 五彩斑斓；叶片上细腻的脉络，在逆光下呈现出生命的韵律。微距摄影需要极大的耐心和对焦点、景深的精确控制。通过极浅的景深，将背景完美虚化，让每一个微小的雨滴都成为画面的主角，美得令人窒息。','/assets/img/demopic/6.jpg','',5),(7,'2025-06-30 10:30:00.000','2026-07-05 22:59:36.191',NULL,'旅途中的瞬间：那些直击心灵的异国风情','旅行的意义，不仅在于观赏风景，更在于体验截然不同的人生与文化。在漫长的旅途中，我曾走过喧嚣的古老集市，拜访过隐秘的山顶村落，也与无数陌生人擦肩而过。\n\n这些旅途中的瞬间，被我用镜头定格下来：是清晨尼泊尔寺庙前鸽子飞起的身影，是土耳其热气球升空时的朝阳，是陌生旅人相视一笑的温暖。这些照片拼贴出世界的多元与美好，也成为了我生命中最珍贵的财富。','/assets/img/demopic/7.jpg','',6),(8,'2025-07-28 10:30:00.000','2026-07-05 22:59:36.192',NULL,'胶片的情怀：用时间沉淀的颗粒与复古质感','在这个数码影像泛滥的时代，胶片摄影却依然散发着独特的魅力。胶片那温暖的色调、迷人的暗角以及颗粒感，带有一种无法被数码滤镜完全复制的温度。\n\n每一次拉动过片扳手、每一次对焦，都充满了仪式感。由于拍摄数量有限，我们不得不放慢速度，更加谨慎、专注地对待每一次快门。当你满怀期待地等待底片冲洗出来的那一刻，那种未知带来的惊喜与感动，是胶片摄影最迷人的地方。','/assets/img/demopic/8.jpg','',1),(9,'2025-08-25 10:30:00.000','2026-07-05 22:59:36.193',NULL,'光影交织的协奏曲：建筑摄影的线条与形式美','建筑是凝固的音乐，而建筑摄影则是用镜头去重新谱写这首乐曲。杰出的建筑师通过钢筋水泥塑造了空间，而摄影师的任务则是利用光影去突出它的线条、质感与量感。\n\n在不同的时间段，阳光以不同的角度照射在建筑物表面，产生千变万化的阴影与反光。我们可以选择清晨的侧逆光来强调立面的纹理，也可以利用局部特写来表现纯粹的几何形式感，用冷暖对比的手法为冰冷的建筑注入情感与灵魂。','/assets/img/demopic/9.jpg','',4),(10,'2025-09-22 10:30:00.000','2026-07-05 22:59:36.194',NULL,'星空之下：追逐银河与浩瀚宇宙的梦想','当我们远离光污染严重的城市，在深夜仰望苍穹，那条横跨天际的璀璨银河总会让人心生敬畏。星空摄影是与黑暗的博弈，也是对未知的探索。\n\n为了拍到完美的星轨或银河，我们需要使用大光圈广角镜头，将相机稳固在三脚架上，使用高感光度进行数十秒 of 曝光。当相机的屏幕上亮起繁星漫天的画面，所有的寒冷与等待在这一刻都值了。那一颗颗遥远的恒星不仅照亮了夜空，也照亮了人类探索宇宙的永恒梦想。','/assets/img/demopic/starry_sky.jpg','',2),(11,'2025-10-20 10:30:00.000','2026-07-05 22:59:36.196',NULL,'建筑的诗篇：现代城市的几何结构之美','走在现代大都市中，林立的摩天大楼常常给我们带来视觉冲击。现代建筑不仅仅是冰冷的玻璃和钢筋，它们是空间几何与光影共舞的结晶。\n\n在拍摄现代建筑时，寻找简洁对称的线条至关重要。利用天空和周围建筑玻璃的反射，我们可以创造出抽象、超现实的几何画面。无论是折弯的螺旋楼梯，还是交汇的立面钢梁，都展现着人类对结构力学与形式美学的不懈探索。它们像是一首首无声的现代几何史诗，回荡在城市的天空下。','/assets/img/demopic/11.jpg','',3),(12,'2025-11-17 10:30:00.000','2026-07-05 22:59:36.198',NULL,'隐秘的角落：寻找那些尚未被游客占领的秘境','当热门景点挤满了手持自拍杆的游人，旅行的真实感往往被消磨殆尽。为了寻找真正的宁静与原始之美，我们需要把目光移向地图上那些不起eg 的隐秘角落。\n\n避开常规路线，去探访密林深处布满青苔的溪谷，或是悬崖边上遗世独立的小山村。在这些地方，时间仿佛静止了，水流潺潺，晨雾轻拂。没有商业化的喧嚣，只有大自然最原始的呼吸。在这里定格的每一帧画面，都带有一种未经雕琢的野性与纯真，带给我们直击心灵的治愈感。','/assets/img/demopic/12.jpg','',6);
/*!40000 ALTER TABLE `articles` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `comments`
--

DROP TABLE IF EXISTS `comments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `comments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `content` text,
  `article_id` bigint unsigned DEFAULT NULL,
  `user_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_comments_deleted_at` (`deleted_at`),
  KEY `fk_comments_user` (`user_id`),
  KEY `fk_articles_comments` (`article_id`),
  CONSTRAINT `fk_articles_comments` FOREIGN KEY (`article_id`) REFERENCES `articles` (`id`),
  CONSTRAINT `fk_comments_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `comments`
--

LOCK TABLES `comments` WRITE;
/*!40000 ALTER TABLE `comments` DISABLE KEYS */;
/*!40000 ALTER TABLE `comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `users`
--

DROP TABLE IF EXISTS `users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `name` longtext,
  `email` longtext,
  `password` longtext,
  `avatar` longtext,
  `introduction` longtext,
  PRIMARY KEY (`id`),
  KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `users`
--

LOCK TABLES `users` WRITE;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
INSERT INTO `users` VALUES (1,'2026-07-05 22:59:36.170','2026-07-05 22:59:36.170',NULL,'王哥','wangge@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','/assets/img/default-img.jpg','一个热爱生活、痴迷光影与手冲咖啡的自由摄影师。用镜头记录每一个温暖的瞬间，分享生活的美好。'),(2,'2026-07-05 22:59:36.178','2026-07-05 22:59:36.178',NULL,'李风','lifeng@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','https://ui-avatars.com/api/?name=Li+Feng&background=4f46e5&color=fff','风光及星空摄影师，视觉中国签约摄影师。终年在世界各地追逐极致的自然奇观与浩瀚星空。'),(3,'2026-07-05 22:59:36.180','2026-07-05 22:59:36.180',NULL,'小雅','xiaoya@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','https://ui-avatars.com/api/?name=Xiao+Ya&background=06b6d4&color=fff','独立纪实摄影师，常年以街头为创作源泉。热爱城市漫步，坚信最动人的故事往往藏在最平凡的日常里。'),(4,'2026-07-05 22:59:36.181','2026-07-05 22:59:36.181',NULL,'张华','zhanghua@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','https://ui-avatars.com/api/?name=Zhang+Hua&background=8b5cf6&color=fff','资深平面设计师，极简美学推崇者。擅长通过摄影剥离喧嚣，在空白与线条中探索宁静的画面。'),(5,'2026-07-05 22:59:36.182','2026-07-05 22:59:36.182',NULL,'陈晨','chenchen@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','https://ui-avatars.com/api/?name=Chen+Chen&background=ec4899&color=fff','人像摄影师兼心理学爱好者。喜欢透过镜头阅读人性的温度，让每一张面孔讲述其背后的深刻往事。'),(6,'2026-07-05 22:59:36.183','2026-07-05 22:59:36.183',NULL,'阿明','aming@example.com','$2a$12$6uyJmo8.8vKSCJ256t8OVOlWlib9xYe8L41haR/638HnxKmWLJCBW','https://ui-avatars.com/api/?name=Ah+Ming&background=f59e0b&color=fff','环球旅行家，行摄撰稿人。已走过50多个国家，专注于用文字与光影记录世界各地的异国风情与人文景观。');
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-07-05 23:12:07
