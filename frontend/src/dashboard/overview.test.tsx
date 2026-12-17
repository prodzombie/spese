import { render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { expect, it } from "vitest"

import { Overview } from "./overview"

it("drills into the matching month and highlights the biggest changes and missing categories", () => {
  const flow = { month: "2026-03", incomeCents: 50000, expenseCents: 20000, savingsCents: 30000, rate: 60 }
  const categories = [
    { id: "9", name: "Casa", count: 1, cents: 10000, typicalCents: 10000, history: [10000] },
    { id: "7", name: "Viaggi", count: 2, cents: 7000, typicalCents: 2000, history: [7000] },
    { id: "", name: "Senza categoria", count: 3, cents: 3000, typicalCents: 0, history: [3000] },
  ]
  const balances = [20000, 30000, 40000, 55000].map(netCents => ({ netCents, asOf: "2026-03-10", accounts: [], assetsCents: netCents, liabilitiesCents: 0 }))
  render(<MemoryRouter><Overview data={{ flow, categories, balances, daily: [], forecast: null }} asOf="2026-03-10" today="2026-03-10" /></MemoryRouter>)
  expect(screen.getByRole("link", { name: /Entrate/ })).toHaveAttribute("href", "/movimenti?month=2026-03&kind=deposit")
  expect(screen.getByRole("link", { name: /Viaggi/ })).toHaveTextContent("+50,00")
  expect(screen.getByRole("link", { name: /Viaggi/ })).toHaveAttribute("href", "/movimenti?month=2026-03&kind=withdrawal&category=7")
  expect(screen.getByRole("link", { name: /Senza categoria/ })).toHaveAttribute("href", "/movimenti?month=2026-03&kind=withdrawal&category=none")
  expect(screen.getByRole("link", { name: /Patrimonio netto/ })).toHaveTextContent("+350,00")
  expect(screen.getByText(/60%/)).toBeVisible()
})
