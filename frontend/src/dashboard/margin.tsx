import { ArrowUpRight, CircleHelp } from "lucide-react"
import { Link } from "react-router"

import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet"
import { formatCents, monthBounds } from "@/lib/format"

import { monthName, signed } from "./format"

export interface Estimate {
  marginCents: number
  remainingCents: number
  typicalCents: number
  toDateCents: number
  samples: { month: string; toDateCents: number; remainingCents: number; excludedCents?: number }[]
}

interface Props {
  forecast: Estimate | null
  savings: number
  asOf: string
  today: string
}

export function Margin({ forecast, savings, asOf, today }: Props) {
  const closed = asOf < today || asOf === monthBounds(asOf.slice(0, 7)).to
  const day = Number(asOf.slice(8))
  const estimate = !closed && forecast
  return (
    <section className="margin-card">
      <svg className="contours" aria-hidden="true" viewBox="0 0 220 220" fill="none">
        {Array.from({ length: 20 }, (_, i) =>
          <path key={i} d={`M${-35 + i * 7},235 C${220 + i * 2},115 ${60 + i * 7},65 245,${-40 + i * 7}`} />
        )}
      </svg>
      <h2>{closed ? "Risultato di fine mese" : estimate ? "Margine previsto a fine mese" : "Risparmio finora"}</h2>
      <strong className="hero-value">{signed(estimate ? estimate.marginCents : savings)}</strong>
      {estimate ? <>
        <p>Spese residue stimate <b>{formatCents(estimate.remainingCents)}</b></p>
        <Sheet>
          <SheetTrigger className="explain"><CircleHelp size={15} /> Come si calcola</SheetTrigger>
          <SheetContent side="bottom" className="mobile-sheet">
            <SheetHeader>
              <SheetTitle>Stima di fine mese</SheetTitle>
              <SheetDescription>Dal risparmio di oggi sottraiamo le spese previste da domani. Contiamo solo le entrate già ricevute.</SheetDescription>
            </SheetHeader>
            <div className="space-y-5 p-5">
              <dl className="figures">
                <div><dt>Risparmio finora</dt><dd>{signed(savings)}</dd></div>
                <div><dt>Spese residue</dt><dd>−{formatCents(estimate.remainingCents)}</dd></div>
                <div><dt>Margine previsto</dt><dd>{signed(estimate.marginCents)}</dd></div>
              </dl>
              <div>
                <h3>Spese considerate dopo il {day}</h3>
                <p className="muted">Usiamo la mediana, cioè il valore centrale dei tre importi. Escludiamo le spese insolitamente alte, salvo pagamenti simili allo stesso destinatario in mesi diversi.</p>
              </div>
              <div className="divide-y">
                {estimate.samples.map(s => {
                  const from = s.month + "-" + String(day + 1).padStart(2, "0")
                  const to = monthBounds(s.month).to
                  const excluded = s.excludedCents ?? 0
                  const label = <>
                    <span>
                      {monthName(s.month)}
                      {excluded > 0 && <small>Totale {formatCents(s.remainingCents)}<br />Esclusi {formatCents(excluded)}</small>}
                    </span>
                    <strong>{formatCents(s.remainingCents - excluded)}</strong>
                  </>
                  return from <= to
                    ? <Link className="list-row" key={s.month} to={`/movimenti?from=${from}&to=${to}&kind=withdrawal`}>{label}<ArrowUpRight size={16} /></Link>
                    : <div className="list-row" key={s.month}>{label}</div>
                })}
              </div>
              <p className="muted">Tocca un mese per vedere tutte le uscite. La stima può tralasciare spese poco frequenti, come una bolletta trimestrale.</p>
            </div>
          </SheetContent>
        </Sheet>
      </> : <p>{closed ? "Entrate meno uscite del mese." : "Per la stima servono tre mesi completi di storico."}</p>}
    </section>
  )
}
