import React, { useEffect, useMemo, useState, type CSSProperties } from "react";
import { createRoot } from "react-dom/client";
import { Button, Glass, Sheet, TabBar } from "glisse";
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

const glyph = (d: string) => (
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d={d} />
  </svg>
);

const filterItems = [
  { value: "all", label: "全部", icon: glyph("M12 4a8 8 0 1 0 8 8 8 8 0 0 0-8-8zm-3 8a3 3 0 1 0 3-3") },
  { value: "ai", label: "AI", icon: glyph("m12 4 1.7 4.6L18 10l-4.3 1.4L12 16l-1.7-4.6L6 10l4.3-1.4zM18 16l.8 2.2L21 19l-2.2.8L18 22l-.8-2.2L15 19l2.2-.8z") },
  { value: "subscription", label: "服务", icon: glyph("M7 18a4 4 0 1 1 .7-7.9 5.5 5.5 0 0 1 10.7 1.7A3.4 3.4 0 0 1 17.5 18z") },
  { value: "stack", label: "技术", icon: glyph("m8 8-4 4 4 4m8-8 4 4-4 4M14 5l-4 14") },
  { value: "hardware", label: "设备", icon: glyph("M9 7h6v10H9zm1-4h4m-4 18h4") },
];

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

function monogram(name: string) {
  const ascii = name.match(/[A-Za-z]/g)?.slice(0, 2).join("");
  return (ascii || Array.from(name)[0] || "?").toUpperCase();
}

function formatUpdated(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "最近更新";
  return new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "long", day: "numeric" }).format(date);
}

function ProductCard({ item, index }: { item: Item; index: number }) {
  const size = [58, 68, 54, 63][index % 4];
  const open = () => {
    if (item.url) window.open(item.url, "_blank", "noopener,noreferrer");
  };
  const copy = (
    <>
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
    </>
  );

  return (
    <div className="product-row">
      <Glass
        interactive={Boolean(item.url)}
        variant="clear"
        className="product-drop"
        role={item.url ? "link" : undefined}
        tabIndex={item.url ? 0 : undefined}
        aria-label={item.url ? `打开 ${item.name}` : undefined}
        aria-hidden={item.url ? undefined : true}
        style={{
          width: size,
          height: size,
          borderRadius: "50%",
          "--lg-corner-shape": "round",
          "--lg-glass-depth": 0.58,
          "--lg-glass-bend": 1.82,
          "--lg-glass-dispersion": 1.48,
          "--lg-glass-zoom": 1.22,
          "--lg-glass-clear": "transparent",
          "--lg-glass-clear-active": "rgb(255 255 255 / 0.08)",
          "--lg-rim-shine": 0.68,
          "--lg-edge": "rgb(4 70 85 / 0.05)",
        } as CSSProperties}
        onClick={open}
        onKeyDown={(event) => {
          if (!item.url || (event.key !== "Enter" && event.key !== " ")) return;
          event.preventDefault();
          open();
        }}
      >
        <span className="drop-letter" aria-hidden="true">{monogram(item.name)}</span>
      </Glass>
      {item.url ? (
        <a className="product-copy product-link" href={item.url} target="_blank" rel="noopener noreferrer">
          {copy}
        </a>
      ) : (
        <div className="product-copy">{copy}</div>
      )}
    </div>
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
