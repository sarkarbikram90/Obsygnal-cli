import Link from 'next/link'
import Head from 'next/head'
import '../styles/globals.css'

export default function Home() {
  return (
    <div className="page">
      <Head>
        <title>Obsygnal — Dashboard</title>
      </Head>
      <main className="container">
        <h1>Obsygnal</h1>
        <p>Agent activity, logs, and task orchestration.</p>
        <div className="grid">
          <Link href="/tasks"><a className="card">View Tasks →</a></Link>
        </div>
      </main>
    </div>
  )
}
