import {useEffect, useState} from 'react'
import Head from 'next/head'
import TaskList from '../components/TaskList'
import '../styles/globals.css'

export default function Tasks() {
  const [tasks, setTasks] = useState([])
  const [error, setError] = useState('')

  useEffect(() => {
    const token = localStorage.getItem('obsy_token')
    if (!token) { setError('Not authenticated — use CLI to login or add token to localStorage as "obsy_token"') ; return }
    fetch(`${process.env.NEXT_PUBLIC_API || 'http://localhost:8080'}/tasks`, { headers: { Authorization: `Bearer ${token}` } })
      .then(r => r.json())
      .then(d => setTasks(Array.isArray(d) ? d : []))
      .catch(e => setError(String(e)))
  }, [])

  return (
    <div className="page">
      <Head><title>Tasks — Obsygnal</title></Head>
      <main className="container">
        <h1>Tasks</h1>
        {error && <div className="error">{error}</div>}
        <TaskList tasks={tasks} />
      </main>
    </div>
  )
}
