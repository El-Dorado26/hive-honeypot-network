import { useEffect, useState } from 'react'
import './App.css'

const API = '/api/v1'

async function request(path, options = {}) {
  const token = sessionStorage.getItem('hive_token')
  const response = await fetch(`${API}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  })

  const text = await response.text()
  let data
  try { data = text ? JSON.parse(text) : {} } catch { data = { error: text } }

  if (!response.ok) {
    throw new Error(data.error || data.message || text || `Request failed (${response.status})`)
  }
  return data
}

function App() {
  const [token, setToken] = useState(sessionStorage.getItem('hive_token'))
  const [user, setUser] = useState(() => {
    try { return JSON.parse(sessionStorage.getItem('hive_user')) } catch { return null }
  })
  const [page, setPage] = useState('Dashboard')
  const [events, setEvents] = useState([])
  const [alerts, setAlerts] = useState([])
  const [rules, setRules] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [source, setSource] = useState('')
  const [eventType, setEventType] = useState('')
  const [ruleName, setRuleName] = useState('')
  const [ruleDescription, setRuleDescription] = useState('')
  const [conditions, setConditions] = useState('{\n  "event_type": "login_attempt"\n}')

  function logout() {
    sessionStorage.removeItem('hive_token')
    sessionStorage.removeItem('hive_user')
    setToken(null)
    setUser(null)
    setEvents([])
    setAlerts([])
    setRules([])
  }

  async function login(e) {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const result = await fetch(`${API}/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      })
      const data = await result.json()
      if (!result.ok) throw new Error(data.error || 'Login failed')
      sessionStorage.setItem('hive_token', data.token)
      sessionStorage.setItem('hive_user', JSON.stringify(data.user))
      setToken(data.token)
      setUser(data.user)
      setPassword('')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  async function loadData() {
    setLoading(true)
    setError('')
    try {
      if (page === 'Dashboard' || page === 'Events') {
        const query = new URLSearchParams({ page: '1', limit: '50' })
        if (page === 'Events' && source.trim()) query.set('source', source.trim())
        if (page === 'Events' && eventType.trim()) query.set('event_type', eventType.trim())
        const data = await request(`/events?${query}`)
        setEvents(data.events || [])
      }
      if (page === 'Dashboard' || page === 'Alerts') {
        const data = await request('/alerts?limit=100&offset=0')
        setAlerts(data.alerts || [])
      }
      if (page === 'Dashboard' || page === 'Rules') {
        const data = await request('/rules')
        setRules(data.rules || [])
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (token) loadData()
  }, [token, page])

  async function updateAlert(alert, status) {
    setError('')
    setNotice('')
    try {
      await request(`/alerts/${alert.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ status }),
      })
      setNotice(`Alert #${alert.id} updated to ${status}.`)
      loadData()
    } catch (err) { setError(err.message) }
  }

  async function createRule(e) {
    e.preventDefault()
    setError('')
    setNotice('')
    try {
      const parsedConditions = JSON.parse(conditions)
      await request('/rules', {
        method: 'POST',
        body: JSON.stringify({
          name: ruleName,
          description: ruleDescription,
          conditions: parsedConditions,
        }),
      })
      setRuleName('')
      setRuleDescription('')
      setNotice('Detection rule created successfully.')
      loadData()
    } catch (err) {
      setError(err instanceof SyntaxError ? 'Conditions must be valid JSON.' : err.message)
    }
  }

  if (!token) {
    return (
      <main className="login-screen">
        <form className="login-card" onSubmit={login}>
          <div className="brand-mark">H</div>
          <p className="eyebrow">HONEYPOT INTELLIGENCE PLATFORM</p>
          <h1>Welcome to HIVE</h1>
          <p className="muted">Sign in to access your security environment.</p>
          {error && <div className="alert error">{error}</div>}
          <label>Username</label>
          <input value={username} onChange={e => setUsername(e.target.value)} placeholder="Enter username" required />
          <label>Password</label>
          <input type="password" value={password} onChange={e => setPassword(e.target.value)} placeholder="Enter password" required />
          <button className="primary full" disabled={loading}>{loading ? 'Signing in…' : 'Sign in'}</button>
          <p className="login-foot">HIVE · Security monitoring and threat visibility</p>
        </form>
      </main>
    )
  }

  const nav = [
    ['Dashboard', '◫'],
    ['Events', '⌁'],
    ['Alerts', '⚑'],
    ['Rules', '◇'],
    ['Audit', '≡'],
  ]

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><div className="brand-mark small">H</div><div><strong>HIVE</strong><span>SECURITY PLATFORM</span></div></div>
        <div className="nav-label">WORKSPACE</div>
        <nav>
          {nav.map(([name, symbol]) => (
            <button key={name} className={`nav-item ${page === name ? 'active' : ''}`} onClick={() => { setPage(name); setError(''); setNotice('') }}>
              <span className="nav-symbol">{symbol}</span>{name}
              {name === 'Alerts' && alerts.length > 0 && <span className="nav-count">{alerts.length}</span>}
            </button>
          ))}
        </nav>
        <div className="sidebar-bottom">
          <div className="status-dot" /> API connection
          <span className="api-status">Connected through local proxy</span>
        </div>
      </aside>

      <main className="main-area">
        <header className="topbar">
          <div><span className="breadcrumb">HIVE / </span><strong>{page}</strong></div>
          <div className="profile">
            <div className="avatar">{(user?.username || 'U').slice(0, 1).toUpperCase()}</div>
            <div className="profile-info"><strong>{user?.username || 'User'}</strong><span>{user?.role || 'USER'}</span></div>
            <button className="logout" onClick={logout}>Sign out</button>
          </div>
        </header>

        <section className="content">
          <div className="page-heading">
            <div>
              <p className="eyebrow">SECURITY OPERATIONS</p>
              <h1>{page}</h1>
              <p className="muted">{{
                Dashboard: 'Your environment at a glance.',
                Events: 'Review and filter activity collected by your honeypots.',
                Alerts: 'Investigate and manage detected security alerts.',
                Rules: 'Configure the conditions used to detect suspicious activity.',
                Audit: 'Security activity and administrative audit records.',
              }[page]}</p>
            </div>
            {page !== 'Audit' && <button className="secondary" onClick={loadData}>↻ Refresh data</button>}
          </div>

          {error && <div className="alert error">{error}</div>}
          {notice && <div className="alert success">{notice}</div>}
          {loading && <p className="muted loading">Loading data…</p>}

          {page === 'Dashboard' && <>
            <div className="stat-grid">
              <Stat title="Collected events" value={events.length} note="Latest 50 events" icon="⌁" />
              <Stat title="Security alerts" value={alerts.length} note="Retrieved alerts" icon="⚑" />
              <Stat title="Detection rules" value={rules.length} note="Configured rules" icon="◇" />
              <Stat title="Enabled rules" value={rules.filter(r => r.enabled).length} note="Currently active" icon="✓" />
            </div>
            <div className="panel">
              <div className="panel-heading"><div><h2>Recent events</h2><p className="muted">Latest activity received by HIVE</p></div><button className="text-button" onClick={() => setPage('Events')}>View all →</button></div>
              <EventTable rows={events.slice(0, 8)} />
            </div>
            <div className="panel">
              <div className="panel-heading"><div><h2>Recent alerts</h2><p className="muted">Most recently retrieved alerts</p></div><button className="text-button" onClick={() => setPage('Alerts')}>View all →</button></div>
              <AlertTable rows={alerts.slice(0, 5)} onUpdate={updateAlert} />
            </div>
          </>}

          {page === 'Events' && <>
            <div className="panel filters">
              <input value={source} onChange={e => setSource(e.target.value)} placeholder="Filter by source (e.g. ssh-honeypot)" />
              <input value={eventType} onChange={e => setEventType(e.target.value)} placeholder="Filter by event type" />
              <button className="primary" onClick={loadData}>Apply filters</button>
              <button className="secondary" onClick={() => { setSource(''); setEventType(''); setTimeout(loadData, 0) }}>Clear</button>
            </div>
            <div className="panel"><div className="panel-heading"><div><h2>Event records</h2><p className="muted">{events.length} records on this page</p></div></div><EventTable rows={events} /></div>
          </>}

          {page === 'Alerts' && <div className="panel"><div className="panel-heading"><div><h2>Alert queue</h2><p className="muted">{alerts.length} alerts retrieved</p></div></div><AlertTable rows={alerts} onUpdate={updateAlert} /></div>}

          {page === 'Rules' && <>
            <div className="panel">
              <div className="panel-heading"><div><h2>Create detection rule</h2><p className="muted">Conditions support source, sources, event_type, and result.</p></div></div>
              <form className="rule-form" onSubmit={createRule}>
                <label>Rule name</label><input value={ruleName} onChange={e => setRuleName(e.target.value)} placeholder="e.g. SSH login attempt" required />
                <label>Description</label><input value={ruleDescription} onChange={e => setRuleDescription(e.target.value)} placeholder="Describe what this rule detects" />
                <label>Conditions (JSON object)</label><textarea value={conditions} onChange={e => setConditions(e.target.value)} rows="5" required />
                <button className="primary" disabled={loading}>Create rule</button>
              </form>
            </div>
            <div className="panel"><div className="panel-heading"><div><h2>Detection rules</h2><p className="muted">{rules.length} configured rules</p></div></div><RuleTable rows={rules} /></div>
          </>}

          {page === 'Audit' && <div className="panel empty-state"><div className="empty-icon">≡</div><h2>Audit log endpoint not available yet</h2><p className="muted">HIVE currently records successful rule-management actions in the database, but the backend does not yet expose an API to retrieve audit records. This page will become active when that endpoint is implemented.</p></div>}
        </section>
      </main>
    </div>
  )
}

function Stat({ title, value, note, icon }) {
  return <div className="stat-card"><div className="stat-top"><span>{title}</span><span className="stat-icon">{icon}</span></div><strong>{value}</strong><small>{note}</small></div>
}

function EventTable({ rows }) {
  if (!rows.length) return <Empty text="No events found." />
  return <div className="table-wrap"><table><thead><tr><th>ID</th><th>Source</th><th>Event type</th><th>Occurred at</th><th>Event data</th></tr></thead><tbody>
    {rows.map((e, i) => <tr key={e.id ?? i}><td>#{e.id}</td><td>{e.source}</td><td><span className="tag">{e.event_type}</span></td><td>{formatDate(e.occurred_at)}</td><td className="json-cell">{JSON.stringify(e.event_data)}</td></tr>)}
  </tbody></table></div>
}

function AlertTable({ rows, onUpdate }) {
  if (!rows.length) return <Empty text="No alerts found." />
  return <div className="table-wrap"><table><thead><tr><th>ID</th><th>Rule</th><th>Event</th><th>Status</th><th>Created</th><th>Actions</th></tr></thead><tbody>
    {rows.map((a, i) => <tr key={a.id ?? i}><td>#{a.id}</td><td>{a.rule_name || a.rule_id || '—'}</td><td>{a.event_id ? `#${a.event_id}` : '—'}</td><td><span className={`status ${String(a.status || 'NEW').toLowerCase()}`}>{a.status || 'NEW'}</span></td><td>{formatDate(a.created_at || a.createdAt)}</td><td className="actions">
      {String(a.status).toUpperCase() === 'NEW' && <button className="mini-button" onClick={() => onUpdate(a, 'ACKNOWLEDGED')}>Acknowledge</button>}
      {String(a.status).toUpperCase() === 'ACKNOWLEDGED' && <button className="mini-button" onClick={() => onUpdate(a, 'RESOLVED')}>Resolve</button>}
      {String(a.status).toUpperCase() === 'RESOLVED' && <span className="muted">Completed</span>}
    </td></tr>)}
  </tbody></table></div>
}

function RuleTable({ rows }) {
  if (!rows.length) return <Empty text="No detection rules configured." />
  return <div className="table-wrap"><table><thead><tr><th>ID</th><th>Name</th><th>Description</th><th>Conditions</th><th>Status</th></tr></thead><tbody>
    {rows.map((r, i) => <tr key={r.id ?? i}><td>#{r.id}</td><td>{r.name}</td><td>{r.description || '—'}</td><td className="json-cell">{JSON.stringify(r.conditions)}</td><td><span className={`status ${r.enabled ? 'active-status' : 'resolved'}`}>{r.enabled ? 'Enabled' : 'Disabled'}</span></td></tr>)}
  </tbody></table></div>
}

function Empty({ text }) { return <div className="empty">{text}</div> }
function formatDate(value) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

export default App
