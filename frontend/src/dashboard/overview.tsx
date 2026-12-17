import { ArrowDownLeft, ArrowRight, ArrowUpRight, ChevronRight, Landmark, PiggyBank } from "lucide-react"
import { Link } from "react-router"

import { formatCents } from "@/lib/format"

import { CategoryIcon, categoryLink, change, Delta } from "./categories"
import { signed } from "./format"
import { Margin, type Estimate } from "./margin"
import type { Balance, Category, Flow } from "./models"
import { Pace, type Point } from "./pace"

export interface OverviewData {
  flow: Flow
  categories: Category[]
  balances: (Balance | null)[]
  daily: Point[]
  forecast: Estimate | null
}

function CashFlow({ flow }: { flow: Flow }) {
  const { month, rate } = flow
  const metrics = [
    ["Entrate", "deposit", flow.incomeCents, ArrowDownLeft, "mint"],
    ["Uscite", "withdrawal", flow.expenseCents, ArrowUpRight, "peach"],
    ["Risparmio", "cashflow", flow.savingsCents, PiggyBank, "lilac"],
  ] as const
  return (
    <section className="panel flow" aria-label="Flusso del mese">
      <div className="metrics">
        {metrics.map(([label, kind, value, Icon, tone]) => (
          <Link key={kind} to={`/movimenti?month=${month}&kind=${kind}`}>
            <span><i className={"symbol " + tone}><Icon size={17} /></i>{label}</span>
            <strong>{formatCents(value)}</strong>
          </Link>
        ))}
      </div>
      {rate === null ? <p className="muted">Nessuna entrata registrata nel mese.</p> : (
        <div className="savings-rate">
          <div className="flex items-center justify-between"><span>Tasso di risparmio</span><strong>{rate.toLocaleString("it-IT", { maximumFractionDigits: 1 })}%</strong></div>
          <div className="track"><span style={{ width: String(Math.min(100, Math.max(0, rate))) + "%" }} /></div>
        </div>
      )}
    </section>
  )
}

function Changes({ categories, month }: { categories: Category[]; month: string }) {
  const compare = categories.some(c => c.typicalCents !== null)
  const missing = categories.find(c => !c.id && c.count > 0)
  const rows = categories.filter(c => c.id && (compare ? change(c) !== 0 : c.count > 0))
  if (compare) rows.sort((a, b) => Math.abs(change(b)) - Math.abs(change(a)))
  return (
    <section className="panel changes">
      <div className="panel-heading">
        <h2>{compare ? "Cosa è cambiato" : "Spese principali"}</h2>
        <Link className="text-link" to={"/spese?month=" + month}>Tutte <ArrowRight size={16} /></Link>
      </div>
      <p className="muted">{compare ? "Variazioni rispetto alla spesa abituale" : "Categorie con le uscite maggiori"}</p>
      <div className="row-group">
        {rows.slice(0, 4).map(c => (
          <Link className="list-row" key={c.id} to={categoryLink(month, c.id)}>
            <CategoryIcon name={c.name} />
            <span>{c.name}</span>
            <strong>{formatCents(c.cents)}</strong>
            {compare && <Delta value={change(c)} />}
          </Link>
        ))}
        {!rows.length && <p className="empty">{compare ? "Nessuna variazione." : "Nessuna spesa classificata."}</p>}
      </div>
      {missing && <Link className="list-row unclassified" to={categoryLink(month, "")}>
        <CategoryIcon name={missing.name} />
        <span>{missing.name}<small>{missing.count} {missing.count === 1 ? "movimento" : "movimenti"}</small></span>
        <strong>{formatCents(missing.cents)}</strong>
        <ChevronRight size={18} />
      </Link>}
    </section>
  )
}

function Worth({ balances, month }: { balances: (Balance | null)[]; month: string }) {
  const latest = balances.at(-1)
  const baseline = balances[0]
  const delta = baseline && latest ? latest.netCents - baseline.netCents : null
  const values = balances.map(b => b?.netCents ?? 0)
  const min = Math.min(...values)
  const span = Math.max(1, Math.max(...values) - min)
  return (
    <Link to={`/patrimonio?month=${month}&months=3`} className="panel net-summary">
      <div>
        <h2><Landmark size={19} /> Patrimonio netto</h2>
        <strong>{latest ? formatCents(latest.netCents) : "Saldo non disponibile"}</strong>
      </div>
      {delta !== null && <span className="muted"><b className={delta >= 0 ? "positive" : "negative"}>{signed(delta)}</b> in 3 mesi</span>}
      {balances.every(Boolean) && <svg viewBox="0 0 210 54" className="spark" aria-hidden="true">
        <polyline fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round" points={values.map((v, i) => `${i * 70},${48 - (v - min) / span * 42}`).join(" ")} />
      </svg>}
      <span className="text-link">Vedi patrimonio <ArrowRight size={16} /></span>
    </Link>
  )
}

export function Overview({ data, asOf, today }: { data: OverviewData; asOf: string; today: string }) {
  const month = data.flow.month
  return (
    <div className="stack">
      <div className="summary-grid">
        <Margin forecast={data.forecast} savings={data.flow.savingsCents} asOf={asOf} today={today} />
        <CashFlow flow={data.flow} />
      </div>
      <div className="insights-grid">
        <Pace month={month} daily={data.daily} />
        <Changes categories={data.categories} month={month} />
      </div>
      <Worth balances={data.balances} month={month} />
    </div>
  )
}
