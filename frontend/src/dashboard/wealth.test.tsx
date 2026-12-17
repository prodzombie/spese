import { render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { expect, it } from "vitest"

import { Wealth } from "./wealth"

it("compares the period to opening balances and links to the matching account and flows", () => {
  const flows = ["2026-01","2026-02","2026-03"].map(month => ({
    month, incomeCents: 50000, expenseCents: 20000, savingsCents: 30000, rate: 60,
  }))
  const balances = ["2025-12-31","2026-01-31","2026-02-28","2026-03-16"].map((asOf,i) => ({
    asOf, netCents: 50000 + i * 30000, assetsCents: 60000 + i * 30000, liabilitiesCents: -10000,
    accounts: [{ id: "1", name: "Banca", cents: 60000 + i * 30000, liability: false }, { id: "2", name: "Carta", cents: -10000, liability: true }],
  }))
  render(<MemoryRouter><Wealth data={{ flows, balances }} /></MemoryRouter>)
  expect(screen.getByRole("link", { name: "6 mesi" })).toHaveAttribute("href", "/patrimonio?month=2026-03&months=6")
  expect(screen.getAllByText("1.400,00 €")[0]).toBeVisible()
  const bank = screen.getByRole("link", { name: /Banca/ })
  expect(bank).toHaveTextContent("+900,00")
  expect(bank).toHaveAttribute("href", "/movimenti?from=2026-01-01&to=2026-03-16&account=1")
  expect(screen.getByRole("link", { name: /Gennaio 2026/ })).toHaveAttribute("href", "/movimenti?month=2026-01&kind=cashflow")
})
