import { useMemo, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import {
  ArrowUpRight,
  Check,
  CircleAlert,
  Clock3,
  ExternalLink,
  FileSearch,
  GitBranch,
  LoaderCircle,
  Network,
  Search,
  ShieldCheck,
  Sparkles,
} from 'lucide-react'

type Source = {
  title: string
  url: string
  source_type: string
  snippet?: string
  retrieved_at: string
  metadata?: Record<string, string | number>
}

type Brief = {
  request: { topic_or_comparison: string; constraints?: string; depth?: string }
  executive_verdict: string
  comparison_matrix: Array<{ dimension: string; option_a: string; option_b: string }>
  key_tradeoffs: string[]
  decision_rules: string[]
  verified_sources: Source[]
  markdown: string
  used_live_model: boolean
}

const apiBase = import.meta.env.VITE_API_BASE_URL ?? ''
const samplePrompts = [
  'Temporal vs Prefect for 10k Python jobs/day',
  'Postgres vs DynamoDB for a multi-tenant SaaS',
  'Kafka vs NATS for event-driven microservices',
]

const stages = [
  'Decomposing research questions',
  'Querying docs and GitHub',
  'Cross-verifying claims on Nebius',
  'Compiling citation-verified brief',
]

function App() {
  const [topic, setTopic] = useState(samplePrompts[0])
  const [constraints, setConstraints] = useState('Python stack, 10k jobs/day, stateful workflows')
  const [depth, setDepth] = useState<'quick' | 'deep'>('quick')
  const [brief, setBrief] = useState<Brief | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [stage, setStage] = useState(-1)

  const optionNames = useMemo(() => {
    const parts = topic.split(/\s+(?:vs\.?|versus)\s+/i)
    return parts.length === 2 ? parts : ['Option A', 'Option B']
  }, [topic])

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (topic.trim().length < 3 || loading) return
    setLoading(true)
    setError('')
    setBrief(null)
    setStage(0)
    const timer = window.setInterval(() => setStage((current) => Math.min(current + 1, 3)), 1200)
    try {
      const response = await fetch(`${apiBase}/research`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ topic_or_comparison: topic.trim(), constraints: constraints.trim(), depth }),
      })
      if (!response.ok) throw new Error(await response.text() || `Request failed (${response.status})`)
      setBrief((await response.json()) as Brief)
      setStage(3)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'SpecSight could not complete the research job.')
    } finally {
      window.clearInterval(timer)
      setLoading(false)
    }
  }

  return (
    <div className="app-shell">
      <header className="topbar">
        <a className="brand" href="/" aria-label="SpecSight home">
          <span className="brand-mark"><Sparkles size={16} /></span>
          <span>Spec<span className="brand-accent">Sight</span></span>
        </a>
        <div className="topbar-right">
          <span className="status-dot"><span /> Research engine online</span>
          <a className="ghost-link" href="https://github.com" target="_blank" rel="noreferrer">GitHub <ArrowUpRight size={14} /></a>
        </div>
      </header>

      <main>
        <section className="hero">
          <h1>Make the right call<br /><em>with the evidence.</em></h1>
          <p className="hero-copy"><strong>SpecSight is a technical research agent for engineers, tech leads, and builder agents.</strong> It compares tools and architectures by gathering documentation, repository signals, limits, and trade-offs into one decision-ready brief.</p>
          <div className="purpose-note"><ShieldCheck size={16} /><span><strong>What you get:</strong> a recommendation with visible evidence. When live model or source evidence is unavailable, SpecSight labels claims <code>[UNVERIFIED]</code> instead of pretending certainty.</span></div>
        </section>

        <section className="workspace-grid">
          <form className="research-card" onSubmit={submit}>
            <div className="card-heading">
              <div>
                <span className="section-kicker">01 / QUESTION</span>
                <h2>What are you evaluating?</h2>
              </div>
              <div className="model-pill"><span /> NEBIUS READY</div>
            </div>

            <label className="field-label" htmlFor="topic">Technical question or comparison</label>
            <div className="textarea-wrap">
              <Search size={18} />
              <textarea id="topic" value={topic} onChange={(event) => setTopic(event.target.value)} rows={3} placeholder="e.g. Temporal vs Prefect for stateful workflows" />
            </div>
            <div className="suggestions">
              {samplePrompts.map((prompt) => <button type="button" key={prompt} onClick={() => setTopic(prompt)}>{prompt}</button>)}
            </div>

            <label className="field-label" htmlFor="constraints">Constraints <span>OPTIONAL</span></label>
            <input id="constraints" value={constraints} onChange={(event) => setConstraints(event.target.value)} placeholder="Scale, stack, budget, latency, hosting model..." />

            <div className="form-row">
              <div className="depth-field">
                <span className="field-label">Research depth</span>
                <div className="segmented-control">
                  <button type="button" className={depth === 'quick' ? 'active' : ''} onClick={() => setDepth('quick')}><Clock3 size={14} /> Quick <small>~15s</small></button>
                  <button type="button" className={depth === 'deep' ? 'active' : ''} onClick={() => setDepth('deep')}><FileSearch size={14} /> Deep <small>~40s</small></button>
                </div>
              </div>
              <button className="submit-button" disabled={loading || topic.trim().length < 3} type="submit">
                {loading ? <LoaderCircle className="spin" size={18} /> : <Sparkles size={18} />}
                {loading ? 'Researching...' : 'Start research'}
                {!loading && <ArrowUpRight size={16} />}
              </button>
            </div>
            {error && <div className="error-box"><CircleAlert size={17} /> {error}</div>}
          </form>

          <aside className="trust-panel">
            <div className="section-kicker">HOW IT WORKS</div>
            <h3>Four steps to<br /><em>a confident decision.</em></h3>
            <div className="step-list">
              <Step icon={<Network size={17} />} number="01" title="Decompose" text="Breaks your question into focused research threads." />
              <Step icon={<Search size={17} />} number="02" title="Retrieve" text="Searches official docs and GitHub in parallel." />
              <Step icon={<ShieldCheck size={17} />} number="03" title="Verify" text="Cross-checks claims against retrieved evidence." />
              <Step icon={<FileSearch size={17} />} number="04" title="Synthesize" text="Delivers a brief with source-linked trade-offs." />
            </div>
            <div className="powered-by"><span>POWERED BY</span><strong>FETCH.AI</strong><i>×</i><strong>NEBIUS</strong></div>
          </aside>
        </section>

        {loading && <section className="progress-card"><div className="progress-top"><span>LIVE RESEARCH JOB</span><span>{Math.min(stage + 1, 4)} / 4</span></div><div className="progress-track"><span style={{ width: `${Math.max(8, ((stage + 1) / 4) * 100)}%` }} /></div><div className="stage-row">{stages.map((name, index) => <div className={index <= stage ? 'stage active' : 'stage'} key={name}><span>{index < stage ? <Check size={12} /> : index === stage ? <LoaderCircle className="spin" size={12} /> : index + 1}</span>{name}</div>)}</div></section>}
        {brief && !brief.used_live_model && <div className="fallback-note standalone"><ShieldCheck size={15} /><span><strong>Fallback mode:</strong> this is a safe research template. Add <code>NEBIUS_API_KEY</code> and live search access for model-generated synthesis; unsupported claims remain marked <code>[UNVERIFIED]</code>.</span></div>}
        {brief && <BriefView brief={brief} options={optionNames} />}
        {!brief && !loading && <section className="empty-state"><span className="section-kicker">02 / ANSWER</span><div className="empty-icon"><Sparkles size={22} /></div><h2>Your brief will appear here</h2><p>Start with a comparison above. SpecSight will return the verdict, trade-offs, decision rules, and evidence index.</p></section>}
      </main>
      <footer><span>© 2026 SpecSight</span><span>Grounded research for builders and agents.</span><span className="footer-link"><GitBranch size={14} /> Open-source architecture</span></footer>
    </div>
  )
}

function Step({ icon, number, title, text }: { icon: ReactNode; number: string; title: string; text: string }) {
  return <div className="step"><div className="step-icon">{icon}</div><div><span className="step-number">{number}</span><strong>{title}</strong><p>{text}</p></div></div>
}

function BriefView({ brief, options }: { brief: Brief; options: string[] }) {
  return <section className="brief-card"><div className="brief-header"><div><span className="section-kicker">02 / ANSWER — ARCHITECTURAL TRADE-OFF BRIEF</span><h2>{brief.request.topic_or_comparison}</h2></div><span className={brief.used_live_model ? 'evidence-badge live' : 'evidence-badge'}>{brief.used_live_model ? <><span /> LIVE MODEL</> : <><ShieldCheck size={14} /> GROUNDED FALLBACK</>}</span></div><div className="verdict"><span className="verdict-label">EXECUTIVE VERDICT</span><p>{brief.executive_verdict}</p></div><div className="brief-columns"><div className="matrix-section"><div className="subheading"><span>COMPARISON MATRIX</span><span className="matrix-options"><b>{options[0]}</b><b>{options[1]}</b></span></div><div className="matrix">{brief.comparison_matrix.map((row) => <div className="matrix-row" key={row.dimension}><strong>{row.dimension}</strong><span>{row.option_a}</span><span>{row.option_b}</span></div>)}</div></div><div className="insights"><InsightSection title="Key trade-offs" items={brief.key_tradeoffs} /><InsightSection title="When to choose what" items={brief.decision_rules} /></div></div><div className="sources"><div className="subheading"><span>VERIFIED SOURCES INDEX</span><span>{brief.verified_sources.length} sources</span></div>{brief.verified_sources.length ? <div className="source-grid">{brief.verified_sources.map((source, index) => <a className="source" href={source.url} key={source.url} target="_blank" rel="noreferrer"><span className="source-index">{String(index + 1).padStart(2, '0')}</span><span className="source-detail"><strong>{source.title || source.url}</strong><small>{source.source_type} {source.metadata?.stars ? `· ${source.metadata.stars} stars` : ''}</small></span><ExternalLink size={15} /></a>)}</div> : <p className="unverified">No live sources retrieved. Claims are marked [UNVERIFIED].</p>}</div></section>
}

function InsightSection({ title, items }: { title: string; items: string[] }) {
  return <div className="insight-section"><div className="subheading">{title}</div>{items.map((item) => <div className="insight" key={item}><span>+</span><p>{item}</p></div>)}</div>
}

export default App
