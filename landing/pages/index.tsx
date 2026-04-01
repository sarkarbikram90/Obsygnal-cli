import Head from 'next/head'
import '../styles/globals.css'

export default function Home(){
  return (
    <div className="page">
      <Head><title>Obsygnal — Landing</title></Head>
      <main className="container">
        <h1>Obsygnal</h1>
        <p>Modular AI agent platform — simple, extensible, observable.</p>
        <section className="card">
          <h3>Architecture</h3>
          <pre className="muted">User → Web → Backend → Agent → Storage</pre>
        </section>
      </main>
    </div>
  )
}
