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
	Tagline     string   `json:"tagline,omitempty"`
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
	Tagline     *string   `json:"tagline,omitempty"`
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
	if patch.Tagline != nil {
		cur.Tagline = strings.TrimSpace(*patch.Tagline)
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
	item.Tagline = strings.TrimSpace(item.Tagline)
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
	mk := func(kind, name, tagline, desc, link string, tags []string, status string, highlight bool, order int) Item {
		return Item{ID: newID(kind), Kind: kind, Name: name, Tagline: tagline, Description: desc, URL: link, Tags: tags, Status: status, Highlight: highlight, Order: order, CreatedAt: now, UpdatedAt: now}
	}
	items := []Item{
		mk(KindStack, "Go", "单二进制后端与 CLI 的首选", "低内存、启动快、部署边界清晰；适合把个人项目做成可以长期运行的小服务。", "https://go.dev", []string{"后端", "CLI", "并发"}, "daily", true, 100),
		mk(KindStack, "Kotlin / Compose Multiplatform", "Android 与跨平台界面", "用于手表、手机和跨平台客户端，偏爱声明式 UI 与明确的性能边界。", "https://www.jetbrains.com/compose-multiplatform/", []string{"Android", "UI", "跨平台"}, "daily", true, 96),
		mk(KindStack, "TypeScript", "Web 产品与工具链默认语言", "从交互原型到生产前端，配合类型系统约束复杂状态。", "https://www.typescriptlang.org", []string{"Web", "前端", "工具链"}, "daily", true, 94),
		mk(KindStack, "Rust", "性能敏感模块", "用于图像处理、FFI、缓存与网络请求等需要确定性性能的核心路径。", "https://www.rust-lang.org", []string{"性能", "FFI", "系统"}, "regular", false, 88),
		mk(KindStack, "Vue 3 / Vite", "轻量管理台与控制台", "适合快速构建结构清晰、反馈直接的管理界面。", "https://vuejs.org", []string{"前端", "Console"}, "regular", false, 80),
		mk(KindStack, "SQLite", "个人软件的默认数据库", "嵌入式、可备份、低运维；配合 JSON 快照足够覆盖多数个人项目。", "https://sqlite.org", []string{"数据库", "嵌入式"}, "regular", false, 76),
		mk(KindStack, "Docker", "可复现部署边界", "把运行时、数据目录和启动命令收敛到一个可迁移单元。", "https://www.docker.com", []string{"部署", "容器"}, "regular", false, 72),
		mk(KindAI, "Devin", "AI 软件工程协作者", "用于拆任务、写代码、跑测试、处理 PR 与跨仓库工程协作。", "https://devin.ai", []string{"Coding Agent", "工程协作"}, "daily", true, 100),
		mk(KindAI, "ChatGPT", "通用推理与表达伙伴", "适合快速发散、改写、解释概念和整理复杂想法。", "https://chatgpt.com", []string{"通用", "写作", "推理"}, "daily", false, 92),
		mk(KindAI, "Claude", "长文写作与代码审阅", "常用于细腻表达、架构讨论、代码阅读和第二意见。", "https://claude.ai", []string{"写作", "代码审阅"}, "regular", false, 86),
		mk(KindAI, "Gemini", "多模态与 Google 生态", "用于图片/视频理解、长上下文材料和 Android / Google 生态联动。", "https://gemini.google.com", []string{"多模态", "长上下文"}, "regular", false, 82),
		mk(KindAI, "DeepSeek", "开放模型与自动化实验", "用于低成本推理、机器人实验和自建 AI 工作流。", "https://www.deepseek.com", []string{"开放模型", "自动化"}, "regular", false, 78),
		mk(KindSubscription, "Devin", "工程自动化服务", "把重复性工程任务交给后台会话处理，按任务复杂度使用。", "https://devin.ai", []string{"AI", "工程"}, "active", true, 90),
		mk(KindSubscription, "GitHub", "代码托管与协作中枢", "仓库、PR、CI、Release 与项目管理的主要入口。", "https://github.com", []string{"代码", "CI"}, "active", false, 84),
		mk(KindSubscription, "Cloudflare", "边缘网络与个人基础设施", "DNS、Workers、缓存和轻量服务的常用入口。", "https://www.cloudflare.com", []string{"边缘", "Serverless"}, "active", false, 80),
		mk(KindHardware, "Android Watch", "小屏交互实验场", "用来验证极短路径、即时信息密度和可穿戴设备上的 AI 交互。", "", []string{"Wear OS", "小屏"}, "daily", false, 70),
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
