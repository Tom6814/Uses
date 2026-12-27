package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	KindStack        = "stack"
	KindAI           = "ai"
	KindSubscription = "subscription"
	KindHardware     = "hardware"
)

var validKinds = map[string]bool{
	KindStack:        true,
	KindAI:           true,
	KindSubscription: true,
	KindHardware:     true,
}

type Profile struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	Bio      string `json:"bio"`
	Location string `json:"location,omitempty"`
	URL      string `json:"url,omitempty"`
}

type Item struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon,omitempty"`
	Tagline     string   `json:"tagline,omitempty"`
	Purpose     string   `json:"purpose,omitempty"`
	Description string   `json:"description,omitempty"`
	URL         string   `json:"url,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Status      string   `json:"status,omitempty"`
	Since       string   `json:"since,omitempty"`
	Price       string   `json:"price,omitempty"`
	Renewal     string   `json:"renewal,omitempty"`
	Highlight   bool     `json:"highlight,omitempty"`
	Draft       bool     `json:"draft,omitempty"`
	Order       int      `json:"order,omitempty"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

type ItemPatch struct {
	Kind        *string   `json:"kind,omitempty"`
	Name        *string   `json:"name,omitempty"`
	Icon        *string   `json:"icon,omitempty"`
	Tagline     *string   `json:"tagline,omitempty"`
	Purpose     *string   `json:"purpose,omitempty"`
	Description *string   `json:"description,omitempty"`
	URL         *string   `json:"url,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	Status      *string   `json:"status,omitempty"`
	Since       *string   `json:"since,omitempty"`
	Price       *string   `json:"price,omitempty"`
	Renewal     *string   `json:"renewal,omitempty"`
	Highlight   *bool     `json:"highlight,omitempty"`
	Draft       *bool     `json:"draft,omitempty"`
	Order       *int      `json:"order,omitempty"`
}

type SiteData struct {
	Profile   Profile `json:"profile"`
	Items     []Item  `json:"items"`
	UpdatedAt string  `json:"updatedAt"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data SiteData
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.data = seedData()
		return s.saveLocked()
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return fmt.Errorf("parse %s: %w", s.path, err)
	}
	if s.data.Items == nil {
		s.data.Items = []Item{}
	}
	return nil
}

func (s *Store) Snapshot() SiteData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, _ := json.Marshal(s.data)
	var out SiteData
	_ = json.Unmarshal(b, &out)
	return out
}

func (s *Store) SetProfile(p Profile) (SiteData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(p.Name) == "" {
		return SiteData{}, errors.New("profile.name is required")
	}
	s.data.Profile = p
	s.touchLocked()
	return s.data, s.saveLocked()
}

func (s *Store) Add(item Item) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := normalizeItem(&item); err != nil {
		return Item{}, err
	}
	if s.findIndexLocked(item.ID, item.Name) >= 0 {
		return Item{}, fmt.Errorf("%q already exists", item.Name)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	item.ID = newID(item.Kind)
	item.CreatedAt = now
	item.UpdatedAt = now
	s.data.Items = append(s.data.Items, item)
	s.sortLocked()
	s.touchLocked()
	return item, s.saveLocked()
}

func (s *Store) Update(selector string, patch ItemPatch) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.findIndexLocked(selector, selector)
	if idx < 0 {
		return Item{}, fmt.Errorf("item %q not found", selector)
	}
	cur := s.data.Items[idx]
	if patch.Kind != nil {
		kind := strings.ToLower(strings.TrimSpace(*patch.Kind))
		if !validKinds[kind] {
			return Item{}, fmt.Errorf("kind must be one of stack, ai, subscription, hardware")
		}
		cur.Kind = kind
	}
	if patch.Name != nil {
		cur.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Icon != nil {
		icon, err := normalizeIcon(*patch.Icon)
		if err != nil {
			return Item{}, err
		}
		cur.Icon = icon
	}
	if patch.Tagline != nil {
		cur.Tagline = strings.TrimSpace(*patch.Tagline)
	}
	if patch.Purpose != nil {
		cur.Purpose = strings.TrimSpace(*patch.Purpose)
	}
	if patch.Description != nil {
		cur.Description = strings.TrimSpace(*patch.Description)
	}
	if patch.URL != nil {
		u := strings.TrimSpace(*patch.URL)
		if u != "" {
			if err := validateURL(u); err != nil {
				return Item{}, err
			}
		}
		cur.URL = u
	}
	if patch.Tags != nil {
		cur.Tags = cleanStrings(*patch.Tags)
	}
	if patch.Status != nil {
		cur.Status = strings.TrimSpace(*patch.Status)
	}
	if patch.Since != nil {
		cur.Since = strings.TrimSpace(*patch.Since)
	}
	if patch.Price != nil {
		cur.Price = strings.TrimSpace(*patch.Price)
	}
	if patch.Renewal != nil {
		cur.Renewal = strings.TrimSpace(*patch.Renewal)
	}
	if patch.Highlight != nil {
		cur.Highlight = *patch.Highlight
	}
	if patch.Draft != nil {
		cur.Draft = *patch.Draft
	}
	if patch.Order != nil {
		cur.Order = *patch.Order
	}
	if strings.TrimSpace(cur.Name) == "" {
		return Item{}, errors.New("name cannot be empty")
	}
	cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data.Items[idx] = cur
	s.sortLocked()
	s.touchLocked()
	return cur, s.saveLocked()
}

func (s *Store) Delete(selector string) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.findIndexLocked(selector, selector)
	if idx < 0 {
		return Item{}, fmt.Errorf("item %q not found", selector)
	}
	item := s.data.Items[idx]
	s.data.Items = append(s.data.Items[:idx], s.data.Items[idx+1:]...)
	s.touchLocked()
	return item, s.saveLocked()
}

func (s *Store) findIndexLocked(id, name string) int {
	id = strings.TrimSpace(strings.ToLower(id))
	name = strings.TrimSpace(strings.ToLower(name))
	for i, item := range s.data.Items {
		if id != "" && strings.ToLower(item.ID) == id {
			return i
		}
		if name != "" && strings.EqualFold(item.Name, name) {
			return i
		}
	}
	return -1
}

func normalizeItem(item *Item) error {
	item.Kind = strings.ToLower(strings.TrimSpace(item.Kind))
	item.Name = strings.TrimSpace(item.Name)
	var err error
	item.Icon, err = normalizeIcon(item.Icon)
	if err != nil {
		return err
	}
	item.Tagline = strings.TrimSpace(item.Tagline)
	item.Purpose = strings.TrimSpace(item.Purpose)
	item.Description = strings.TrimSpace(item.Description)
	item.URL = strings.TrimSpace(item.URL)
	item.Status = strings.TrimSpace(item.Status)
	item.Since = strings.TrimSpace(item.Since)
	item.Price = strings.TrimSpace(item.Price)
	item.Renewal = strings.TrimSpace(item.Renewal)
	item.Tags = cleanStrings(item.Tags)
	if item.Name == "" {
		return errors.New("name is required")
	}
	if len(item.Name) > 120 {
		return errors.New("name is too long")
	}
	if len(item.Purpose) > 180 {
		return errors.New("purpose is too long")
	}
	if !validKinds[item.Kind] {
		return fmt.Errorf("kind must be one of stack, ai, subscription, hardware")
	}
	if item.URL != "" {
		if err := validateURL(item.URL); err != nil {
			return err
		}
	}
	return nil
}

func normalizeIcon(raw string) (string, error) {
	icon := strings.TrimSpace(raw)
	if icon == "" {
		return "", nil
	}
	if len(icon) > 300 {
		return "", errors.New("icon is too long")
	}
	if strings.ContainsAny(icon, "\r\n\t") {
		return "", errors.New("icon must be one line")
	}
	if strings.HasPrefix(icon, "http://") || strings.HasPrefix(icon, "https://") {
		if err := validateURL(icon); err != nil {
			return "", errors.New("icon url must be an absolute http(s) URL")
		}
	}
	return icon, nil
}

func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("url must be an absolute http(s) URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url must use http or https")
	}
	return nil
}

func cleanStrings(in []string) []string {
	if in == nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || seen[strings.ToLower(v)] || len(out) >= 12 {
			continue
		}
		seen[strings.ToLower(v)] = true
		if len(v) > 40 {
			v = v[:40]
		}
		out = append(out, v)
	}
	return out
}

func (s *Store) sortLocked() {
	sort.SliceStable(s.data.Items, func(i, j int) bool {
		a, b := s.data.Items[i], s.data.Items[j]
		if a.Order != b.Order {
			return a.Order > b.Order
		}
		if a.Highlight != b.Highlight {
			return a.Highlight
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
}

func (s *Store) touchLocked() {
	s.data.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func newID(kind string) string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%s-%d", kind, time.Now().UnixNano())
	}
	return kind + "-" + hex.EncodeToString(buf)
}

func tokenOrFile(path string) (string, error) {
	if v := strings.TrimSpace(os.Getenv("ADMIN_TOKEN")); v != "" {
		return v, nil
	}
	if b, err := os.ReadFile(path); err == nil {
		if v := strings.TrimSpace(string(b)); v != "" {
			return v, nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

func seedData() SiteData {
	now := time.Now().UTC().Format(time.RFC3339)
	mk := func(kind, name, icon, tagline, purpose, desc, link string, tags []string, status string, highlight bool, order int) Item {
		return Item{ID: newID(kind), Kind: kind, Name: name, Icon: icon, Tagline: tagline, Purpose: purpose, Description: desc, URL: link, Tags: tags, Status: status, Highlight: highlight, Order: order, CreatedAt: now, UpdatedAt: now}
	}
	items := []Item{
		mk(KindStack, "Go", "go", "单二进制后端与 CLI 的首选", "写小型后端、CLI 和长期运行的个人服务", "低内存、启动快、部署边界清晰；适合把个人项目做成可以长期运行的小服务。", "https://go.dev", []string{"后端", "CLI", "并发"}, "daily", true, 100),
		mk(KindStack, "Kotlin / Compose Multiplatform", "kotlin", "Android 与跨平台界面", "做 Android、手表和跨平台界面", "用于手表、手机和跨平台客户端，偏爱声明式 UI 与明确的性能边界。", "https://www.jetbrains.com/compose-multiplatform/", []string{"Android", "UI", "跨平台"}, "daily", true, 96),
		mk(KindStack, "TypeScript", "typescript", "Web 产品与工具链默认语言", "写 Web 前端、交互原型和工具链", "从交互原型到生产前端，配合类型系统约束复杂状态。", "https://www.typescriptlang.org", []string{"Web", "前端", "工具链"}, "daily", true, 94),
		mk(KindStack, "Rust", "rust", "性能敏感模块", "处理图像、FFI 和确定性性能路径", "用于图像处理、FFI、缓存与网络请求等需要确定性性能的核心路径。", "https://www.rust-lang.org", []string{"性能", "FFI", "系统"}, "regular", false, 88),
		mk(KindStack, "Vue 3 / Vite", "vuedotjs", "轻量管理台与控制台", "快速做结构清晰的管理界面", "适合快速构建结构清晰、反馈直接的管理界面。", "https://vuejs.org", []string{"前端", "Console"}, "regular", false, 80),
		mk(KindStack, "SQLite", "sqlite", "个人软件的默认数据库", "存个人项目数据和可备份快照", "嵌入式、可备份、低运维；配合 JSON 快照足够覆盖多数个人项目。", "https://sqlite.org", []string{"数据库", "嵌入式"}, "regular", false, 76),
		mk(KindStack, "Docker", "docker", "可复现部署边界", "封装可复现、可迁移的部署单元", "把运行时、数据目录和启动命令收敛到一个可迁移单元。", "https://www.docker.com", []string{"部署", "容器"}, "regular", false, 72),
		mk(KindAI, "Devin", "/icons/devin.svg", "AI 软件工程协作者", "拆工程任务、写代码、跑测试、处理 PR", "用于拆任务、写代码、跑测试、处理 PR 与跨仓库工程协作。", "https://devin.ai", []string{"Coding Agent", "工程协作"}, "daily", true, 100),
		mk(KindAI, "ChatGPT", "/icons/chatgpt.svg", "通用推理与表达伙伴", "讨论想法、思考自身、深入探究、生成图片", "适合快速发散、改写、解释概念和整理复杂想法。", "https://chatgpt.com", []string{"通用", "写作", "推理"}, "daily", false, 92),
		mk(KindAI, "Gemini", "googlegemini", "多模态与 Google 生态", "发展思维、大胆探索", "用于图片/视频理解、长上下文材料和 Android / Google 生态联动。", "https://gemini.google.com", []string{"多模态", "长上下文"}, "regular", false, 82),
		mk(KindAI, "DeepSeek", "deepseek", "开放模型与自动化实验", "做低成本推理和自建 AI 工作流实验", "用于低成本推理、机器人实验和自建 AI 工作流。", "https://www.deepseek.com", []string{"开放模型", "自动化"}, "regular", false, 78),
		mk(KindAI, "Fish Audio", "fishaudio", "声音克隆与语音合成平台", "克隆声音、生成多语言配音和语音素材", "用短录音创建声音克隆，并通过 Web 或 API 生成语音。", "https://fish.audio", []string{"声音克隆", "TTS"}, "regular", false, 74),
		mk(KindAI, "Fish AI", "fishaudio", "实时语音代理平台", "搭建、测试和部署实时 voice agent", "用于构建电话和网页上的实时语音代理，支持知识库、工具和监控。", "https://fish.ai", []string{"Voice Agent", "实时语音"}, "regular", false, 73),
		mk(KindAI, "MiniMax Code", "minimax", "AI 编码与工作代理", "快速验证小创意", "连接本地文件、终端和浏览器，把编码、资料整理和小型原型快速做成可验证结果。", "https://code.minimax.io/about", []string{"Coding Agent", "原型"}, "regular", false, 72),
		mk(KindAI, "Alma", "/icons/alma.webp", "优秀的 agent harness 与 herdr 客户端", "集中管理 coding agent，并随时回应它们的请求", "支持多模型、MCP、内置浏览器和本地记忆，也能作为 herdr 的跨平台 GUI。", "https://alma.now", []string{"Agent", "herdr"}, "regular", false, 71),
		mk(KindAI, "OpenUncensored", "/icons/openuncensored.svg", "对大陆最友好的uncensored router", "用于网络安全与色色", "一个 OpenAI 兼容 API，聚合 abliterated / uncensored 模型并按质量、速度、成本路由。", "https://openuncensored.com", []string{"Uncensored", "Model Router"}, "regular", false, 70),
		mk(KindAI, "Grok", "/icons/grok.webp", "xAI 的 AI 助手", "涩涩用", "xAI 的通用对话与多模态助手。", "https://grok.com", []string{"xAI", "多模态"}, "regular", false, 69),
		mk(KindSubscription, "GitHub", "github", "代码托管与协作中枢", "托管仓库、PR、CI、Release 和项目协作", "仓库、PR、CI、Release 与项目管理的主要入口。", "https://github.com", []string{"代码", "CI"}, "active", false, 84),
		mk(KindSubscription, "Mitce.io", "/icons/mitce.webp", "低成本优质节点提供商", "使用极致性价比的家宽和优质节点", "提供个人/家庭订阅、家宽与多地区节点，适合低成本日常网络访问。", "https://www.mitce.io", []string{"家宽", "节点"}, "active", false, 82),
		mk(KindSubscription, "EdgeOne Pages", "/icons/edgeone.webp", "大陆最强 Serverless", "托管面向大陆用户的 Serverless 页面和函数", "腾讯云边缘/云函数、静态托管和全栈应用部署平台，适合大陆访问加速。", "https://edgeone.cloud.tencent.com/pages/", []string{"Serverless", "边缘函数"}, "active", false, 81),
		mk(KindSubscription, "Cloudflare", "cloudflare", "边缘网络与个人基础设施", "管 DNS、边缘缓存和轻量服务", "DNS、Workers、缓存和轻量服务的常用入口。", "https://www.cloudflare.com", []string{"边缘", "Serverless"}, "active", false, 80),
		mk(KindHardware, "Android Watch", "android", "小屏交互实验场", "验证小屏信息密度和可穿戴 AI 交互", "用来验证极短路径、即时信息密度和可穿戴设备上的 AI 交互。", "", []string{"Wear OS", "小屏"}, "daily", false, 70),
	}
	return SiteData{
		Profile: Profile{
			Name:     "Silver",
			Title:    "Independent builder · Android / AI / Go",
			Bio:      "把工具当作长期合作关系：选择那些能减少摩擦、保留控制权、并陪我做完整作品的技术。",
			Location: "China",
			URL:      "https://github.com/Tom6814",
		},
		Items:     items,
		UpdatedAt: now,
	}
}
