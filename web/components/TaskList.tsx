import {motion} from 'framer-motion'

export default function TaskList({tasks}:{tasks:any[]}){
  if(!tasks || tasks.length===0) return <div className="empty">No tasks yet</div>
  return (
    <div className="grid">
      {tasks.map(t=> (
        <motion.div layout key={t.id} className="card" initial={{opacity:0, y:8}} animate={{opacity:1, y:0}}>
          <h3>{t.title}</h3>
          <div className="meta">Status: {t.status}</div>
        </motion.div>
      ))}
    </div>
  )
}
