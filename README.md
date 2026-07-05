# Photolog (摄影世界) 📸

一个专为摄影爱好者设计的高颜值、极简现代风的摄影分享与博客系统。本项目基于 Go 语言（Gin 框架）、MySQL 和 GORM 构建，前端采用磨砂玻璃拟物设计（Glassmorphism）、微交互动画及响应式布局，呈现高端杂志般的视觉美感。

---

## 🌟 核心特色与设计美学

* 🍃 **磨砂玻璃悬浮导航栏 (Glassmorphic Navbar)**：半透明模糊背景与页面无缝融合，提供流畅的沉浸式滚动体验。
* 🔍 **展开式交互搜索框**：点击时自动延展宽度并带有流畅的平滑动画。
* 📝 **沉浸式阅读体验**：
  * 页面顶部集成动态 **阅读进度条**，实时指引阅读进度。
  * 卡片圆角微缩放悬浮效果，带来精致的触控/鼠标 hover 反馈。
* 💬 **气泡式评论区**：摒弃传统的单调列表，采用阴影气泡对话卡片设计。
* 🛡️ **双栏式拟物化登录注册页**：
  * **左侧**：深邃质感与渐变相机图标，配以精美胶片颗粒、街头温度、奇境探索 3 大摄影勋章。
  * **右侧**：简约纯白毛玻璃表单，极富现代感。
* 👥 **多用户作者矩阵**：内置了 6 位不同领域的专业摄影师作者角色，文章分布自然，时间线错落有致。

---

## 🛠️ 技术栈

* **后端 (Backend)**: Go (Golang) + Gin Web Framework
* **数据库 (Database)**: MySQL + GORM (内置自动表迁移与数据填充器)
* **前端 (Frontend)**: Vanilla HTML5 / CSS3 (CSS 变量主题化) + Vanilla JavaScript
* **字体 (Typography)**: Google Fonts (`Outfit` & `Noto Sans SC`)
* **图标 (Icons)**: FontAwesome v5

---

## 📂 项目结构

```text
Photolog/
├── assets/                # 静态资源 (CSS, JS, 演示图片, 头像及文档上传)
├── cmd/                   # 命令行入口 (服务启动、迁移、数据填充)
├── config/                # 配置文件 (Yaml 格式)
├── internal/              # 核心业务逻辑 (MVC 架构: 路由、控制器、模型、服务、仓储)
├── pkg/                   # 底层公共组件 (数据库连接、配置解析、HTML模板渲染)
├── main.go                # 程序总入口
├── photolog_backup.sql    # 数据库备份还原 SQL 文件
└── README.md              # 项目说明文档
```

---

## 🚀 快速启动指南

### 1. 克隆与初始化
确保本地已安装 [Go (1.18+)](https://go.dev/) 及 [MySQL](https://www.mysql.com/)，然后将代码放置在您的工作区。

### 2. 配置数据库
修改根目录下 `config/config.yml` 里的数据库连接信息：
```yaml
database:
  username: "your_username"
  password: "your_password"
  host: "127.0.0.1"
  port: "3306"
  database: "whn_blog"
```

### 3. 数据迁移与填充
在根目录下运行以下命令，程序会自动创建数据表并预填 12 篇精选的摄影博客和 6 个作者账号：

```bash
# 1. 自动创建数据库表结构
go run main.go migrate

# 2. 自动载入精美摄影测试数据
go run main.go seed
```

### 4. 运行服务
```bash
# 启动 Web 服务器
go run main.go serve
```
启动成功后，在浏览器中打开：**`http://localhost:8080`** 即可开启您的摄影世界之旅！
