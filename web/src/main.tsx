import React, { useEffect, useMemo, useState, type CSSProperties } from "react";
import { createRoot } from "react-dom/client";
import { Button, Glass, Sheet, TabBar } from "glisse";
import {
  siAndroid,
  siCloudflare,
  siDeepseek,
  siFishaudio,
  siGithub,
  siGooglegemini,
  siMinimax,
} from "simple-icons";
import "./styles.css";

type Profile = {
  name: string;
  title: string;
  bio: string;
  location?: string;
  url?: string;
};

type Item = {
  id: string;
  kind: "stack" | "ai" | "service" | "subscription" | "hardware";
  name: string;
  icon?: string;
  tagline?: string;
  purpose?: string;
  description?: string;
  url?: string;
  tags?: string[];
  status?: string;
  since?: string;
  price?: string;
  renewal?: string;
  highlight?: boolean;
  draft?: boolean;
};

type SiteData = {
  profile: Profile;
  items: Item[];
  updatedAt: string;
};

const kindOrder: Item["kind"][] = ["ai", "service", "subscription", "hardware"];
const kindNames: Record<Item["kind"], string> = {
  ai: "AI 产品",
  service: "服务",
  subscription: "订阅",
  stack: "技术栈",
  hardware: "设备",
};

const statusNames: Record<string, string> = {
  daily: "每日",
  regular: "常用",
  active: "在用",
  trial: "试用",
  paused: "暂停",
};

const clearCardStyle = {
  borderRadius: 38,
  "--lg-glass-clear": "rgb(255 255 255 / 0.035)",
  "--lg-glass-clear-active": "rgb(255 255 255 / 0.11)",
  "--lg-glass-depth": 0.5,
  "--lg-glass-bend": 1.72,
  "--lg-glass-dispersion": 1.34,
  "--lg-glass-zoom": 1.055,
  "--lg-gain": 1.01,
  "--lg-saturate": 1.1,
  "--lg-rim-shine": 0.56,
  "--lg-edge": "rgb(4 70 85 / 0.11)",
  "--lg-drop": "rgb(5 68 84 / 0.13)",
} as CSSProperties;

const glyph = (d: string) => (
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d={d} />
  </svg>
);

const filterItems = [
  { value: "all", label: "全部", icon: glyph("M12 4a8 8 0 1 0 8 8 8 8 0 0 0-8-8zm-3 8a3 3 0 1 0 3-3") },
  { value: "ai", label: "AI", icon: glyph("m12 4 1.7 4.6L18 10l-4.3 1.4L12 16l-1.7-4.6L6 10l4.3-1.4zM18 16l.8 2.2L21 19l-2.2.8L18 22l-.8-2.2L15 19l2.2-.8z") },
  { value: "service", label: "服务", icon: glyph("M7 18a4 4 0 1 1 .7-7.9 5.5 5.5 0 0 1 10.7 1.7A3.4 3.4 0 0 1 17.5 18z") },
  { value: "wall", label: "订阅", icon: glyph("M7 3v3m10-3v3M5 8h14M6 5h12a1 1 0 0 1 1 1v12a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6a1 1 0 0 1 1-1zm3 8h3v3H9z") },
  { value: "hardware", label: "设备", icon: glyph("M9 7h6v10H9zm1-4h4m-4 18h4") },
];

type SimpleIcon = { path: string; hex: string; title: string };

const bundledIcons: Record<string, SimpleIcon> = {
  android: siAndroid,
  cloudflare: siCloudflare,
  deepseek: siDeepseek,
  fishaudio: siFishaudio,
  github: siGithub,
  googlegemini: siGooglegemini,
  minimax: siMinimax,
};

const defaultIcons: Record<string, string> = {
  devin: "/icons/devin.svg",
  chatgpt: "/icons/chatgpt.svg",
  claude: "claude",
  gemini: "googlegemini",
  deepseek: "deepseek",
  github: "github",
  cloudflare: "cloudflare",
  androidwatch: "android",
};

function iconKey(value: string) {
  return value.trim().toLowerCase().replace(/[^a-z0-9]/g, "");
}

function monogram(name: string) {
  const ascii = name.match(/[A-Za-z]/g)?.slice(0, 2).join("");
  if (ascii) return ascii[0].toUpperCase() + ascii.slice(1).toLowerCase();
  return Array.from(name)[0] || "?";
}

const dropletStyle = {
  width: 38,
  height: 38,
  borderRadius: "50%",
  "--lg-glass-depth": 0.56,
  "--lg-glass-bend": 1.75,
  "--lg-glass-dispersion": 1.45,
  "--lg-glass-zoom": 1.24,
  "--lg-glass-clear": "rgb(255 255 255 / 0.025)",
  "--lg-rim-shine": 0.95,
  "--lg-corner-shape": "round",
} as CSSProperties;


function formatUpdated(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "最近更新";
  return new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "long", day: "numeric" }).format(date);
}

function ProductIcon({ item }: { item: Item }) {
  const [failed, setFailed] = useState(false);
  const explicit = item.icon?.trim() || "";
  const chosen = explicit || defaultIcons[iconKey(item.name)] || "";
  const bundled = bundledIcons[iconKey(chosen)];

  if (bundled) {
    return (
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path fill={`#${bundled.hex}`} d={bundled.path} />
      </svg>
    );
  }

  const lower = chosen.toLowerCase();
  const isURL = /^https?:\/\//.test(chosen) || chosen.startsWith("/");
  const isSlug = chosen === lower && /^[a-z0-9][a-z0-9.-]{1,80}$/.test(lower);
  const src = isURL ? chosen : isSlug ? `https://cdn.simpleicons.org/${lower}` : "";
  if (src && !failed) {
    return <img src={src} alt="" loading="lazy" decoding="async" referrerPolicy="no-referrer" onError={() => setFailed(true)} />;
  }

  const fallback = explicit && !src ? explicit : monogram(item.name);
  return <span className="icon-fallback">{Array.from(fallback).slice(0, 2).join("")}</span>;
}

function ProductCard({ item }: { item: Item }) {
  const purpose = item.purpose || item.description || item.tagline;
  const meta = [item.tagline || item.tags?.[0], item.price, item.renewal]
    .filter((value, index, values): value is string => Boolean(value) && values.indexOf(value) === index)
    .join(" · ");
  const content = (
    <>
      <span className="product-icon" aria-hidden="true"><ProductIcon item={item} /></span>
      <span className="product-copy">
        <span className="product-topline">
          <strong>{item.name}</strong>
          {item.status && <em>{statusNames[item.status] || item.status}</em>}
        </span>
        {purpose && (
          <span className="product-purpose">
            <span className="purpose-label">用途</span>
            <span className="purpose-text">{purpose}</span>
          </span>
        )}
        {meta && <span className="product-meta">{meta}</span>}
      </span>
      {item.url && <span className="product-arrow" aria-hidden="true">↗</span>}
    </>
  );

  return (
    <Glass interactive variant="clear" className="product-card" style={clearCardStyle}>
      {item.url ? (
        <a className="product-link" href={item.url} target="_blank" rel="noopener noreferrer" aria-label={`打开 ${item.name}`}>
          {content}
        </a>
      ) : (
        <div className="product-link">{content}</div>
      )}
    </Glass>
  );
}

function parseDate(value?: string) {
  const raw = value?.trim() || "";
  if (!raw) return null;
  const match = /^(\d{4})[-/](\d{1,2})[-/](\d{1,2})/.exec(raw);
  const date = match
    ? new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]))
    : new Date(raw);
  return Number.isNaN(date.getTime()) ? null : date;
}

function formatShortDate(date: Date) {
  return new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "2-digit", day: "2-digit" }).format(date);
}

function subscriptionInfo(item: Item) {
  const expiry = parseDate(item.renewal);
  const start = parseDate(item.since);
  if (!expiry) {
    return {
      dateLabel: item.renewal?.trim() || "待补充",
      remainingLabel: "补充 ISO 日期后生成进度",
      percent: null,
    };
  }

  const now = new Date();
  const days = Math.ceil((expiry.getTime() - now.getTime()) / 86400000);
  const remainingLabel = days > 0 ? `${days} 天后到期` : days === 0 ? "今天到期" : `已过期 ${Math.abs(days)} 天`;
  let percent: number | null = null;
  if (start && expiry.getTime() > start.getTime()) {
    const elapsed = (now.getTime() - start.getTime()) / (expiry.getTime() - start.getTime());
    percent = Math.max(0, Math.min(100, elapsed * 100));
  }
  return { dateLabel: formatShortDate(expiry), remainingLabel, percent };
}

function SubscriptionCard({ item }: { item: Item }) {
  const purpose = item.purpose || item.description || item.tagline;
  const info = subscriptionInfo(item);
  const meta = [item.tagline || item.tags?.[0], item.price]
    .filter((value, index, values): value is string => Boolean(value) && values.indexOf(value) === index)
    .join(" · ");
  const progressStyle = { width: `${info.percent ?? 10}%` } as CSSProperties;
  const content = (
    <>
      <span className="product-icon" aria-hidden="true"><ProductIcon item={item} /></span>
      <span className="product-copy">
        <span className="product-topline">
          <strong>{item.name}</strong>
          {item.status && <em>{statusNames[item.status] || item.status}</em>}
        </span>
        {purpose && (
          <span className="product-purpose">
            <span className="purpose-label">用途</span>
            <span className="purpose-text">{purpose}</span>
          </span>
        )}
        {meta && <span className="product-meta">{meta}</span>}
        <span className="subscription-expiry">
          <span className="purpose-label">到期</span>
          <span className="expiry-date">{info.dateLabel}</span>
          <em>{info.remainingLabel}</em>
        </span>
        <span
          className={`subscription-progress${info.percent === null ? " is-unknown" : ""}`}
          role="progressbar"
          aria-label={`${item.name} 订阅周期`}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={info.percent === null ? undefined : Math.round(info.percent)}
        >
          <span style={progressStyle} />
        </span>
      </span>
      {item.url && <span className="product-arrow" aria-hidden="true">↗</span>}
    </>
  );

  return (
    <Glass interactive variant="clear" className="product-card subscription-card" style={clearCardStyle}>
      {item.url ? (
        <a className="product-link" href={item.url} target="_blank" rel="noopener noreferrer" aria-label={`打开 ${item.name}`}>
          {content}
        </a>
      ) : (
        <div className="product-link">{content}</div>
      )}
    </Glass>
  );
}

function InkLine() {
  return (
    <svg className="ink-line" viewBox="0 0 280 20" aria-hidden="true">
      <defs>
        <linearGradient id="ink-gradient" x1="0" x2="1">
          <stop offset="0" stopColor="#007e92" stopOpacity="0" />
          <stop offset="0.22" stopColor="#007e92" />
          <stop offset="0.62" stopColor="#2aa8b8" />
          <stop offset="1" stopColor="#d87a45" stopOpacity="0" />
        </linearGradient>
      </defs>
      <path d="M7 12 C 42 5, 77 16, 111 10 S 176 5, 207 11 S 253 15, 273 9" fill="none" stroke="url(#ink-gradient)" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

function App() {
  const [data, setData] = useState<SiteData | null>(null);
  const [error, setError] = useState(false);
  const [filter, setFilter] = useState(() => {
    const tab = new URLSearchParams(window.location.search).get("tab") || "all";
    return filterItems.some((item) => item.value === tab) ? tab : "all";
  });
  const [mcpOpen, setMcpOpen] = useState(false);

  useEffect(() => {
    fetch("/api/data", { headers: { accept: "application/json" } })
      .then((response) => {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(setData)
      .catch(() => setError(true));
  }, []);

  const groups = useMemo(() => {
    const items = (data?.items || []).filter((item) => !item.draft);
    return kindOrder
      .map((kind) => ({ kind, items: items.filter((item) => item.kind === kind) }))
      .filter((group) => group.items.length > 0 && filter !== "wall" && (filter === "all" || filter === group.kind));
  }, [data, filter]);

  const subscriptionItems = useMemo(() => {
    if (filter !== "wall") return [];
    const expiryTime = (item: Item) => parseDate(item.renewal)?.getTime() ?? Number.MAX_SAFE_INTEGER;
    return (data?.items || [])
      .filter((item) => !item.draft)
      .filter((item) => item.kind === "subscription" || Boolean(item.price || item.renewal))
      .sort((a, b) => expiryTime(a) - expiryTime(b));
  }, [data, filter]);

  return (
    <>
      <div className="ambient" aria-hidden="true">
        <img className="ambient-image" src="/liquid-backdrop.webp" alt="" data-glisse-backdrop="" />
      </div>

      <main className="page">
        <header className="profile">
          <div className="avatar-stage">
            <img className="avatar" src="/avatar.webp" alt="Silver 的头像" data-glisse-backdrop="" />
            <Glass variant="clear" className="avatar-drop" style={dropletStyle} aria-hidden="true" />
          </div>
          <h1>{data?.profile.name || "Silver"}</h1>
          <p>{data?.profile.title || "正在使用的产品"}</p>
          <InkLine />
        </header>

        <section className="products" aria-live="polite">
          {!data && !error && <div className="state">正在读取清单…</div>}
          {error && <div className="state">清单暂时没有加载成功。</div>}
          {filter === "wall" ? (
            <section className="kind-group" aria-labelledby="kind-wall">
              <h2 className="kind-heading" id="kind-wall">订阅墙</h2>
              <div className="kind-items">
                {subscriptionItems.map((item) => <SubscriptionCard item={item} key={item.id} />)}
                {data && subscriptionItems.length === 0 && <div className="state">还没有订阅条目。</div>}
              </div>
            </section>
          ) : groups.map((group) => (
            <section className="kind-group" key={group.kind} aria-labelledby={`kind-${group.kind}`}>
              <h2 className="kind-heading" id={`kind-${group.kind}`}>{kindNames[group.kind]}</h2>
              <div className="kind-items">
                {group.items.map((item) => <ProductCard item={item} key={item.id} />)}
              </div>
            </section>
          ))}
        </section>

        <footer className="footer">
          <span>{data ? formatUpdated(data.updatedAt) : "Uses"}</span>
          <Button size="sm" tint="#007e92" onClick={() => setMcpOpen(true)}>MCP 接入</Button>
        </footer>

        <div className="tab-dock">
          <TabBar aria-label="筛选产品类型" items={filterItems} value={filter} onValueChange={setFilter} />
        </div>
      </main>

      <Sheet aria-label="MCP 接入" title="MCP 接入" open={mcpOpen} onOpenChange={setMcpOpen} closeButton>
        <div className="mcp-sheet">
          <p>这个页面由 Go 后端提供私有 MCP 写入接口。公开展示不需要认证；只有持有 Bearer Token 的你和你的 AI 可以修改清单。</p>
          <div className="endpoint">POST /mcp</div>
          <p>可用工具：list_products、add_product、update_product、remove_product、set_profile。</p>
          <Button variant="filled" tint="#007e92" onClick={() => setMcpOpen(false)}>知道了</Button>
        </div>
      </Sheet>
    </>
  );
}

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
