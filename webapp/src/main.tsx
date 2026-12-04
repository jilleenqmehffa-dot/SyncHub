import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import './style.css'

type Status = 'checking' | 'ok' | 'unavailable'
type User = { id: string; username: string; email: string; display_name: string }

function App() {
  const [status, setStatus] = useState<Status>('checking')
  const [user, setUser] = useState<User | null>(null)
  const [checkingSession, setCheckingSession] = useState(true)
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  async function checkReadiness() {
    try {
      const response = await fetch('/readyz', { cache: 'no-store' })
      setStatus(response.ok ? 'ok' : 'unavailable')
    } catch {
      setStatus('unavailable')
    }
  }

  useEffect(() => {
    void checkReadiness()
    void fetch('/api/v1/me', { cache: 'no-store' }).then(async response => {
      if (response.ok) setUser(await response.json() as User)
    }).catch(() => setError('会话读取失败')).finally(() => setCheckingSession(false))
    const timer = window.setInterval(() => void checkReadiness(), 2000)
    return () => window.clearInterval(timer)
  }, [])

  async function signIn(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    try {
      const response = await fetch('/api/v1/sessions', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ login, password }) })
      if (!response.ok) { setError(response.status === 401 ? '账号或密码错误' : '登录失败'); return }
      setUser(await response.json() as User)
      setPassword('')
    } catch { setError('无法连接服务器') }
  }

  async function signOut() {
    setError('')
    try {
      const response = await fetch('/api/v1/sessions/current', { method: 'DELETE' })
      if (!response.ok) { setError('退出失败'); return }
      setUser(null)
    } catch { setError('无法连接服务器') }
  }

  return (
    <main>
      <h1>SyncHub</h1>
      <p>SyncHub 开发环境</p>
      <p role="status">数据库连接：{status === 'checking' ? '检查中' : status === 'ok' ? '正常' : '不可用'}</p>
      <button onClick={() => void checkReadiness()}>重新检查</button>
      {checkingSession ? <p>读取会话中…</p> : user ? <section><p>已登录：{user.display_name || user.username}（{user.email}）</p><button onClick={() => void signOut()}>退出登录</button></section> : <form onSubmit={event => void signIn(event)}><h2>登录</h2><label>用户名或邮箱<input value={login} onChange={event => setLogin(event.target.value)} autoComplete="username" required /></label><label>密码<input type="password" value={password} onChange={event => setPassword(event.target.value)} autoComplete="current-password" required /></label><button type="submit">登录</button></form>}
      {error && <p role="alert">{error}</p>}
    </main>
  )
}

createRoot(document.getElementById('root')!).render(<App />)
