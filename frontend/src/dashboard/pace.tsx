import { Link, useNavigate } from "react-router"
import { Area, CartesianGrid, ComposedChart, Line, ReferenceDot, XAxis, YAxis } from "recharts"

import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart"
import { formatCents } from "@/lib/format"

import { axis, monthName, through } from "./format"

export interface Point {
  day: number
  spentCents: number | null
  typicalCents: number | null
}

const config = {
  actual: { label: "Questo mese", color: "#117965" },
  typical: { label: "Spesa abituale", color: "#93897b" },
}

export function Pace({ month, daily }: { month: string; daily: Point[] }) {
  const navigate = useNavigate()
  const latest = daily.filter(p => p.spentCents !== null).at(-1)
  const difference = latest?.typicalCents == null ? null : (latest.spentCents ?? 0) - latest.typicalCents
  return (
    <section className="panel pace">
      <div className="panel-heading">
        <h2>Ritmo di spesa</h2>
        {difference !== null && <span className={difference > 0 ? "delta negative" : "delta positive"}>
          {difference === 0 ? "In linea" : formatCents(Math.abs(difference)) + (difference > 0 ? " in più" : " in meno")}
        </span>}
      </div>
      <p className="muted">{difference === null ? "Spese cumulative del mese" : "Rispetto allo stesso periodo dei tre mesi precedenti"}</p>
      <div className="legend">
        <span>{monthName(month)}</span>
        {difference !== null && <span className="dashed">Mediana</span>}
      </div>
      <ChartContainer className="plot" config={config}>
        <ComposedChart data={daily} margin={{ left: 0, right: 12, top: 10, bottom: 0 }}
          onClick={state => {
            const day = Number(state.activeLabel)
            if (day > 0 && day <= (latest?.day ?? 0)) void navigate(through(month, day))
          }}>
          <defs>
            <linearGradient id="spending-fill" x1="0" x2="0" y1="0" y2="1">
              <stop offset="0%" stopColor="#52b89b" stopOpacity={0.28} />
              <stop offset="100%" stopColor="#52b89b" stopOpacity={0.01} />
            </linearGradient>
          </defs>
          <CartesianGrid vertical={false} strokeDasharray="3 4" />
          <XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} ticks={[1, 5, 10, 15, 20, 25, daily.length]} />
          <YAxis tickFormatter={axis} width={66} tickLine={false} axisLine={false} tickCount={5} />
          <ChartTooltip content={<ChartTooltipContent formatter={formatCents} />} />
          <Line isAnimationActive={false} dataKey="typicalCents" name="Mediana" stroke="var(--color-typical)" strokeWidth={2} dot={false} strokeDasharray="5 5" />
          <Area isAnimationActive={false} name="Uscite" dataKey="spentCents" strokeWidth={3} stroke="var(--color-actual)" fill="url(#spending-fill)" />
          {latest?.spentCents != null && <ReferenceDot x={latest.day} y={latest.spentCents} r={5} stroke="white" strokeWidth={2} fill="var(--color-actual)" />}
        </ComposedChart>
      </ChartContainer>
      <details className="chart-data">
        <summary>Dati giornalieri</summary>
        <table>
          <thead><tr><th>Giorno</th><th>Uscite cumulate</th><th>Mediana</th></tr></thead>
          <tbody>{daily.map(p => (
            <tr key={p.day}>
              <th>{p.day}</th>
              <td>{p.spentCents === null ? "—" : <Link to={through(month, p.day)}>{formatCents(p.spentCents)}</Link>}</td>
              <td>{p.typicalCents === null ? "—" : formatCents(p.typicalCents)}</td>
            </tr>
          ))}</tbody>
        </table>
      </details>
    </section>
  )
}
