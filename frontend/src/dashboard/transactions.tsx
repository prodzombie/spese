import { ArrowDownLeft, ArrowLeftRight, ArrowUpRight, ChevronLeft, ChevronRight, Search, SlidersHorizontal, X } from "lucide-react"
import { useState } from "react"
import { Link, useSearchParams } from "react-router"

import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet"
import { formatCents } from "@/lib/format"

import { dateName } from "./format"
import type { Flow } from "./models"

const kinds = { deposit: "Entrate", withdrawal: "Uscite", transfer: "Giroconti", cashflow: "Entrate e uscite" }

interface Journal {
  id: string
  groupId: string
  categoryId: string
  date: string
  description: string
  source: string
  destination: string
  kind: "withdrawal" | "deposit" | "transfer"
  cents: number
}

type Options = Record<string, string>

export interface TransactionsData {
  accounts: Options
  categories: Options
  merchants: Options
  flow: Flow
  page: number
  pages: number
  total: number
  rows: Journal[]
}

interface Props {
  data: TransactionsData
  asOf: string
  today: string
  fireflyUrl: string
}

function Filters({ data, asOf, today }: Omit<Props, "fireflyUrl">) {
  const [query, set] = useSearchParams()
  const [open, setOpen] = useState(false)
  const month = asOf.slice(0, 7)
  const choices: [string, string, Options][] = [
    ["kind", "Tipo", kinds],
    ["account", "Conto", data.accounts],
    ["category", "Categoria", { ...data.categories, none: "Senza categoria" }],
    ["merchant", "Esercente", data.merchants],
  ]
  function remove(key: string) {
    const next = new URLSearchParams(query)
    next.delete(key)
    if (key === "from") {
      next.delete("to")
      next.set("month", month)
    }
    next.delete("page")
    set(next)
  }
  return (
    <div className="filters">
      <form className="search" role="search" onSubmit={event => {
        event.preventDefault()
        const text = String(new FormData(event.currentTarget).get("q") ?? "").trim()
        if (!text) { remove("q"); return }
        const next = new URLSearchParams(query)
        next.set("q", text)
        next.delete("page")
        set(next)
      }}>
        <input aria-label="Cerca movimenti" name="q" type="search" key={query.get("q")} defaultValue={query.get("q") ?? ""} placeholder="Cerca nei movimenti" />
        <button type="submit" aria-label="Cerca"><Search size={18}/></button>
      </form>
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger className="action"><SlidersHorizontal size={17} /> Filtri</SheetTrigger>
        <SheetContent side="bottom" className="mobile-sheet">
          <SheetHeader>
            <SheetTitle>Filtra movimenti</SheetTitle>
            <SheetDescription>Seleziona un intervallo fino a 12 mesi.</SheetDescription>
          </SheetHeader>
          <form className="filter-fields" onSubmit={event => {
            event.preventDefault()
            const next = new URLSearchParams()
            if (query.has("q")) next.set("q", query.get("q")!)
            for (const [k, v] of new FormData(event.currentTarget)) if (typeof v === "string" && v) next.set(k, v)
            setOpen(false)
            set(next)
          }}>
            <div className="dates">
              <label>Dal<input name="from" type="date" required max={today} defaultValue={query.get("from") ?? month + "-01"}/></label>
              <label>Al<input name="to" type="date" required max={today} defaultValue={asOf}/></label>
            </div>
            {choices.map(([key, name, options]) => (
              <label key={key}>{name}
                <select name={key} defaultValue={query.get(key) ?? ""}>
                  <option value="">Qualsiasi</option>
                  {Object.entries(options).sort((a,b) => a[1].localeCompare(b[1], "it")).map(([id, value]) => <option value={id} key={id}>{value}</option>)}
                </select>
              </label>
            ))}
            <div className="filter-actions">
              <button type="button" onClick={() => { setOpen(false); set({ month }) }}>Azzera</button>
              <button type="submit" className="action">Applica filtri</button>
            </div>
          </form>
        </SheetContent>
      </Sheet>
      <div className="applied">
        {query.has("from") && <button onClick={() => remove("from")}>{query.get("from")} – {asOf}<X size={14} /></button>}
        {choices.map(([key,, options]) => {
          const id = query.get(key)
          return id && <button key={key} onClick={() => remove(key)}>{options[id] ?? id}<X size={14} /></button>
        })}
        {query.has("journal") && <button onClick={() => remove("journal")}>Singola operazione<X size={14} /></button>}
        {query.has("q") && <button onClick={() => remove("q")}>{query.get("q")}<X size={14} /></button>}
      </div>
    </div>
  )
}

function Movement({ row, category, url }: { row: Journal; category?: string; url: string }) {
  const incoming = row.kind === "deposit"
  const transfer = row.kind === "transfer"
  const Icon = transfer ? ArrowLeftRight : incoming ? ArrowDownLeft : ArrowUpRight
  const label = transfer ? "Giroconto" : category ?? "Senza categoria"
  const title = row.description || (incoming ? row.source : row.destination)
  const amount = (transfer ? "" : incoming ? "+" : "−") + formatCents(row.cents)
  return (
    <Sheet>
      <SheetTrigger className="list-row movement">
        <i className={"symbol " + (transfer ? "blue" : incoming ? "mint" : "peach")}><Icon size={18} /></i>
        <span>{title}<small>{dateName(row.date)} · {label}</small></span>
        <strong className={incoming ? "positive" : ""}>{amount}</strong>
        <ChevronRight size={16} />
      </SheetTrigger>
      <SheetContent side="bottom" className="mobile-sheet">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          <SheetDescription>{new Date(row.date + "T12:00Z").toLocaleDateString("it-IT", { dateStyle: "long", timeZone: "UTC" })}</SheetDescription>
        </SheetHeader>
        <div className="p-5">
          <dl className="figures">
            <div><dt>Importo</dt><dd>{amount}</dd></div>
            <div><dt>Da</dt><dd>{row.source}</dd></div>
            <div><dt>A</dt><dd>{row.destination}</dd></div>
            <div><dt>Categoria</dt><dd>{label}</dd></div>
          </dl>
          {url && <a className="action mt-5 w-full" target="_blank" rel="noreferrer" href={url + "/transactions/show/" + encodeURIComponent(row.groupId)}>Apri in Firefly III <ArrowUpRight size={18} /></a>}
        </div>
      </SheetContent>
    </Sheet>
  )
}

export function Transactions({ data, asOf, today, fireflyUrl }: Props) {
  const [search] = useSearchParams()
  function path(page: number) {
    const next = new URLSearchParams(search)
    next.set("page", String(page))
    return "?" + next.toString()
  }
  return (
    <div className="stack">
      <Filters data={data} asOf={asOf} today={today} />
      <section className="panel ledger-list">
        <h2>{data.total} {data.total === 1 ? "movimento" : "movimenti"}</h2>
        <div className="pair amounts">
          <div>Entrate<strong className="positive">{formatCents(data.flow.incomeCents)}</strong></div>
          <div>Uscite<strong>{formatCents(data.flow.expenseCents)}</strong></div>
        </div>
        {!data.total && <p className="empty">Nessun movimento corrisponde alla selezione.</p>}
        <div className="row-group">
          {data.rows.map(row => <Movement row={row} category={data.categories[row.categoryId]} url={fireflyUrl} key={row.id} />)}
        </div>
        {data.pages > 1 && <nav aria-label="Pagine" className="pagination">
          {data.page > 1 && <Link to={path(data.page - 1)}><ChevronLeft size={16} /> Precedente</Link>}
          <span>{data.page} / {data.pages}</span>
          {data.page < data.pages && <Link to={path(data.page + 1)}>Successiva <ChevronRight size={16}/></Link>}
        </nav>}
      </section>
    </div>
  )
}
