import React, { useEffect, useMemo, useState, type CSSProperties } from "react";
import { createRoot } from "react-dom/client";
import { Glass, SegmentedControl } from "glisse";
import "glisse/styles.css";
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
  kind: "stack" | "ai" | "subscription" | "hardware";
  name: string;
  tagline?: string;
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

const kindOrder: Item["kind"][] = ["ai", "subscription", "stack", "hardware"];
const kindNames: Record<Item["kind"], string> = {
  ai: "AI 产品",
  subscription: "服务",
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
  borderRadius: 30,
  "--lg-glass-clear": "rgb(255 255 255 / 0.17)",
  "--lg-glass-clear-active": "rgb(255 255 255 / 0.26)",
  "--lg-blur": "2px",
  "--lg-gain": 0.98,
  "--lg-saturate": 1.08,
  "--lg-glass-depth": 0.42,
  "--lg-glass-bend": 1.52,
  "--lg-glass-dispersion": 1.24,
  "--lg-glass-zoom": 1.06,
  "--lg-rim-shine": 0.55,
  "--lg-edge": "rgb(4 70 85 / 0.15)",
  "--lg-drop": "rgb(5 68 84 / 0.15)",
} as CSSProperties;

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

function ProductCard({ item, index }: { item: Item; index: number }) {
  const content = (
    <>
      <span className="product-copy">
        <span className="product-topline">
          <strong>{item.name}</strong>
          {item.status && <em>{statusNames[item.status] || item.status}</em>}
        </span>
        {item.tagline && <span className="product-tagline">{item.tagline}</span>}
        {item.description && <span className="product-description">{item.description}</span>}
        {(item.tags?.length || item.price || item.renewal) && (
          <span className="product-meta">
            {[item.price, item.renewal, ...(item.tags || []).slice(0, 3)].filter(Boolean).join(" · ")}
          </span>
        )}
      </span>
      {item.url && <span className="product-arrow" aria-hidden="true">↗</span>}
    </>
  );

  return (
    <Glass
      interactive
      variant="clear"
      className="product-card"
      style={{ ...clearCardStyle, "--drift": `${(index % 3) - 1}` } as CSSProperties}
    >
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
  const [filter, setFilter] = useState("all");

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
      .filter((group) => group.items.length > 0 && (filter === "all" || filter === group.kind));
  }, [data, filter]);

  return (
    <>
      <div className="ambient" aria-hidden="true">
        <img className="ambient-image" src="/liquid-backdrop.webp" alt="" data-glisse-backdrop="" />
      </div>

      <main className="page">
        <header className="profile">
          <div className="avatar-stage">
            <img className="avatar" src="/avatar.jpg" alt="Silver 的头像" data-glisse-backdrop="" />
            <Glass variant="clear" className="avatar-drop" style={dropletStyle} aria-hidden="true" />
          </div>
          <h1>{data?.profile.name || "Silver"}</h1>
          <p>{data?.profile.title || "正在使用的产品"}</p>
          <InkLine />
          <SegmentedControl
            aria-label="筛选产品类型"
            size="sm"
            value={filter}
            onValueChange={setFilter}
            items={[
              { value: "all", label: "全部" },
              { value: "ai", label: "AI" },
              { value: "subscription", label: "服务" },
              { value: "stack", label: "技术" },
              { value: "hardware", label: "设备" },
            ]}
          />
        </header>

        <section className="products" aria-live="polite">
          {!data && !error && <div className="state">正在读取清单…</div>}
          {error && <div className="state">清单暂时没有加载成功。</div>}
          {groups.map((group) => (
            <section className="kind-group" key={group.kind} aria-labelledby={`kind-${group.kind}`}>
              <h2 className="kind-heading" id={`kind-${group.kind}`}>{kindNames[group.kind]}</h2>
              <div className="kind-items">
                {group.items.map((item, index) => <ProductCard item={item} index={index} key={item.id} />)}
              </div>
            </section>
          ))}
        </section>

        <footer className="footer">
          <span>{data ? formatUpdated(data.updatedAt) : "Uses"}</span>
          <span>Private MCP · Go</span>
        </footer>
      </main>
    </>
  );
}

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
