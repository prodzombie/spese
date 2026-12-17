import { useQuery } from "@tanstack/react-query"
import { ArrowUpRight, CalendarDays, ChartNoAxesCombined, ChevronLeft, ChevronRight, House, ListFilter, RefreshCw, Wallet } from "lucide-react"
import { type ReactNode, useRef } from "react"
import { Link, NavLink, useSearchParams } from "react-router"

import { Skeleton } from "@/components/ui/skeleton"
import { todayInRome } from "@/lib/format"

import { monthName } from "./format"

class InvalidFilters extends Error {}

interface Meta {
  asOf: string
  today: string
  updatedAt: string
  stale: boolean
  excludedCurrencies: string[] | null
  fireflyUrl: string
}

interface Report<T> { data: T; meta: Meta }

const views = {
  overview: { path: "/", label: "Oggi", icon: House },
  spending: { path: "/spese", label: "Spese", icon: Wallet },
  wealth: { path: "/patrimonio", label: "Patrimonio", icon: ChartNoAxesCombined },
  transactions: { path: "/movimenti", label: "Movimenti", icon: ListFilter },
}

function shift(month: string, delta: number) {
  const d = new Date(month + "-01T00:00:00Z")
  d.setUTCMonth(d.getUTCMonth() + delta)
  return d.toISOString().slice(0, 7)
}

function Navigation({ month, url }: { month: string; url?: string }) {
  return (
    <aside className="sidebar">
      <Link to="/" className="brand" aria-label="Spese, mese corrente">
        <svg viewBox="0 0 36 36" width="36" height="36" aria-hidden="true">
          <rect width="36" height="36" rx="12" fill="currentColor" />
          <path d="M8 24a16 16 0 0 1 16-16M14 26a12 12 0 0 1 12-12M20 27a7 7 0 0 1 7-7" fill="none" stroke="#dcf69c" strokeWidth="3.3" strokeLinecap="round" />
        </svg>
        Spese
      </Link>
      <nav aria-label="Principale">
        {Object.values(views).map(({ path, label, icon: Icon }) => (
          <NavLink key={path} to={path + "?month=" + month} end>
            <Icon size={20} aria-hidden="true" />{label}
          </NavLink>
        ))}
      </nav>
      {url ? <a className="source" href={url} target="_blank" rel="noreferrer">Firefly III <ArrowUpRight size={17} /></a> : null}
    </aside>
  )
}

interface Props<T> {
  view: keyof typeof views
  children: (report: Report<T>) => ReactNode
}

export function Frame<T>({ view, children }: Props<T>) {
  const [search, setSearch] = useSearchParams()
  const manual = useRef(false)
  const query = useQuery({
    queryKey: ["dashboard", view, search.toString()],
    queryFn: async ({ signal }) => {
      const params = new URLSearchParams(search)
      if (manual.current) params.set("refresh", "1")
      manual.current = false
      const response = await fetch(`/api/v1/dashboard/${view}?${params}`, { signal })
      if (response.status === 400) {
        const problem = await response.json() as { message: string }
        throw new InvalidFilters(problem.message)
      }
      if (!response.ok) throw new Error("Firefly non disponibile")
      return await response.json() as Report<T>
    },
    staleTime: 0,
    retry: false,
    refetchOnWindowFocus: true,
    refetchInterval: 60_000,
  })
  const meta = query.isError ? undefined : query.data?.meta
  const current = (meta?.today ?? todayInRome()).slice(0, 7)
  const month = meta?.asOf.slice(0, 7) ?? current
  function select(value: string) {
    const params = new URLSearchParams({ month: value })
    if (view === "wealth" && search.has("months")) params.set("months", search.get("months")!)
    setSearch(params)
  }
  function refresh() {
    manual.current = true
    void query.refetch()
  }
  return (
    <div className="workspace">
      <Navigation month={month} url={meta?.fireflyUrl} />
      <main id="contenuto" tabIndex={-1}>
        <header className="page-header">
          <h1>{views[view].label}</h1>
          {meta && !meta.fireflyUrl && <span className="demo-label">Demo</span>}
          <button type="button" className="refresh" aria-label="Aggiorna dati" onClick={refresh} disabled={query.isFetching}>
            <RefreshCw size={16} className={query.isFetching ? "motion-safe:animate-spin" : ""} />
            <span>{query.isFetching ? "Aggiornamento…" : meta ?
              "Aggiornato alle " + new Date(meta.updatedAt).toLocaleTimeString("it-IT", { hour: "2-digit", minute: "2-digit", timeZone: "Europe/Rome" })
              : "Aggiorna"}</span>
          </button>
          <div className="month-picker">
            <button type="button" aria-label="Mese precedente" onClick={() => select(shift(month, -1))}><ChevronLeft /></button>
            <label>
              <CalendarDays size={16} />{monthName(month)}
              <select aria-label="Mese" value={month} onChange={event => select(event.target.value)}>
                {Array.from(new Set([month, ...Array.from({ length: 24 }, (_, i) => shift(current, -i))])).sort().reverse().map(key => (
                  <option value={key} key={key}>{monthName(key)}</option>
                ))}
              </select>
            </label>
            <button type="button" disabled={month >= current} aria-label="Mese successivo" onClick={() => select(shift(month, 1))}><ChevronRight /></button>
          </div>
        </header>
        {meta?.stale && <p className="notice" role="status">Dati non aggiornati. È visibile l’ultima lettura disponibile.</p>}
        {meta?.excludedCurrencies?.length ? <p className="notice">Sono esclusi dai totali in euro i dati in {meta.excludedCurrencies.join(", ")}.</p> : null}
        {query.isPending ? (
          <div className="space-y-5" aria-label="Caricamento dati" role="status">
            <Skeleton className="h-52" /><Skeleton className="h-80" />
          </div>
        ) : query.error instanceof InvalidFilters ? (
          <section className="panel error" role="alert">
            <h2>{query.error.message}</h2>
            <Link className="action" to={views[view].path}>Azzera filtri</Link>
          </section>
        ) : query.isError ? (
          <section className="panel error" role="alert">
            <h2>Firefly non disponibile</h2>
            <p>Non ci sono dati aggiornati da mostrare.</p>
            <button type="button" className="action" onClick={refresh}>Riprova</button>
          </section>
        ) : children(query.data)}
      </main>
    </div>
  )
}
