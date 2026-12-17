import { ChevronRight, CreditCard, Landmark } from "lucide-react"
import { Link } from "react-router"
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart"
import { formatCents } from "@/lib/format"

import { axis, monthName, signed } from "./format"
import type { Balance, Flow } from "./models"

export interface WealthData {
  flows: Flow[]
  balances: (Balance | null)[]
}

function Difference({ value }: { value: number }) {
  return <span className={value >= 0 ? "positive" : "negative"}>{signed(value)}</span>
}

function Balances({ data }: { data: WealthData }) {
  const opening = data.balances[0]
  const current = data.balances.at(-1)
  if (!current) return <p className="panel empty">Nessun saldo in euro disponibile per questo mese.</p>
  const series = data.balances.map(b => ({
    month: b ? monthName(b.asOf, true) : "",
    net: b?.netCents ?? null,
  }))
  return (
    <div className="insights-grid">
      <section className="panel worth">
        <h2>Patrimonio netto</h2>
        <strong className="hero-value">{formatCents(current.netCents)}</strong>
        <p className="muted">{opening
          ? <><Difference value={current.netCents - opening.netCents} /> in {data.flows.length} mesi</>
          : "Saldo iniziale non disponibile"}</p>
        <ChartContainer className="plot" config={{ net: { label: "Patrimonio", color: "#117965" } }}>
          <AreaChart data={series} margin={{ top: 16, right: 12, bottom: 0 }}>
            <defs>
              <linearGradient id="wealth-fill" x1="0" x2="0" y1="0" y2="1">
                <stop offset="0%" stopColor="#52b89b" stopOpacity={0.28} />
                <stop offset="100%" stopColor="#52b89b" stopOpacity={0.01} />
              </linearGradient>
            </defs>
            <CartesianGrid vertical={false} strokeDasharray="3 4" />
            <YAxis domain={["auto","auto"]} width={72} tickLine={false} axisLine={false} tickFormatter={axis} />
            <XAxis dataKey="month" axisLine={false} tickLine={false} tickMargin={8} interval="preserveStartEnd" />
            <ChartTooltip content={<ChartTooltipContent formatter={formatCents} />} />
            <Area type="linear" dataKey="net" name="Patrimonio" stroke="var(--color-net)" strokeWidth={3} fill="url(#wealth-fill)" dot={{ r: 3 }} isAnimationActive={false} />
          </AreaChart>
        </ChartContainer>
        <div className="pair amounts">
          <div>Attività<strong>{formatCents(current.assetsCents)}</strong></div>
          <div>Passività<strong>{formatCents(current.liabilitiesCents)}</strong></div>
        </div>
      </section>
      <section className="panel accounts">
        <h2>Conti</h2>
        <p className="muted">Saldo e variazione nel periodo</p>
        <div className="row-group">
          {current.accounts.map(account => {
            const start = opening?.accounts.find(a => a.id === account.id)
            const Icon = account.liability ? CreditCard : Landmark
            return (
              <Link className="list-row" key={account.id} to={`/movimenti?from=${data.flows[0]!.month}-01&to=${current.asOf}&account=${encodeURIComponent(account.id)}`}>
                <i className={account.liability ? "symbol peach" : "symbol mint"}><Icon size={18}/></i>
                <span>{account.name}</span>
                <strong>{formatCents(account.cents)}<small>{start ? <Difference value={account.cents - start.cents} /> : "—"}</small></strong>
                <ChevronRight size={16} />
              </Link>
            )
          })}
        </div>
      </section>
    </div>
  )
}

export function Wealth({ data }: { data: WealthData }) {
  const { month } = data.flows.at(-1)!
  return (
    <div className="stack">
      <div className="segment periods" aria-label="Periodo">
        {[3, 6, 12].map(n => (
          <Link key={n} aria-current={data.flows.length === n ? "true" : undefined} to={`/patrimonio?month=${month}&months=${n}`}>{n} mesi</Link>
        ))}
      </div>
      <Balances data={data} />
      <section className="panel">
        <h2>Risparmio mensile</h2>
        <p className="muted">Entrate e uscite, esclusi i giroconti</p>
        <div className="row-group">
          {data.flows.map((flow, i) => {
            const balance = data.balances[i + 1]
            return (
              <Link className="monthly-flow" key={flow.month} to={`/movimenti?month=${flow.month}&kind=cashflow`}>
                <strong>{monthName(flow.month)}</strong>
                <strong><Difference value={flow.savingsCents} />{flow.rate !== null && <small>{flow.rate.toLocaleString("it-IT", { maximumFractionDigits: 1 })}%</small>}</strong>
                <span>Entrate <b>{formatCents(flow.incomeCents)}</b></span>
                <span>Uscite <b>{formatCents(flow.expenseCents)}</b></span>
                <span>Patrimonio <b>{balance ? formatCents(balance.netCents) : "—"}</b></span>
              </Link>
            )
          }).reverse()}
        </div>
      </section>
    </div>
  )
}
