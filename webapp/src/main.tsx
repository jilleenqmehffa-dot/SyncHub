import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import './style.css'

type Status = 'checking' | 'ok' | 'unavailable'

function App() {
  const [status, setStatus] = useState<Status>('checking')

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
    const timer = window.setInterval(() => void checkReadiness(), 2000)
    return () => window.clearInterval(timer)
  }, [])

  return (
    <main>
      <h1>SyncHub</h1>
      <p>SPEC-00 · 浏览器经 Vite 代理检查 Go API 和 PostgreSQL</p>
      <p role="status">数据库连接：{status === 'checking' ? '检查中' : status === 'ok' ? '正常' : '不可用'}</p>
      <button onClick={() => void checkReadiness()}>重新检查</button>
    </main>
  )
}

createRoot(document.getElementById('root')!).render(<App />)
