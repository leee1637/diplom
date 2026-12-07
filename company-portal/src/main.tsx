import React, { FormEvent, useCallback, useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  Activity,
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  ChevronRight,
  CircleHelp,
  Clock3,
  FileText,
  Headphones,
  LogOut,
  Plus,
  RefreshCw,
  Search,
  ShieldCheck,
  Sparkles,
  Ticket as TicketIcon,
  Trash2,
  Wrench,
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
  organizationId: string;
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

type TicketPayload = Pick<
  TicketItem,
  "title" | "description" | "steps" | "expectedResult" | "actualResult" | "environment"
>;

const API = "/api/v1";
const COMPANY_NAME = import.meta.env.VITE_COMPANY_NAME || "СеверТех";
const DEFAULT_ORG = import.meta.env.VITE_ORG_SLUG || "demo";
const filters = [
  ["all", "Все"],
  ["active", "Активные"],
  ["resolved", "Решённые"],
  ["closed", "Закрытые"],
] as const;

const statusNames: Record<string, string> = {
  new: "Создано",
  in_queue: "В очереди",
  in_progress: "В работе",
  waiting_reporter: "Нужно уточнение",
  resolved: "Решено",
  closed: "Закрыто",
};

const categoryNames: Record<string, string> = {
  equipment: "Оборудование",
  network: "Сеть и VPN",
  accounts: "Учётные записи",
  software: "Программы",
  internal_web: "Внутренний веб-сервис",
  collaboration: "Почта и совместная работа",
  other: "Другое",
};

function getErrorMessage(error: unknown) {
  const raw = error instanceof Error ? error.message : "Не удалось выполнить запрос";
  if (raw.includes("invalid organization, email or password")) {
    return "Не удалось войти. Проверьте организацию, почту и пароль.";
  }
  if (raw.includes("authentication required") || raw.includes("invalid or expired token")) {
    return "Сессия завершилась. Войдите ещё раз.";
  }
  if (raw.includes("ticket can no longer be edited")) {
    return "Это обращение уже в работе. Изменить его можно только до начала обработки.";
  }
  if (raw.includes("ticket can no longer be deleted")) {
    return "Это обращение уже в работе и его нельзя удалить.";
  }
  return raw;
}

async function request<T>(path: string, token?: string, init: RequestInit = {}): Promise<T> {
  let response: Response;
  try {
    response = await fetch(API + path, {
      ...init,
      headers: {
        ...(init.body ? { "Content-Type": "application/json" } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...init.headers,
      },
    });
  } catch {
    throw new Error("Сервис поддержки сейчас недоступен. Попробуйте ещё раз немного позже.");
  }

  if (!response.ok) {
    let message = `Ошибка ${response.status}`;
    try {
      message = (await response.json()).error || message;
    } catch {
      // Use the HTTP status when the server does not return JSON.
    }
    throw new Error(message);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

function shortId(id: string) {
  return id.slice(0, 8).toUpperCase();
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Дата не указана";
  return new Intl.DateTimeFormat("ru-RU", {
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(date);
}

function statusTone(status: string) {
  if (status === "resolved" || status === "closed") return "complete";
  if (status === "in_progress") return "working";
  if (status === "waiting_reporter") return "waiting";
  if (status === "in_queue") return "queued";
  return "new";
}

function StatusPill({ status }: { status: string }) {
  return (
    <span className={`status-pill status-${statusTone(status)}`}>
      <i /> {statusNames[status] || status}
    </span>
  );
}

function Login({ onLogin }: { onLogin: (token: string, user: User, slug: string) => void }) {
  const [organization, setOrganization] = useState(DEFAULT_ORG);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setBusy(true);
    try {
      const result = await request<{ token: string; user: User }>("/auth/login", undefined, {
        method: "POST",
        body: JSON.stringify({
          organizationSlug: organization.trim(),
          email: email.trim(),
          password,
        }),
      });
      onLogin(result.token, result.user, organization.trim());
    } catch (reason) {
      setError(getErrorMessage(reason));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="login-page">
      <section className="login-showcase">
        <div className="company-mark">
          <div className="mark-icon"><Activity size={20} /></div>
          <div><b>{COMPANY_NAME}</b><span>ИНЖЕНЕРНАЯ ГРУППА</span></div>
        </div>
        <div className="showcase-content">
          <span className="overline"><i /> ВНУТРЕННИЙ СЕРВИС</span>
          <h1>Техника должна работать.<br /><em>Мы поможем.</em></h1>
          <p>Единая точка входа для технических вопросов, сбоев и идей по улучшению рабочих сервисов.</p>
          <div className="showcase-points">
            <div><CheckCircle2 size={17} /><span>Заявка не потеряется</span></div>
            <div><Clock3 size={17} /><span>Статус всегда под рукой</span></div>
            <div><ShieldCheck size={17} /><span>История доступна вам и поддержке</span></div>
          </div>
        </div>
        <div className="showcase-bottom"><span>Поддержка сотрудников</span><span>01 — 24</span></div>
        <div className="showcase-ring ring-one" />
        <div className="showcase-ring ring-two" />
        <div className="showcase-orb"><Wrench size={29} /></div>
      </section>

      <section className="login-panel">
        <div className="login-mobile-brand"><div className="mark-icon"><Activity size={18} /></div><b>{COMPANY_NAME}</b></div>
        <form className="login-form" onSubmit={submit}>
          <span className="form-kicker">ЛИЧНЫЙ КАБИНЕТ</span>
          <h2>Войти в портал</h2>
          <p className="login-subtitle">Используйте корпоративную учётную запись</p>
          <label>Организация
            <input value={organization} onChange={(event) => setOrganization(event.target.value)} required />
            <small>Код организации из приглашения</small>
          </label>
          <label>Рабочая почта
            <input type="email" autoComplete="username" placeholder="имя@company.ru" value={email} onChange={(event) => setEmail(event.target.value)} required />
          </label>
          <label>Пароль
            <input type="password" autoComplete="current-password" placeholder="Введите пароль" value={password} onChange={(event) => setPassword(event.target.value)} required />
          </label>
          {error && <div className="error-box" role="alert">{error}</div>}
          <button className="button button-primary login-submit" disabled={busy}>
            {busy ? "Проверяем доступ…" : "Войти в кабинет"}{!busy && <ArrowRight size={17} />}
          </button>
          <div className="login-security"><ShieldCheck size={16} /><span>Вход защищён. Доступ выдаёт руководитель вашей организации.</span></div>
        </form>
        <footer className="login-footer"><span>© {new Date().getFullYear()} {COMPANY_NAME}</span><span>Центр поддержки сотрудников</span></footer>
      </section>
    </main>
  );
}

function TicketForm({
  initial,
  busy,
  onClose,
  onSave,
}: {
  initial?: TicketItem;
  busy: boolean;
  onClose: () => void;
  onSave: (payload: TicketPayload) => Promise<void>;
}) {
  const [form, setForm] = useState<TicketPayload>({
    title: initial?.title || "",
    description: initial?.description || "",
    steps: initial?.steps || "",
    expectedResult: initial?.expectedResult || "",
    actualResult: initial?.actualResult || "",
    environment: initial?.environment || "",
  });
  const [error, setError] = useState("");

  function change(field: keyof TicketPayload, value: string) {
    setForm((current) => ({ ...current, [field]: value }));
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!form.title.trim() || !form.description.trim()) {
      setError("Укажите тему и описание проблемы.");
      return;
    }
    setError("");
    try {
      await onSave({
        title: form.title.trim(),
        description: form.description.trim(),
        steps: form.steps.trim(),
        expectedResult: form.expectedResult.trim(),
        actualResult: form.actualResult.trim(),
        environment: form.environment.trim(),
      });
    } catch (reason) {
      setError(getErrorMessage(reason));
    }
  }

  return (
    <div className="modal-backdrop" onMouseDown={(event) => event.target === event.currentTarget && onClose()}>
      <form className="ticket-form" onSubmit={submit}>
        <div className="modal-topline">
          <div className="modal-symbol"><TicketIcon size={19} /></div>
          <button type="button" className="icon-button" aria-label="Закрыть" onClick={onClose}><X size={18} /></button>
        </div>
        <span className="form-kicker">{initial ? `ОБРАЩЕНИЕ #${shortId(initial.id)}` : "НОВОЕ ОБРАЩЕНИЕ"}</span>
        <h2>{initial ? "Дополнить обращение" : "Опишите, что случилось"}</h2>
        <p className="modal-intro">Чем подробнее описание, тем быстрее команда поддержки разберётся в ситуации.</p>
        <label className="field-label">Коротко о проблеме <span>*</span>
          <input autoFocus maxLength={180} placeholder="Например: не открывается корпоративный портал" value={form.title} onChange={(event) => change("title", event.target.value)} required />
        </label>
        <label className="field-label">Что произошло? <span>*</span>
          <textarea rows={4} placeholder="Опишите проблему и что вы пытались сделать" value={form.description} onChange={(event) => change("description", event.target.value)} required />
        </label>
        <div className="form-columns">
          <label className="field-label">Шаги до ошибки<textarea rows={3} placeholder="1. Открыл портал…" value={form.steps} onChange={(event) => change("steps", event.target.value)} /></label>
          <label className="field-label">Ожидаемый результат<textarea rows={3} placeholder="Что должно было произойти" value={form.expectedResult} onChange={(event) => change("expectedResult", event.target.value)} /></label>
          <label className="field-label">Фактический результат<textarea rows={3} placeholder="Что произошло на самом деле" value={form.actualResult} onChange={(event) => change("actualResult", event.target.value)} /></label>
          <label className="field-label">Устройство и среда<input placeholder="Например: Windows 11, Chrome" value={form.environment} onChange={(event) => change("environment", event.target.value)} /></label>
        </div>
        <div className="form-note"><Sparkles size={16} /><span>После отправки обращение появится в вашей истории и будет передано команде поддержки.</span></div>
        {error && <div className="error-box" role="alert">{error}</div>}
        <div className="modal-actions">
          <button type="button" className="button button-quiet" onClick={onClose}>Отмена</button>
          <button className="button button-primary" disabled={busy}>{busy ? "Сохраняем…" : initial ? "Сохранить изменения" : "Отправить обращение"}<ArrowRight size={16} /></button>
        </div>
      </form>
    </div>
  );
}

function TicketCard({ item, onOpen }: { item: TicketItem; onOpen: () => void }) {
  const category = item.category || item.recommendedCategory;
  return (
    <button className="ticket-card" onClick={onOpen}>
      <div className="ticket-card-meta"><span className="ticket-number">#{shortId(item.id)}</span><span className="meta-dot" /><span>{formatDate(item.createdAt)}</span></div>
      <div className="ticket-title-line"><h3>{item.title}</h3><ChevronRight size={18} /></div>
      <p className="ticket-excerpt">{item.description}</p>
      <div className="ticket-card-bottom"><StatusPill status={item.status} />{category && <span className="category-chip"><Wrench size={13} />{categoryNames[category] || category}</span>}</div>
      {item.aiSummary && <div className="ai-summary"><Sparkles size={14} /><span>{item.aiSummary}</span></div>}
    </button>
  );
}

function TicketDetails({
  item,
  user,
  onBack,
  onEdit,
  onDelete,
}: {
  item: TicketItem;
  user: User;
  onBack: () => void;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const editableStatus = item.status === "new" || item.status === "in_queue";
  const staffCanEdit = user.role === "admin" || user.role === "specialist";
  const canEdit = editableStatus && (staffCanEdit || item.reporterId === user.id);
  const canDelete = editableStatus && (user.role === "admin" || item.reporterId === user.id);
  const category = item.category || item.recommendedCategory;
  const fields: Array<[string, string]> = [
    ["Описание", item.description],
    ["Шаги воспроизведения", item.steps],
    ["Ожидалось", item.expectedResult],
    ["Получилось", item.actualResult],
    ["Устройство и среда", item.environment],
  ];

  return (
    <div className="detail-view">
      <button className="back-link" onClick={onBack}><ArrowLeft size={16} /> Все обращения</button>
      <div className="detail-heading">
        <div><div className="ticket-card-meta"><span className="ticket-number">ЗАЯВКА #{shortId(item.id)}</span><span className="meta-dot" /><span>{formatDate(item.createdAt)}</span></div><h1>{item.title}</h1><p>Обращение в общей системе поддержки</p></div>
        <StatusPill status={item.status} />
      </div>
      <div className="detail-layout">
        <section className="detail-card">
          <div className="detail-card-heading"><div className="detail-card-icon"><FileText size={17} /></div><div><h2>Описание обращения</h2><p>Информация, которую увидит команда поддержки</p></div></div>
          <div className="detail-fields">{fields.filter(([, value]) => value.trim()).map(([label, value]) => <div className="detail-field" key={label}><span>{label}</span><p>{value}</p></div>)}</div>
          {item.aiSummary && <div className="detail-ai"><div><Sparkles size={15} /><b>Краткое резюме</b></div><p>{item.aiSummary}</p></div>}
          {item.fallbackReason && <div className="detail-fallback"><CircleHelp size={15} /><span>Обращение направлено в очередь поддержки для ручного разбора.</span></div>}
        </section>
        <aside className="detail-aside">
          <section className="detail-card status-card">
            <span className="aside-label">ТЕКУЩИЙ СТАТУС</span><StatusPill status={item.status} />
            <div className="status-progress"><i className={item.status !== "new" ? "done" : ""} /><i className={["in_progress", "waiting_reporter", "resolved", "closed"].includes(item.status) ? "done" : ""} /><i className={["resolved", "closed"].includes(item.status) ? "done" : ""} /></div>
            <p className="status-description">{item.status === "new" || item.status === "in_queue" ? "Команда поддержки увидит вашу заявку." : item.status === "waiting_reporter" ? "Для продолжения обработки может понадобиться ваш ответ." : item.status === "resolved" || item.status === "closed" ? "Работа по обращению завершена." : "Команда поддержки работает над обращением."}</p>
          </section>
          <section className="detail-card info-card">
            <span className="aside-label">ДЕТАЛИ</span>
            <div className="info-row"><span>Категория</span><b>{category ? categoryNames[category] || category : "Определяется"}</b></div>
            <div className="info-row"><span>Очередь</span><b>{item.recommendedQueue?.replaceAll("_", " ") || "Общая очередь"}</b></div>
            <div className="info-row"><span>Создано</span><b>{formatDate(item.createdAt)}</b></div>
            <div className="info-row"><span>Обновлено</span><b>{formatDate(item.updatedAt)}</b></div>
          </section>
          {(canEdit || canDelete) && <section className="detail-actions">{canEdit && <button className="button button-primary" onClick={onEdit}>Изменить обращение</button>}{canDelete && <button className="button button-danger" onClick={onDelete}><Trash2 size={15} /> Удалить</button>}</section>}
          {!editableStatus && <p className="locked-note"><ShieldCheck size={15} /> Изменение доступно до начала обработки.</p>}
        </aside>
      </div>
    </div>
  );
}

function App() {
  const [token, setToken] = useState(localStorage.getItem("severtech-portal-token") || "");
  const [user, setUser] = useState<User | null>(null);
  const [organization, setOrganization] = useState(localStorage.getItem("severtech-portal-org") || DEFAULT_ORG);
  const [tickets, setTickets] = useState<TicketItem[]>([]);
  const [selected, setSelected] = useState<TicketItem | null>(null);
  const [booting, setBooting] = useState(Boolean(localStorage.getItem("severtech-portal-token")));
  const [loading, setLoading] = useState(false);
  const [editor, setEditor] = useState<"create" | TicketItem | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState("all");
  const [apiOnline, setApiOnline] = useState<boolean | null>(null);

  const loadWorkspace = useCallback(async (authToken: string) => {
    setLoading(true);
    try {
      const [currentUser, rows] = await Promise.all([
        request<User>("/me", authToken),
        request<TicketItem[]>("/tickets", authToken),
      ]);
      setUser(currentUser);
      setTickets(rows);
      setSelected((current) => current ? rows.find((item) => item.id === current.id) || current : null);
      setError("");
    } catch (reason) {
      const message = getErrorMessage(reason);
      setError(message);
      if (message.includes("Сессия завершилась")) {
        localStorage.removeItem("severtech-portal-token");
        setToken("");
        setUser(null);
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!token) { setBooting(false); return; }
    void loadWorkspace(token).finally(() => setBooting(false));
  }, []);

  useEffect(() => {
    let active = true;
    const ping = async () => {
      try {
        const response = await fetch("/healthz", { cache: "no-store" });
        if (active) setApiOnline(response.ok);
      } catch {
        if (active) setApiOnline(false);
      }
    };
    void ping();
    const timer = window.setInterval(ping, 30000);
    return () => { active = false; window.clearInterval(timer); };
  }, []);

  useEffect(() => {
    if (!notice) return;
    const timer = window.setTimeout(() => setNotice(""), 3600);
    return () => window.clearTimeout(timer);
  }, [notice]);

  async function login(authToken: string, currentUser: User, slug: string) {
    localStorage.setItem("severtech-portal-token", authToken);
    localStorage.setItem("severtech-portal-org", slug);
    setToken(authToken);
    setOrganization(slug);
    setUser(currentUser);
    setError("");
    await loadWorkspace(authToken);
  }

  function logout() {
    localStorage.removeItem("severtech-portal-token");
    localStorage.removeItem("severtech-portal-org");
    setToken(""); setUser(null); setTickets([]); setSelected(null); setEditor(null);
    setOrganization(DEFAULT_ORG); setError("");
  }

  async function openTicket(item: TicketItem) {
    setError("");
    try { setSelected(await request<TicketItem>(`/tickets/${item.id}`, token)); }
    catch (reason) { setError(getErrorMessage(reason)); }
  }

  async function saveTicket(payload: TicketPayload) {
    if (!user) return;
    setSaving(true); setError("");
    try {
      const editing = typeof editor === "object" && editor !== null;
      const result = await request<TicketItem>(editing ? `/tickets/${editor.id}` : "/tickets", token, {
        method: editing ? "PATCH" : "POST",
        body: JSON.stringify(payload),
      });
      setTickets((current) => editing ? current.map((item) => item.id === result.id ? result : item) : [result, ...current]);
      setSelected(result); setEditor(null);
      setNotice(editing ? "Изменения сохранены" : "Обращение отправлено в поддержку");
    } finally {
      setSaving(false);
    }
  }

  async function deleteTicket(item: TicketItem) {
    if (!window.confirm(`Удалить обращение «${item.title}»? Оно исчезнет из вашей активной истории.`)) return;
    setError("");
    try {
      await request<void>(`/tickets/${item.id}`, token, { method: "DELETE" });
      setTickets((current) => current.filter((ticket) => ticket.id !== item.id));
      setSelected(null); setNotice("Обращение удалено");
    } catch (reason) { setError(getErrorMessage(reason)); }
  }

  const filtered = useMemo(() => tickets.filter((item) => {
    const searchMatch = `${item.title} ${item.description} ${item.id}`.toLowerCase().includes(search.toLowerCase());
    const filterMatch = filter === "all" || (filter === "active" && !["resolved", "closed"].includes(item.status)) || (filter === "resolved" && item.status === "resolved") || (filter === "closed" && item.status === "closed");
    return searchMatch && filterMatch;
  }), [tickets, search, filter]);
  const openCount = tickets.filter((item) => !["resolved", "closed"].includes(item.status)).length;
  const resolvedCount = tickets.length - openCount;

  if (booting) return <main className="boot-screen"><div className="boot-mark"><Activity size={21} /></div><span>Открываем ваш портал…</span></main>;
  if (!token || !user) return <Login onLogin={login} />;

  return (
    <div className="portal-shell">
      <aside className="portal-sidebar">
        <div className="company-mark sidebar-mark"><div className="mark-icon"><Activity size={19} /></div><div><b>{COMPANY_NAME}</b><span>СЛУЖБА ПОДДЕРЖКИ</span></div></div>
        <div className="workspace-label">ЛИЧНЫЙ КАБИНЕТ</div>
        <button className="sidebar-link sidebar-link-active" onClick={() => setSelected(null)}><TicketIcon size={18} /><span>Мои обращения</span><b>{tickets.length}</b></button>
        <button className="sidebar-create" onClick={() => { setError(""); setEditor("create"); }}><Plus size={17} /> Создать обращение</button>
        <div className="sidebar-bottom">
          <div className="help-card"><div className="help-icon"><Headphones size={17} /></div><b>Нужна помощь?</b><p>Команда поддержки на связи в рабочие дни.</p><span><i /> Пн–Пт, 09:00–18:00</span></div>
          <div className="sidebar-user"><div className="user-initial">{user.fullName.trim().charAt(0).toUpperCase() || "С"}</div><div className="sidebar-user-copy"><b>{user.fullName}</b><span>{user.email}</span></div><button className="logout-icon" onClick={logout} title="Выйти" aria-label="Выйти"><LogOut size={17} /></button></div>
        </div>
      </aside>

      <main className="portal-main">
        <header className="portal-topbar">
          <div className="breadcrumbs">Портал сотрудника <ChevronRight size={14} /><b>{selected ? "Обращение" : "Мои обращения"}</b></div>
          <div className="topbar-right"><button className="refresh-button" onClick={() => void loadWorkspace(token)} disabled={loading} title="Обновить обращения" aria-label="Обновить обращения"><RefreshCw size={15} className={loading ? "spin" : ""} /></button><span className={`connection ${apiOnline ? "online" : apiOnline === false ? "offline" : "checking"}`}><i />{apiOnline ? "Сервис доступен" : apiOnline === false ? "Нет связи с сервисом" : "Проверяем связь"}</span><div className="topbar-divider" /><div className="topbar-user"><div className="user-initial small-initial">{user.fullName.trim().charAt(0).toUpperCase() || "С"}</div><span>{user.fullName.split(" ")[0]}</span></div></div>
        </header>

        <div className="content-wrap">
          {error && <div className="error-banner" role="alert"><span>{getErrorMessage(new Error(error))}</span><button aria-label="Закрыть уведомление" onClick={() => setError("")}><X size={16} /></button></div>}
          {selected ? (
            <TicketDetails item={selected} user={user} onBack={() => { setSelected(null); setError(""); }} onEdit={() => { setError(""); setEditor(selected); }} onDelete={() => void deleteTicket(selected)} />
          ) : (
            <>
              <section className="welcome-panel">
                <div className="welcome-copy"><span className="eyebrow">ТЕХНИЧЕСКАЯ ПОДДЕРЖКА {COMPANY_NAME.toUpperCase()}</span><h1>Здравствуйте, {user.fullName.split(" ")[0]}.</h1><p>Создавайте обращения и следите за тем, как команда помогает решить вопрос.</p></div>
                <div className="welcome-art"><div className="art-disc"><Activity size={25} /></div><span className="art-orbit orbit-a" /><span className="art-orbit orbit-b" /><i className="orbit-dot dot-a" /><i className="orbit-dot dot-b" /></div>
              </section>

              <div className="summary-grid">
                <div className="summary-card"><div className="summary-icon total-icon"><TicketIcon size={18} /></div><div><span>Всего обращений</span><b>{tickets.length}</b></div><small>За всё время</small></div>
                <div className="summary-card"><div className="summary-icon active-icon"><Clock3 size={18} /></div><div><span>В процессе</span><b>{openCount}</b></div><small>Открытые вопросы</small></div>
                <div className="summary-card"><div className="summary-icon resolved-icon"><Check size={18} /></div><div><span>Завершено</span><b>{resolvedCount}</b></div><small>Решённые и закрытые</small></div>
              </div>

              <section className="tickets-section">
                <div className="section-heading"><div><span className="eyebrow">ВАША ИСТОРИЯ</span><h2>Мои обращения <span>{tickets.length}</span></h2></div><button className="button button-primary" onClick={() => { setError(""); setEditor("create"); }}><Plus size={17} /> Новое обращение</button></div>
                <div className="ticket-toolbar">
                  <div className="filter-tabs" role="tablist" aria-label="Фильтр обращений">{filters.map(([value, label]) => <button key={value} role="tab" aria-selected={filter === value} className={filter === value ? "filter-tab selected" : "filter-tab"} onClick={() => setFilter(value)}>{label}</button>)}</div>
                  <label className="search-box"><Search size={16} /><input placeholder="Найти обращение" value={search} onChange={(event) => setSearch(event.target.value)} /></label>
                </div>
                {loading ? <div className="loading-state"><span className="loader" /> Загружаем обращения…</div> : filtered.length ? <div className="ticket-list">{filtered.map((item) => <TicketCard key={item.id} item={item} onOpen={() => void openTicket(item)} />)}</div> : tickets.length ? <div className="empty-state"><div className="empty-icon"><Search size={21} /></div><h3>Ничего не найдено</h3><p>Измените запрос или выберите другой статус.</p><button className="button button-quiet" onClick={() => { setSearch(""); setFilter("all"); }}>Сбросить фильтры</button></div> : <div className="empty-state"><div className="empty-icon"><FileText size={22} /></div><h3>Пока нет обращений</h3><p>Если возникла проблема, создайте заявку — она появится здесь.</p><button className="button button-primary" onClick={() => setEditor("create")}><Plus size={16} /> Создать обращение</button></div>}
                <div className="list-footer"><span><ShieldCheck size={14} />{user.role === "employee" ? "История видна только вам и команде поддержки" : "Вы видите обращения организации в рамках своей роли"}</span><span>{organization}</span></div>
              </section>
            </>
          )}
          <footer className="portal-footer"><span>{COMPANY_NAME} <i>·</i> Центр поддержки сотрудников</span><span><Activity size={13} /> Работаем, чтобы всё работало</span></footer>
        </div>
      </main>

      {editor && <TicketForm initial={typeof editor === "object" ? editor : undefined} busy={saving} onClose={() => setEditor(null)} onSave={saveTicket} />}
      {notice && <div className="toast"><CheckCircle2 size={17} />{notice}</div>}
    </div>
  );
}

createRoot(document.getElementById("root")!).render(<React.StrictMode><App /></React.StrictMode>);
