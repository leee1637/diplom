import React, {
  FormEvent,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";
import { createRoot } from "react-dom/client";
import {
  Activity,
  ArrowRight,
  Check,
  ClipboardList,
  LogOut,
  Plus,
  RefreshCw,
  Search,
  Settings2,
  ShieldCheck,
  Sparkles,
  Ticket,
  Users,
  X,
} from "lucide-react";
import "./styles.css";

type User = {
  id: string;
  organizationId: string;
  email: string;
  fullName: string;
  role: string;
};
type TicketItem = {
  id: string;
  reporterId: string;
  title: string;
  description: string;
  steps: string;
  expectedResult: string;
  actualResult: string;
  environment: string;
  category?: string;
  recommendedCategory?: string;
  recommendedQueue?: string;
  aiSummary?: string;
  fallbackReason?: string;
  status: string;
  createdAt: string;
  updatedAt: string;
};
type UserForm = {
  email: string;
  fullName: string;
  password: string;
  role: string;
};
const API = "/api/v1";
async function copyText(value: string) {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(value);
      return true;
    } catch {}
  }
  const field = document.createElement("textarea");
  field.value = value;
  field.style.position = "fixed";
  field.style.opacity = "0";
  document.body.appendChild(field);
  field.select();
  const copied = document.execCommand("copy");
  field.remove();
  return copied;
}
async function request<T>(
  path: string,
  token: string | undefined,
  init: RequestInit = {},
): Promise<T> {
  const res = await fetch(API + path, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...init.headers,
    },
  });
  if (!res.ok) {
    let msg = `Ошибка ${res.status}`;
    try {
      msg = (await res.json()).error || msg;
    } catch {}
    throw new Error(msg);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}
const statusNames: Record<string, string> = {
  new: "Новое",
  in_queue: "В очереди",
  in_progress: "В работе",
  waiting_reporter: "Ожидает сотрудника",
  resolved: "Решено",
  closed: "Закрыто",
};
const nextStatuses: Record<string, string[]> = {
  new: ["in_queue"],
  in_queue: ["in_progress"],
  in_progress: ["waiting_reporter", "resolved", "in_queue"],
  waiting_reporter: ["in_progress", "in_queue"],
  resolved: ["closed", "in_queue"],
  closed: [],
};
const roleNames: Record<string, string> = {
  employee: "Сотрудник",
  specialist: "Специалист",
  manager: "Руководитель",
  admin: "Администратор",
};
const fallbackNames: Record<string, string> = {
  provider_error_or_unavailable: "ИИ сейчас недоступен",
  invalid_or_unknown_recommendation: "ИИ вернул неподходящую рекомендацию",
};
const categoryNames: Record<string, string> = {
  equipment: "Оборудование",
  network: "Сеть и VPN",
  accounts: "Учётные записи",
  software: "Программы",
  internal_web: "Внутренний веб-сервис",
  collaboration: "Почта и совместная работа",
  other: "Прочее",
};
function Login({
  onLogin,
}: {
  onLogin: (token: string, user: User, organizationSlug: string) => void;
}) {
  const [org, setOrg] = useState("demo"),
    [email, setEmail] = useState("admin@example.local"),
    [password, setPassword] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  async function submit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const data = await request<{ token: string; user: User }>(
        "/auth/login",
        undefined,
        {
          method: "POST",
          body: JSON.stringify({ organizationSlug: org, email, password }),
        },
      );
      onLogin(data.token, data.user, org.trim());
    } catch (x) {
      setError((x as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <main className="login-page">
      <div className="login-art">
        <div className="brand">
          <div className="brand-icon">
            <Activity size={21} />
          </div>
          <span>БагКонтур</span>
        </div>
        <div className="art-copy">
          <span className="eyebrow">IT SUPPORT WORKSPACE</span>
          <h1>
            Проблема —<br />
            это начало
            <br />
            решения.
          </h1>
          <p>
            Обращения, контекст и решения команды — в одном рабочем
            пространстве.
          </p>
          <div className="art-ornament">
            <div className="orbit o1" />
            <div className="orbit o2" />
            <div className="orbit o3" />
            <div className="core">
              <Activity size={27} />
            </div>
          </div>
        </div>
        <div className="art-footer">Внутренняя техническая поддержка</div>
      </div>
      <section className="login-side">
        <form className="login-form" onSubmit={submit}>
          <div className="mobile-brand">
            <div className="brand-icon">
              <Activity size={20} />
            </div>{" "}
            БагКонтур
          </div>
          <span className="eyebrow">ДОБРО ПОЖАЛОВАТЬ</span>
          <h2>Войдите в систему</h2>
          <p className="muted">Введите данные своей организации</p>
          <label>
            Код организации (slug)
            <input
              value={org}
              onChange={(e) => setOrg(e.target.value)}
              placeholder="Например, demo"
              required
            />
            <small className="field-note">Код задаётся при создании организации. Для демо-организации это <code>demo</code>.</small>
          </label>
          <label>
            Рабочая почта
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="name@company.ru"
              required
            />
          </label>
          <label>
            Пароль
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Не менее 10 символов"
              required
            />
          </label>
          {error && <div className="error-box">{error}</div>}
          <button className="primary wide" disabled={busy}>
            {busy ? "Входим…" : "Войти"} <ArrowRight size={17} />
          </button>
          <div className="login-hint">
            <ShieldCheck size={16} /> Доступ выдаёт администратор организации
          </div>
        </form>
        <div className="login-bottom">
          © 2026 БагКонтур <span>Безопасное рабочее пространство</span>
        </div>
      </section>
    </main>
  );
}
function App() {
  const [token, setToken] = useState(localStorage.getItem("token") || ""),
    [user, setUser] = useState<User | null>(null),
    [orgSlug, setOrgSlug] = useState(localStorage.getItem("orgSlug") || ""),
    [tickets, setTickets] = useState<TicketItem[]>([]),
    [users, setUsers] = useState<User[]>([]),
    [selectedTicket, setSelectedTicket] = useState<TicketItem | null>(null),
    [loading, setLoading] = useState(true),
    [error, setError] = useState(""),
    [tab, setTab] = useState<"tickets" | "users" | "analytics" | "settings">(
      "tickets",
    ),
    [apiStatus, setApiStatus] = useState<"checking" | "online" | "offline">(
      "checking",
    ),
    [usersLoading, setUsersLoading] = useState(false),
    [query, setQuery] = useState(""),
    [filter, setFilter] = useState("all"),
    [showNew, setShowNew] = useState(false),
    [showUser, setShowUser] = useState(false),
    [notice, setNotice] = useState("");
  const refresh = useCallback(
    async (t = token) => {
      if (!t) return;
      setLoading(true);
      try {
        const [me, list] = await Promise.all([
          request<User>("/me", t),
          request<TicketItem[]>("/tickets", t),
        ]);
        setTickets(list);
        setUser(me);
        setError("");
      } catch (e) {
        setError((e as Error).message);
        if ((e as Error).message.includes("token")) logout();
      } finally {
        setLoading(false);
      }
    },
    [token],
  );
  useEffect(() => {
    if (token) refresh(token);
    else setLoading(false);
  }, []);
  useEffect(() => {
    if (notice) {
      const id = setTimeout(() => setNotice(""), 3600);
      return () => clearTimeout(id);
    }
  }, [notice]);
  const checkAPI = useCallback(async () => {
    try {
      const response = await fetch("/healthz", { cache: "no-store" });
      setApiStatus(response.ok ? "online" : "offline");
    } catch {
      setApiStatus("offline");
    }
  }, []);
  useEffect(() => {
    void checkAPI();
    const timer = window.setInterval(() => void checkAPI(), 30000);
    return () => window.clearInterval(timer);
  }, [checkAPI]);
  function onLogin(t: string, u: User, slug: string) {
    localStorage.setItem("token", t);
    localStorage.setItem("orgSlug", slug);
    setToken(t);
    setOrgSlug(slug);
    setUser(u);
    void refresh(t);
  }
  function logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("orgSlug");
    setToken("");
    setOrgSlug("");
    setUser(null);
    setTickets([]);
    setUsers([]);
    setTab("tickets");
  }
  async function loadUsers() {
    setUsersLoading(true);
    try {
      setUsers(await request<User[]>("/users", token));
      setTab("users");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setUsersLoading(false);
    }
  }
  async function newTicket(payload: Record<string, string>) {
    const item = await request<TicketItem>("/tickets", token, {
      method: "POST",
      body: JSON.stringify(payload),
    });
    setTickets((v) => [item, ...v]);
    setShowNew(false);
    setNotice("Обращение сохранено. Рекомендация ИИ обработана.");
  }
  async function createUser(payload: UserForm) {
    const u = await request<User>("/users", token, {
      method: "POST",
      body: JSON.stringify(payload),
    });
    setUsers((v) => [u, ...v]);
    setShowUser(false);
    setNotice("Пользователь добавлен. Передайте ему временный пароль.");
  }
  async function openTicket(item: TicketItem) {
    try {
      setSelectedTicket(
        await request<TicketItem>(`/tickets/${item.id}`, token),
      );
    } catch (e) {
      setError((e as Error).message);
    }
  }
  async function updateTicket(id: string, payload: Record<string, string>) {
    const updated = await request<TicketItem>(`/tickets/${id}`, token, {
      method: "PATCH",
      body: JSON.stringify(payload),
    });
    setTickets((v) => v.map((t) => (t.id === updated.id ? updated : t)));
    setSelectedTicket(updated);
    setNotice("Изменения сохранены. Повторная классификация выполнена.");
  }
  async function deleteTicket(item: TicketItem) {
    if (
      !window.confirm(
        "Удалить обращение? Оно исчезнет из очереди, но останется в журнале аудита.",
      )
    )
      return;
    try {
      await request<void>(`/tickets/${item.id}`, token, { method: "DELETE" });
      setTickets((v) => v.filter((t) => t.id !== item.id));
      setSelectedTicket(null);
      setNotice("Обращение удалено из активной очереди.");
    } catch (e) {
      setError((e as Error).message);
    }
  }
  async function updateStatus(item: TicketItem, status: string) {
    try {
      const updated = await request<TicketItem>(
        `/tickets/${item.id}/status`,
        token,
        { method: "PATCH", body: JSON.stringify({ status }) },
      );
      setTickets((v) => v.map((t) => (t.id === updated.id ? updated : t)));
      setSelectedTicket((current) =>
        current?.id === updated.id ? updated : current,
      );
      setNotice("Статус обращения изменён.");
    } catch (e) {
      setError((e as Error).message);
    }
  }
  const filtered = useMemo(
    () =>
      tickets.filter(
        (t) =>
          (filter === "all" || t.status === filter) &&
          `${t.title} ${t.description} ${t.id}`
            .toLowerCase()
            .includes(query.toLowerCase()),
      ),
    [tickets, filter, query],
  );
  if (!token) return <Login onLogin={onLogin} />;
  const isStaff = user?.role !== "employee";
  const canChangeStatuses =
    user?.role === "admin" || user?.role === "specialist";
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-icon">
            <Activity size={20} />
          </div>
          <span>БагКонтур</span>
        </div>
        <div className="org-card">
          <div className="org-avatar">{orgSlug?.[0]?.toUpperCase() || "О"}</div>
          <div>
            <b>{orgSlug || "Организация"}</b>
            <small>Рабочее пространство</small>
          </div>
        </div>
        <div className="side-label">РАБОЧЕЕ ПРОСТРАНСТВО</div>
        <button
          type="button"
          className={`nav-item ${tab === "tickets" ? "active" : ""}`}
          title="Обращения"
          aria-current={tab === "tickets" ? "page" : undefined}
          onClick={() => setTab("tickets")}
        >
          <ClipboardList size={18} /> Обращения{" "}
          <span className="nav-count">{tickets.length}</span>
        </button>
        {user?.role === "admin" && (
          <button
            type="button"
            className={`nav-item ${tab === "users" ? "active" : ""}`}
            title="Пользователи"
            aria-current={tab === "users" ? "page" : undefined}
            onClick={loadUsers}
          >
            <Users size={18} /> {usersLoading ? "Загрузка…" : "Пользователи"}
          </button>
        )}
        <div className="side-label side-spacer">МОНИТОРИНГ</div>
        <button
          type="button"
          className={`nav-item ${tab === "analytics" ? "active" : ""}`}
          title="Аналитика"
          aria-current={tab === "analytics" ? "page" : undefined}
          onClick={() => setTab("analytics")}
        >
          <Activity size={18} /> Аналитика
        </button>
        <div className="sidebar-bottom">
          <button
            type="button"
            className={`nav-item ${tab === "settings" ? "active" : ""}`}
            title="Настройки"
            aria-current={tab === "settings" ? "page" : undefined}
            onClick={() => setTab("settings")}
          >
            <Settings2 size={18} /> Настройки
          </button>
          <button
            type="button"
            className="nav-item"
            title="Выйти"
            onClick={logout}
          >
            <LogOut size={18} /> Выйти
          </button>
          <div className="user-mini">
            <div className="user-avatar">{user?.fullName?.[0] || "У"}</div>
            <div>
              <b>{user?.fullName || user?.email}</b>
              <small>{user?.email}</small>
            </div>
          </div>
        </div>
      </aside>
      <main className="main">
        <header className="topbar">
          <div className="crumb">
            Рабочее пространство <span>/</span>{" "}
            <b>
              {tab === "users"
                ? "Пользователи"
                : tab === "analytics"
                  ? "Аналитика"
                  : tab === "settings"
                    ? "Настройки"
                    : "Обращения"}
            </b>
          </div>
          <div className="top-actions">
            <span
              className={`secure api-${apiStatus}`}
              title="Проверка API каждые 30 секунд"
            >
              <span />
              {apiStatus === "checking"
                ? "Проверяем связь…"
                : apiStatus === "online"
                  ? "API доступен"
                  : "Нет связи с API"}
            </span>
            <button
              type="button"
              className="icon-button refresh-button"
              title="Обновить данные"
              aria-label="Обновить данные"
              disabled={loading}
              onClick={() => void refresh()}
            >
              <RefreshCw size={17} className={loading ? "spin" : ""} />
            </button>
            <div className="top-avatar">{user?.fullName?.[0] || "У"}</div>
          </div>
        </header>
        <div className="content">
          <section className="page-head">
            <div>
              <div className="eyebrow">
                {tab === "users"
                  ? "УПРАВЛЕНИЕ ДОСТУПОМ"
                  : tab === "analytics"
                    ? "СВОДКА ПО ОБРАЩЕНИЯМ"
                    : tab === "settings"
                      ? "ПРОФИЛЬ И ИНТЕГРАЦИИ"
                      : "ОБЗОР ПОДДЕРЖКИ"}
              </div>
              <h1>
                {tab === "users"
                  ? "Пользователи"
                  : tab === "analytics"
                    ? "Аналитика обращений"
                    : tab === "settings"
                      ? "Настройки рабочего пространства"
                      : "Центр обращений"}
              </h1>
              <p>
                {tab === "users"
                  ? "Создавайте учётные записи и назначайте роли в организации."
                  : tab === "analytics"
                    ? "Состояние очереди по обращениям, которые доступны вашей роли."
                    : tab === "settings"
                      ? "Сведения о профиле, организации и способе подключения."
                      : "Единая очередь технических проблем и баг-репортов команды."}
              </p>
            </div>
            {tab === "tickets" ? (
              <button className="primary" onClick={() => setShowNew(true)}>
                <Plus size={18} /> Создать обращение
              </button>
            ) : tab === "users" && user?.role === "admin" ? (
              <button className="primary" onClick={() => setShowUser(true)}>
                <Plus size={18} /> Добавить пользователя
              </button>
            ) : null}
          </section>
          {error && (
            <div className="error-banner">
              {error}
              <button onClick={() => setError("")}>
                <X size={16} />
              </button>
            </div>
          )}
          {tab === "tickets" ? (
            <>
              <div className="stat-grid">
                <div className="stat-card">
                  <div className="stat-icon blue">
                    <Ticket size={18} />
                  </div>
                  <div>
                    <small>Всего обращений</small>
                    <strong>{tickets.length}</strong>
                  </div>
                  <span className="stat-foot">в организации</span>
                </div>
                <div className="stat-card">
                  <div className="stat-icon amber">
                    <Activity size={18} />
                  </div>
                  <div>
                    <small>Открытые</small>
                    <strong>
                      {
                        tickets.filter(
                          (t) => !["resolved", "closed"].includes(t.status),
                        ).length
                      }
                    </strong>
                  </div>
                  <span className="stat-foot">требуют внимания</span>
                </div>
                <div className="stat-card">
                  <div className="stat-icon green">
                    <Sparkles size={18} />
                  </div>
                  <div>
                    <small>С рекомендацией ИИ</small>
                    <strong>
                      {tickets.filter((t) => t.recommendedCategory).length}
                    </strong>
                  </div>
                  <span className="stat-foot">проверяет специалист</span>
                </div>
              </div>
              <section className="panel">
                <div className="panel-head">
                  <div>
                    <h2>Список обращений</h2>
                    <p>
                      {isStaff ? "Общая очередь организации" : "Ваши обращения"}
                    </p>
                  </div>
                  <div className="table-tools">
                    <div className="search">
                      <Search size={16} />
                      <input
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        placeholder="Поиск по обращениям"
                      />
                    </div>
                    <select
                      value={filter}
                      onChange={(e) => setFilter(e.target.value)}
                    >
                      <option value="all">Все статусы</option>
                      {Object.entries(statusNames).map(([v, n]) => (
                        <option key={v} value={v}>
                          {n}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>ОБРАЩЕНИЕ</th>
                        <th>КАТЕГОРИЯ</th>
                        <th>СТАТУС</th>
                        <th>СОЗДАНО</th>
                        <th></th>
                      </tr>
                    </thead>
                    <tbody>
                      {loading ? (
                        <tr>
                          <td colSpan={5} className="empty">
                            Загружаем обращения…
                          </td>
                        </tr>
                      ) : filtered.length === 0 ? (
                        <tr>
                          <td colSpan={5} className="empty">
                            <div className="empty-icon">
                              <ClipboardList size={23} />
                            </div>
                            <b>Пока нет обращений</b>
                            <span>
                              Создайте первое обращение, чтобы начать работу.
                            </span>
                          </td>
                        </tr>
                      ) : (
                        filtered.map((t) => (
                          <tr key={t.id}>
                            <td>
                              <div className="ticket-cell">
                                <span className="ticket-id">
                                  #{t.id.slice(0, 8).toUpperCase()}
                                </span>
                                <b>{t.title}</b>
                                <small>{t.description.slice(0, 110)}</small>
                                {t.aiSummary && (
                                  <div className="ai-summary">
                                    <Sparkles size={13} />
                                    {t.aiSummary}
                                  </div>
                                )}
                                {t.fallbackReason && (
                                  <div className="fallback">
                                    Ручная обработка ·{" "}
                                    {fallbackNames[t.fallbackReason] ||
                                      t.fallbackReason}
                                  </div>
                                )}
                              </div>
                            </td>
                            <td>
                              {t.recommendedCategory ? (
                                <span className="category">
                                  <Sparkles size={13} />
                                  {categoryNames[t.recommendedCategory] ||
                                    t.recommendedCategory}
                                </span>
                              ) : (
                                <span className="muted">Не определена</span>
                              )}
                              {t.recommendedQueue && (
                                <small className="queue">
                                  Очередь: {t.recommendedQueue}
                                </small>
                              )}
                            </td>
                            <td>
                              {canChangeStatuses ? (
                                <select
                                  className={`status-select status-${t.status}`}
                                  value={t.status}
                                  onChange={(e) =>
                                    void updateStatus(t, e.target.value)
                                  }
                                >
                                  {[
                                    t.status,
                                    ...(nextStatuses[t.status] || []),
                                  ].map((v) => (
                                    <option key={v} value={v}>
                                      {statusNames[v] || v}
                                    </option>
                                  ))}
                                </select>
                              ) : (
                                <span
                                  className={`status-pill status-${t.status}`}
                                >
                                  {statusNames[t.status] || t.status}
                                </span>
                              )}
                            </td>
                            <td>
                              <span className="date">
                                {new Date(t.createdAt).toLocaleDateString(
                                  "ru-RU",
                                  {
                                    day: "numeric",
                                    month: "short",
                                    year: "numeric",
                                  },
                                )}
                              </span>
                            </td>
                            <td>
                              <button
                                className="row-action"
                                title="Открыть карточку обращения"
                                aria-label={`Открыть ${t.title}`}
                                onClick={() => void openTicket(t)}
                              >
                                Открыть
                              </button>
                            </td>
                          </tr>
                        ))
                      )}
                    </tbody>
                  </table>
                </div>
                <div className="table-foot">
                  Показано {filtered.length} из {tickets.length} обращений{" "}
                  <span>Список ограничен последними 200 записями</span>
                </div>
              </section>
            </>
          ) : tab === "users" ? (
            <section className="panel">
              <div className="panel-head">
                <div>
                  <h2>Пользователи организации</h2>
                  <p>Роль определяет доступ к очереди и управлению</p>
                </div>
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>СОТРУДНИК</th>
                      <th>РАБОЧАЯ ПОЧТА</th>
                      <th>РОЛЬ</th>
                    </tr>
                  </thead>
                  <tbody>
                    {usersLoading ? (
                      <tr>
                        <td colSpan={3} className="empty">
                          Загружаем пользователей…
                        </td>
                      </tr>
                    ) : users.length === 0 ? (
                      <tr>
                        <td colSpan={3} className="empty">
                          В организации пока нет пользователей.
                        </td>
                      </tr>
                    ) : (
                      users.map((u) => (
                        <tr key={u.id}>
                          <td>
                            <b>{u.fullName}</b>
                          </td>
                          <td>{u.email}</td>
                          <td>
                            <span className="role-pill">
                              {roleNames[u.role] || u.role}
                            </span>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </section>
          ) : tab === "analytics" ? (
            <AnalyticsPage
              tickets={tickets}
              onOpenStatus={(status) => {
                setFilter(status);
                setTab("tickets");
              }}
            />
          ) : (
            <SettingsPage
              user={user}
              orgSlug={orgSlug}
              onCopy={async (value) => {
                const copied = await copyText(value);
                setNotice(
                  copied
                    ? "Адрес API скопирован."
                    : "Не удалось скопировать. Выделите адрес и скопируйте вручную.",
                );
              }}
              onOpenUsers={loadUsers}
            />
          )}
          <footer className="footer">
            БагКонтур <span>Внутренняя система технической поддержки</span>
            <span className="footer-right">
              Безопасность данных <ShieldCheck size={14} />
            </span>
          </footer>
        </div>
      </main>
      {showNew && (
        <TicketModal onClose={() => setShowNew(false)} onSave={newTicket} />
      )}
      {showUser && (
        <UserModal onClose={() => setShowUser(false)} onSave={createUser} orgSlug={orgSlug} />
      )}
      {selectedTicket && (
        <TicketDetailModal
          ticket={selectedTicket}
          canEdit={
            user?.role === "admin" ||
            user?.role === "specialist" ||
            selectedTicket.reporterId === user?.id
          }
          canDelete={
            user?.role === "admin" || selectedTicket.reporterId === user?.id
          }
          canChangeStatus={
            user?.role === "admin" || user?.role === "specialist"
          }
          onClose={() => setSelectedTicket(null)}
          onSave={updateTicket}
          onDelete={deleteTicket}
          onStatus={updateStatus}
        />
      )}
      {notice && (
        <div className="toast">
          <Check size={17} />
          {notice}
        </div>
      )}
    </div>
  );
}
function AnalyticsPage({
  tickets,
  onOpenStatus,
}: {
  tickets: TicketItem[];
  onOpenStatus: (status: string) => void;
}) {
  const openCount = tickets.filter(
    (ticket) => !["resolved", "closed"].includes(ticket.status),
  ).length;
  const resolvedCount = tickets.filter((ticket) =>
    ["resolved", "closed"].includes(ticket.status),
  ).length;
  const statusCounts = Object.keys(statusNames).map((status) => ({
    status,
    count: tickets.filter((ticket) => ticket.status === status).length,
  }));
  const categoryCounts = Object.entries(categoryNames).map(
    ([category, label]) => ({
      category,
      label,
      count: tickets.filter(
        (ticket) =>
          (ticket.recommendedCategory || ticket.category) === category,
      ).length,
    }),
  );
  const maxStatus = Math.max(1, ...statusCounts.map((item) => item.count));
  const maxCategory = Math.max(1, ...categoryCounts.map((item) => item.count));
  return (
    <div className="analytics-page">
      <div className="stat-grid">
        <div className="stat-card">
          <div className="stat-icon blue">
            <Ticket size={18} />
          </div>
          <div>
            <small>Доступно обращений</small>
            <strong>{tickets.length}</strong>
          </div>
          <span className="stat-foot">в текущей выборке</span>
        </div>
        <div className="stat-card">
          <div className="stat-icon amber">
            <Activity size={18} />
          </div>
          <div>
            <small>Открытые</small>
            <strong>{openCount}</strong>
          </div>
          <span className="stat-foot">требуют внимания</span>
        </div>
        <div className="stat-card">
          <div className="stat-icon green">
            <Check size={18} />
          </div>
          <div>
            <small>Завершённые</small>
            <strong>{resolvedCount}</strong>
          </div>
          <span className="stat-foot">решены или закрыты</span>
        </div>
      </div>
      <div className="analytics-grid">
        <section className="panel analytics-panel">
          <div className="panel-head">
            <div>
              <h2>По статусам</h2>
              <p>Нажмите на статус, чтобы открыть очередь с фильтром.</p>
            </div>
          </div>
          <div className="analytics-rows">
            {statusCounts.map(({ status, count }) => (
              <button
                type="button"
                className="analytics-row"
                key={status}
                onClick={() => onOpenStatus(status)}
              >
                <span>{statusNames[status]}</span>
                <span className="analytics-track">
                  <i style={{ width: `${(count / maxStatus) * 100}%` }} />
                </span>
                <b>{count}</b>
              </button>
            ))}
          </div>
        </section>
        <section className="panel analytics-panel">
          <div className="panel-head">
            <div>
              <h2>По категориям</h2>
              <p>Рекомендации ИИ и категории, указанные в обращении.</p>
            </div>
          </div>
          <div className="analytics-rows">
            {categoryCounts.filter((item) => item.count > 0).length === 0 ? (
              <p className="analytics-empty">
                Категории появятся после создания обращений.
              </p>
            ) : (
              categoryCounts
                .filter((item) => item.count > 0)
                .map(({ category, label, count }) => (
                  <div className="analytics-row" key={category}>
                    <span>{label}</span>
                    <span className="analytics-track">
                      <i style={{ width: `${(count / maxCategory) * 100}%` }} />
                    </span>
                    <b>{count}</b>
                  </div>
                ))
            )}
          </div>
        </section>
      </div>
      <p className="analytics-note">
        Показаны обращения, доступные вашей роли. В списке API учитываются
        последние 200 записей.
      </p>
    </div>
  );
}
function SettingsPage({
  user,
  orgSlug,
  onCopy,
  onOpenUsers,
}: {
  user: User | null;
  orgSlug: string;
  onCopy: (value: string) => Promise<void>;
  onOpenUsers: () => void;
}) {
  const apiAddress = `${window.location.origin}${API}`;
  return (
    <div className="settings-grid">
      <section className="panel settings-panel">
        <div className="panel-head">
          <div>
            <h2>Рабочее пространство</h2>
            <p>Организация, в которой вы сейчас работаете.</p>
          </div>
        </div>
        <dl className="settings-list">
          <div>
            <dt>Организация</dt>
            <dd>{orgSlug || "Не определена"}</dd>
          </div>
          <div>
            <dt>Идентификатор организации</dt>
            <dd>{user?.organizationId || "Загружается…"}</dd>
          </div>
          <div>
            <dt>Ваша роль</dt>
            <dd>{roleNames[user?.role || "employee"]}</dd>
          </div>
        </dl>
        {user?.role === "admin" && (
          <button type="button" className="secondary" onClick={onOpenUsers}>
            <Users size={16} /> Управление пользователями
          </button>
        )}
      </section>
      <section className="panel settings-panel">
        <div className="panel-head">
          <div>
            <h2>Подключение по API</h2>
            <p>Адрес REST API этого экземпляра.</p>
          </div>
        </div>
        <label className="settings-endpoint">
          Базовый адрес
          <div>
            <input
              readOnly
              value={apiAddress}
              onFocus={(event) => event.currentTarget.select()}
            />
            <button
              type="button"
              className="secondary"
              onClick={() => void onCopy(apiAddress)}
            >
              Копировать
            </button>
          </div>
        </label>
        <div className="settings-note">
          <ShieldCheck size={17} />
          <p>
            API сейчас использует пользовательский вход и JWT. Отдельные
            сервисные ключи для интеграций организаций ещё не реализованы.
          </p>
        </div>
      </section>
      <section className="panel settings-panel">
        <div className="panel-head">
          <div>
            <h2>ИИ-провайдер</h2>
            <p>
              Модель отвечает по правилам поддержки и предлагает классификацию.
            </p>
          </div>
        </div>
        <div className="settings-note">
          <Sparkles size={17} />
          <p>
            Провайдер и ключ задаются на сервере через .env. Секреты не
            передаются в браузер; выбранный вариант сейчас настраивается
            администратором сервера.
          </p>
        </div>
      </section>
      <section className="panel settings-panel">
        <div className="panel-head">
          <div>
            <h2>Ваш профиль</h2>
            <p>Учётная запись для входа в БагКонтур.</p>
          </div>
        </div>
        <dl className="settings-list">
          <div>
            <dt>Имя</dt>
            <dd>{user?.fullName || "Загружается…"}</dd>
          </div>
          <div>
            <dt>Рабочая почта</dt>
            <dd>{user?.email || "Загружается…"}</dd>
          </div>
          <div>
            <dt>Идентификатор пользователя</dt>
            <dd>{user?.id || "Загружается…"}</dd>
          </div>
        </dl>
      </section>
    </div>
  );
}
function TicketDetailModal({
  ticket,
  canEdit,
  canDelete,
  canChangeStatus,
  onClose,
  onSave,
  onDelete,
  onStatus,
}: {
  ticket: TicketItem;
  canEdit: boolean;
  canDelete: boolean;
  canChangeStatus: boolean;
  onClose: () => void;
  onSave: (id: string, payload: Record<string, string>) => Promise<void>;
  onDelete: (ticket: TicketItem) => Promise<void>;
  onStatus: (ticket: TicketItem, status: string) => Promise<void>;
}) {
  const [editing, setEditing] = useState(false),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const [form, setForm] = useState({
    title: ticket.title,
    description: ticket.description,
    steps: ticket.steps,
    expectedResult: ticket.expectedResult,
    actualResult: ticket.actualResult,
    environment: ticket.environment,
  });
  function field(k: keyof typeof form) {
    return (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      setForm((v) => ({ ...v, [k]: e.target.value }));
  }
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await onSave(ticket.id, form);
      setEditing(false);
    } catch (x) {
      setError((x as Error).message);
    } finally {
      setBusy(false);
    }
  }
  const editable = ["new", "in_queue"].includes(ticket.status);
  const date = (v: string) =>
    new Date(v).toLocaleString("ru-RU", {
      dateStyle: "medium",
      timeStyle: "short",
    });
  return (
    <div
      className="overlay"
      onMouseDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <section className="modal ticket-detail">
        <div className="modal-head">
          <div>
            <span className="eyebrow">
              КАРТОЧКА ОБРАЩЕНИЯ · #{ticket.id.slice(0, 8).toUpperCase()}
            </span>
            <h2>{ticket.title}</h2>
            <p>
              Создано {date(ticket.createdAt)} · Обновлено{" "}
              {date(ticket.updatedAt)}
            </p>
          </div>
          <button
            type="button"
            className="icon-button"
            onClick={onClose}
            aria-label="Закрыть"
          >
            <X size={19} />
          </button>
        </div>
        <div className="detail-toolbar">
          <span className={`status-pill status-${ticket.status}`}>
            {statusNames[ticket.status] || ticket.status}
          </span>
          {canChangeStatus && (
            <select
              aria-label="Изменить статус"
              className={`status-select status-${ticket.status}`}
              value={ticket.status}
              onChange={(e) => void onStatus(ticket, e.target.value)}
            >
              {[ticket.status, ...(nextStatuses[ticket.status] || [])].map(
                (v) => (
                  <option key={v} value={v}>
                    {statusNames[v] || v}
                  </option>
                ),
              )}
            </select>
          )}
          {canEdit && editable && !editing && (
            <button className="secondary" onClick={() => setEditing(true)}>
              Редактировать
            </button>
          )}
          {canDelete && editable && (
            <button
              className="danger-button"
              onClick={() => void onDelete(ticket)}
            >
              Удалить
            </button>
          )}
        </div>
        {editing ? (
          <form onSubmit={submit} className="detail-form">
            <label>
              Заголовок
              <input
                required
                maxLength={180}
                value={form.title}
                onChange={field("title")}
              />
            </label>
            <label>
              Описание
              <textarea
                required
                rows={4}
                value={form.description}
                onChange={field("description")}
              />
            </label>
            <div className="form-two">
              <label>
                Шаги воспроизведения
                <textarea
                  rows={3}
                  value={form.steps}
                  onChange={field("steps")}
                />
              </label>
              <label>
                Ожидаемый результат
                <textarea
                  rows={3}
                  value={form.expectedResult}
                  onChange={field("expectedResult")}
                />
              </label>
            </div>
            <div className="form-two">
              <label>
                Фактический результат
                <textarea
                  rows={3}
                  value={form.actualResult}
                  onChange={field("actualResult")}
                />
              </label>
              <label>
                Среда / версия
                <input
                  value={form.environment}
                  onChange={field("environment")}
                />
              </label>
            </div>
            {error && <div className="error-box">{error}</div>}
            <div className="modal-actions">
              <button
                type="button"
                className="secondary"
                onClick={() => setEditing(false)}
              >
                Отмена
              </button>
              <button className="primary" disabled={busy}>
                {busy ? "Сохраняем…" : "Сохранить изменения"}
              </button>
            </div>
          </form>
        ) : (
          <div className="detail-grid">
            <DetailField label="Описание проблемы" value={ticket.description} />
            <DetailField label="Шаги воспроизведения" value={ticket.steps} />
            <DetailField
              label="Ожидаемый результат"
              value={ticket.expectedResult}
            />
            <DetailField
              label="Фактический результат"
              value={ticket.actualResult}
            />
            <DetailField label="Среда / версия" value={ticket.environment} />
            <DetailField
              label="Рекомендованная категория"
              value={
                ticket.recommendedCategory
                  ? categoryNames[ticket.recommendedCategory] ||
                    ticket.recommendedCategory
                  : "Не определена"
              }
            />
            <DetailField
              label="Очередь"
              value={ticket.recommendedQueue || "Общая очередь"}
            />
            <DetailField
              label="Краткое резюме ИИ"
              value={
                ticket.aiSummary ||
                "Рекомендация отсутствует; требуется ручная обработка"
              }
            />
            {ticket.fallbackReason && (
              <DetailField
                label="Причина ручной обработки"
                value={
                  fallbackNames[ticket.fallbackReason] || ticket.fallbackReason
                }
              />
            )}
          </div>
        )}
        <div className="ai-notice">
          <Sparkles size={17} />
          <div>
            <b>ИИ только рекомендует</b>
            <span>
              Категорию можно перепроверить. Исполнитель и результат остаются
              под контролем специалиста.
            </span>
          </div>
        </div>
      </section>
    </div>
  );
}
function DetailField({ label, value }: { label: string; value: string }) {
  return (
    <div className="detail-field">
      <span>{label}</span>
      <p>{value || "Не указано"}</p>
    </div>
  );
}

function TicketModal({
  onClose,
  onSave,
}: {
  onClose: () => void;
  onSave: (v: Record<string, string>) => Promise<void>;
}) {
  const [form, setForm] = useState({
      title: "",
      description: "",
      steps: "",
      expectedResult: "",
      actualResult: "",
      environment: "",
    }),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  function field(k: keyof typeof form) {
    return (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      setForm((v) => ({ ...v, [k]: e.target.value }));
  }
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await onSave(form);
    } catch (x) {
      setError((x as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <div
      className="overlay"
      onMouseDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <form className="modal" onSubmit={submit}>
        <div className="modal-head">
          <div>
            <span className="eyebrow">НОВОЕ ОБРАЩЕНИЕ</span>
            <h2>Опишите проблему</h2>
            <p>
              Поля диагностики можно оставить пустыми, если они неприменимы.
            </p>
          </div>
          <button type="button" className="icon-button" onClick={onClose}>
            <X size={19} />
          </button>
        </div>
        <label>
          Краткий заголовок
          <input
            required
            maxLength={180}
            value={form.title}
            onChange={field("title")}
            placeholder="Например: не открывается корпоративный VPN"
          />
        </label>
        <label>
          Описание проблемы
          <textarea
            required
            rows={4}
            value={form.description}
            onChange={field("description")}
            placeholder="Что произошло? Когда началась проблема?"
          />
        </label>
        <div className="form-two">
          <label>
            Шаги воспроизведения
            <textarea
              rows={2}
              value={form.steps}
              onChange={field("steps")}
              placeholder="1. Открыть…"
            />
          </label>
          <label>
            Ожидаемый результат
            <textarea
              rows={2}
              value={form.expectedResult}
              onChange={field("expectedResult")}
              placeholder="Как должно работать"
            />
          </label>
        </div>
        <div className="form-two">
          <label>
            Фактический результат
            <textarea
              rows={2}
              value={form.actualResult}
              onChange={field("actualResult")}
              placeholder="Что происходит сейчас"
            />
          </label>
          <label>
            Среда / версия
            <input
              value={form.environment}
              onChange={field("environment")}
              placeholder="ОС, браузер, версия"
            />
          </label>
        </div>
        <div className="ai-notice">
          <Sparkles size={17} />
          <div>
            <b>ИИ поможет с первичной классификацией</b>
            <span>
              Сначала обращение будет сохранено. Решение проверит специалист.
            </span>
          </div>
        </div>
        {error && <div className="error-box">{error}</div>}
        <div className="modal-actions">
          <button type="button" className="secondary" onClick={onClose}>
            Отмена
          </button>
          <button className="primary" disabled={busy}>
            {busy ? "Сохраняем…" : "Отправить обращение"}{" "}
            <ArrowRight size={16} />
          </button>
        </div>
      </form>
    </div>
  );
}
function UserModal({
  onClose,
  onSave,
  orgSlug,
}: {
  onClose: () => void;
  onSave: (v: UserForm) => Promise<void>;
  orgSlug: string;
}) {
  const [form, setForm] = useState<UserForm>({
      email: "",
      fullName: "",
      password: "",
      role: "employee",
    }),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  function field(k: keyof UserForm) {
    return (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setForm((v) => ({ ...v, [k]: e.target.value }));
  }
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await onSave(form);
    } catch (x) {
      setError((x as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <div
      className="overlay"
      onMouseDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <form className="modal small-modal" onSubmit={submit}>
        <div className="modal-head">
          <div>
            <span className="eyebrow">УЧЁТНЫЕ ЗАПИСИ</span>
            <h2>Добавить пользователя</h2>
            <p>
              Аккаунт будет создан в организации <b>{orgSlug}</b>. При входе сотрудник
              укажет этот код организации, свою почту и заданный пароль.
            </p>
          </div>
          <button type="button" className="icon-button" onClick={onClose}>
            <X size={19} />
          </button>
        </div>
        <label>
          Имя
          <input required value={form.fullName} onChange={field("fullName")} />
        </label>
        <label>
          Рабочая почта
          <input
            required
            type="email"
            value={form.email}
            onChange={field("email")}
          />
        </label>
        <label>
          Временный пароль
          <input
            required
            minLength={10}
            type="password"
            value={form.password}
            onChange={field("password")}
          />
        </label>
        <label>
          Роль
          <select value={form.role} onChange={field("role")}>
            <option value="employee">Сотрудник</option>
            <option value="specialist">Специалист</option>
            <option value="manager">Руководитель</option>
            <option value="admin">Администратор</option>
          </select>
        </label>
        {error && <div className="error-box">{error}</div>}
        <div className="modal-actions">
          <button type="button" className="secondary" onClick={onClose}>
            Отмена
          </button>
          <button className="primary" disabled={busy}>
            {busy ? "Добавляем…" : "Добавить"}
          </button>
        </div>
      </form>
    </div>
  );
}
function Root() {
  const [ready, setReady] = useState(false);
  useEffect(() => setReady(true), []);
  return ready ? <App /> : null;
}

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <Root />
  </React.StrictMode>,
);
