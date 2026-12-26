import React, { useEffect, useMemo, useState } from "react";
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
  subscription: "订阅服务",
  stack: "技术栈",
  hardware: "设备",
};

const statusNames: Record<string, string> = {
  daily: "每日",
  regular: "常用",
  active: "活跃",
  trial: "试用",
  paused: "暂停",
};

function monogram(name: string) {
  const ascii = name.match(/[A-Za-z]/g)?.slice(0, 2).join("");
  return (ascii || Array.from(name)[0] || "?").toUpperCase();
}

function formatUpdated(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "最近更新";
  return new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "long", day: "numeric" }).format(date);
}

function ProductCard({ item }: { item: Item }) {
  const card = (
    <>
      <span className="product-icon" aria-hidden="true">{monogram(item.name)}</span>
      <span className="product-copy">
        <span className="product-topline">
          <strong>{item.name}</strong>
          {item.status && <em>{statusNames[item.status] || item.status}</em>}
        </span>
        {item.tagline && <span className="product-tagline">{item.tagline}</span>}
        {item.description && <span className="product-description">{item.description}</span>}
        {(item.tags?.length || item.price || item.renewal) && (
          <span className="product-meta">
            {item.price && <span>{item.price}</span>}
            {item.renewal && <span>{item.renewal}</span>}
            {item.tags?.slice(0, 4).map((tag) => <span key={tag}>{tag}</span>)}
          </span>
        )}
      </span>
      {item.url && <span className="product-arrow" aria-hidden="true">↗</span>}
    </>
  );

  return (
    <Glass interactive variant="regular" className="product-card" style={{ borderRadius: 28 }}>
      {item.url ? (
        <a className="product-link" href={item.url} target="_blank" rel="noopener noreferrer" aria-label={`打开 ${item.name}`}>
          {card}
        </a>
      ) : (
        <div className="product-link">{card}</div>
      )}
    </Glass>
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
        <img className="ambient-image" src="/avatar.jpg" alt="" data-glisse-backdrop="" />
        <div className="ambient-wash" />
        <div className="ambient-noise" />
      </div>

      <main className="page">
        <header className="profile">
          <div className="avatar-stage">
            <img className="avatar" src="/avatar.jpg" alt="Silver 的头像" data-glisse-backdrop="" />
          </div>
          <h1>{data?.profile.name || "Silver"}</h1>
          <p>{data?.profile.title || "正在使用的产品"}</p>
          <div className="profile-rule" aria-hidden="true" />
          <SegmentedControl
            aria-label="筛选产品类型"
            size="sm"
            value={filter}
            onValueChange={setFilter}
            items={[
              { value: "all", label: "全部" },
              { value: "ai", label: "AI" },
              { value: "subscription", label: "订阅" },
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
              <div className="kind-heading" id={`kind-${group.kind}`}>
                <span>{kindNames[group.kind]}</span>
                <i aria-hidden="true" />
              </div>
              <div className="kind-items">
                {group.items.map((item) => <ProductCard item={item} key={item.id} />)}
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
