import { ChartColumn, ChevronRight } from "lucide-react"
import { useState } from "react"
import { Link } from "react-router"

import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet"
import { formatCents } from "@/lib/format"

import { CategoryIcon, categoryLink, change, Delta } from "./categories"
import { dateName, monthName } from "./format"
import type { Estimate } from "./margin"
import type { Category, Flow, Total } from "./models"
import { Pace, type Point } from "./pace"

export interface SpendingData {
  flows: Flow[]
  daily: Point[]
  forecast: Estimate | null
  categories: Category[]
  merchants: Total[] | null
  largest: { id: string; description: string; destination: string; date: string; cents: number }[]
}

function History({ category, flows }: { category: Category; flows: Flow[] }) {
  const max = Math.max(1, ...category.history.map(v => v ?? 0))
  return (
    <Sheet>
      <SheetTrigger className="history" title={"Storico di " + category.name}><ChartColumn size={18} /><span className="sr-only">Storico di {category.name}</span></SheetTrigger>
      <SheetContent side="bottom" className="mobile-sheet">
        <SheetHeader>
          <SheetTitle>{category.name}</SheetTitle>
          <SheetDescription>Uscite mensili. Tocca un mese per vedere i movimenti.</SheetDescription>
        </SheetHeader>
        <div className="history-list">
        {category.history.map((v, i) => {
          const key = flows[i]!.month
          return (
            <Link to={categoryLink(key, category.id)} key={key}>
              <span>{monthName(key)}</span>
              <span className="track"><span style={{ width: String((v ?? 0) * 100 / max) + "%" }} /></span>
              <strong>{v === null ? "—" : formatCents(v)}</strong>
            </Link>
          )
        })}
      </div>
    </SheetContent>
    </Sheet>
  )
}

export function Spending({ data }: { data: SpendingData }) {
  const [sortChanges, setSortChanges] = useState(false)
  const { month, expenseCents } = data.flows.at(-1)!
  const merchants = data.merchants ?? []
  const categoryRows = data.categories.filter(c => c.count || c.typicalCents || c.history.some(Boolean))
  const canCompare = categoryRows.some(c => c.typicalCents !== null)
  if (sortChanges && canCompare) categoryRows.sort((a, b) => Math.abs(change(b)) - Math.abs(change(a)))
  const missing = data.categories.find(c => !c.id)
  return (
    <div className="stack">
      <div className="summary-grid">
        <section className="panel totals">
          <h2>Uscite del mese</h2>
          <Link className="hero-value" to={`/movimenti?month=${month}&kind=withdrawal`}>{formatCents(expenseCents)}</Link>
          <dl className="figures">
            <div><dt>Spesa abituale al mese</dt><dd>{data.forecast ? formatCents(data.forecast.typicalCents) : "—"}</dd></div>
            <div><dt>Senza categoria</dt><dd><Link to={categoryLink(month, "")}>{formatCents(missing?.cents ?? 0)}</Link></dd></div>
            {expenseCents > 0 && <div><dt>Quota classificata</dt><dd>{Math.round(100 - (missing?.cents ?? 0) / expenseCents * 100)}%</dd></div>}
          </dl>
        </section>
        <Pace daily={data.daily} month={month} />
      </div>
      <section className="panel breakdown">
        <div className="panel-heading">
          <h2>Per categoria</h2>
          {canCompare && <div className="segment">
            <button type="button" aria-pressed={!sortChanges} onClick={() => setSortChanges(false)}>Importo</button>
            <button type="button" aria-pressed={sortChanges} onClick={() => setSortChanges(true)}>Variazione</button>
          </div>}
        </div>
        <p className="muted">{canCompare ? "Variazione rispetto alla mediana allo stesso giorno. Apri lo storico per vedere i mesi precedenti." : "Apri lo storico per confrontare i mesi disponibili."}</p>
        {!expenseCents && <p className="empty">Nessuna spesa nel mese selezionato.</p>}
        <div className="row-group">
          {categoryRows.map(c => (
            <div key={c.id} className="category-row">
              <Link to={categoryLink(month, c.id)}>
                <CategoryIcon name={c.name} />
                <span>{c.name}</span>
                <span className="track"><span style={{ width: String(c.cents * 100 / (expenseCents || 1)) + "%" }} /></span>
                <strong>{formatCents(c.cents)}</strong>
                {canCompare && <Delta value={change(c)} />}
              </Link>
              <History category={c} flows={data.flows} />
            </div>
          ))}
        </div>
      </section>
      <div className="pair">
        <section className="panel">
          <h2>Principali esercenti</h2>
          {!merchants.length && <p className="empty">Nessun esercente nel periodo.</p>}
          <div className="row-group">
            {merchants.slice(0, 5).map(m => (
              <Link className="list-row" key={m.id} to={`/movimenti?month=${month}&kind=withdrawal&merchant=${encodeURIComponent(m.id)}`}>
                <span>{m.name}<small>{m.count} {m.count === 1 ? "movimento" : "movimenti"}</small></span>
                <strong>{formatCents(m.cents)}</strong><ChevronRight size={16} />
              </Link>
            ))}
          </div>
        </section>
        <section className="panel">
          <h2>Spese maggiori</h2>
          {!data.largest.length && <p className="empty">Nessuna uscita nel periodo.</p>}
          <div className="row-group">
            {data.largest.map(t => (
              <Link className="list-row" key={t.id} to={`/movimenti?month=${month}&journal=${encodeURIComponent(t.id)}`}>
                <span>{t.description || t.destination}<small>{dateName(t.date)} · {t.destination}</small></span>
                <strong>{formatCents(t.cents)}</strong><ChevronRight size={16} />
              </Link>
            ))}
          </div>
        </section>
      </div>
    </div>
  )
}
