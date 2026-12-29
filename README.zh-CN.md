# Homepage-lite

[English](README.md) | 简体中文

一个轻量级的、由 Go 驱动的主页仪表盘，用于管理和监控你的家庭实验室（Homelab）服务与书签。基于现代 Web 技术构建，支持实时更新。

[![Homepage-lite 截图](Screenshots/2025-11-07-113340_hyprshot.png)](GALLERY.md)

更多截图请查看[图集](GALLERY.md)。

## 功能特性

- **服务监控**
  - 实时状态检测
  - 每 30 秒自动刷新
  - 可视化状态指示（UP/DOWN）
  - 同时支持 Iconify 图标和自定义 PNG 图标

- **书签管理**
  - 按分组整理
  - 快速访问常用链接
  - 支持自定义缩写
  - 灵活布局（侧边栏或底部）

- **系统指标**
  - CPU 负载监控
  - 内存使用跟踪
  - 磁盘使用跟踪
  - 通过 Server-Sent Events 实时更新

- **现代化 UI**
  - 响应式 flexbox 布局，针对移动端优化
  - 多主题支持（Default、Catppuccin Latte、Tokyo Night、Nord、Dracula、Gruvbox）
  - 每个主题可自定义背景图片
  - 通过 JavaScript 实现实时更新
  - 集成 Iconify 图标
  - 配置变更时通过 Server-Sent Events 自动重载页面
  - 支持键盘导航的搜索功能
  - 布局切换器（侧边栏/底部），移动端友好的页脚

- **轻量化设计**
  - 生产模式下仅为单个 9MB 二进制文件
  - 内存占用低，约 25MB RAM

## 安装

Linux（x86/ARM64）、Windows 和 macOS 的预编译二进制文件可从 [GitHub Releases 页面](https://github.com/jkerdreux-imt/homepage-lite/releases)下载。

1. 克隆仓库：
   ```bash
   git clone ssh://git@git.home/jkx/homepage-lite.git
   cd homepage-lite
   ```

2. 构建并运行：
   ```bash
   make build
   ./homepage-lite
   ```

3. 安装：
   ```bash
   make install
   sudo vim /opt/homepage-lite/config.yaml  # 根据需要编辑配置
   sudo systemctl start homepage-lite
   sudo systemctl enable homepage-lite
   ```

## Docker

Homepage-lite 在 GitHub Container Registry 上提供了 Docker 镜像。

1. 确保你已准备好 `config.yaml` 文件（参见下方的配置说明）。

2. 在同一目录下创建 `docker-compose.yml` 文件：

   ```yaml
   services:
     homepage-lite:
       image: ghcr.io/jkerdreux-imt/homepage-lite:latest
       ports:
         - "8888:8888"
       volumes:
         - /path/to/your/config/folder/:/app/config/
       restart: unless-stopped
   ```

3. 启动容器：

   ```bash
   docker-compose up -d
   ```

应用将在 `http://localhost:8888` 上可用。

## 配置

配置通过 `config.yaml` 文件管理。示例结构：

```yaml
services:
  - group: Home
    items:
      - name: Home Assistant
        url: https://homeassistant.local:8123
        description: Home automation
        icon: home-assistant.png

      - name: Dockge
        url: http://192.168.1.10:5001/
        description: Dockge
        icon: mdi-docker

bookmarks:
  - group: Developer
    items:
      - name: GitHub
        url: https://github.com
        abbr: GH

settings:
  theme: default
  title: My Homelab
  port: 8888

# 配置变更会被自动检测，并触发页面重载。
```

## 主题

Homepage-lite 支持多个内置主题，并配有自定义背景图片：

- **Default**：深色主题，都市风格
- **Catppuccin Latte**：浅色主题，柔和色调
- **Tokyo Night**：深蓝色主题，城镇夜灯
- **Nord**：冷色北欧主题，冬日森林
- **Dracula**：紫色宇宙主题
- **Gruvbox**：温暖的复古主题

主题可通过页脚选择器切换，并保存在 localStorage 中。

## 开发

- 基于 Go 1.25.1+ 构建
- 使用原生 JavaScript 实现动态更新
- 使用 Iconify 渲染图标
- 基于模板的 HTML 渲染
- 基于 Flexbox 的响应式布局，移动优先
- 使用 CSS 自定义属性实现主题化
- 使用 Server-Sent Events 实现实时更新

## 许可证

详情请查看 [LICENSE](LICENSE)。
