import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter } from "react-router"
import { expect, it } from "vitest"

import { Margin } from "./margin"

it("reconciles forecast amounts with actual spending and exclusions for each month", async () => {
  const forecast = {
    marginCents: 66000, remainingCents: 84000, typicalCents: 593000, toDateCents: 10000,
    samples: [
      { month: "2026-09", toDateCents: 10000, remainingCents: 583000, excludedCents: 500000 },
      { month: "2026-10", toDateCents: 10000, remainingCents: 884000, excludedCents: 800000 },
      { month: "2026-11", toDateCents: 10000, remainingCents: 85000 },
    ],
  }
  render(<MemoryRouter><Margin forecast={forecast} savings={150000} asOf="2026-12-17" today="2026-12-17" /></MemoryRouter>)
  await userEvent.click(screen.getByRole("button", { name: /Come si calcola/ }))
  const september = screen.getByRole("link", { name: /settembre/i })
  expect(september).toHaveTextContent(/Totale 5\.830,00/)
  expect(september).toHaveTextContent(/Esclusi 5\.000,00/)
  expect(within(september).getByText(/^830,00/)).toBeVisible()
  expect(september).toHaveAttribute("href", "/movimenti?from=2026-09-18&to=2026-09-30&kind=withdrawal")
  expect(within(screen.getByRole("link", { name: /ottobre/i })).getByText(/^840,00/)).toBeVisible()
  expect(screen.getByRole("link", { name: /novembre/i })).not.toHaveTextContent(/Esclusi/)
  expect(screen.getByText(/stesso destinatario/)).toBeVisible()
})

it("explains the estimate and links to the historical transactions", async () => {
  const forecast = {
    marginCents: 64000, remainingCents: 38000, typicalCents: 165000, toDateCents: 110000,
    samples: [38000, 900000, 35000].map((remainingCents, i) => ({
      month: ["2026-09", "2026-10", "2026-11"][i]!, toDateCents: 110000, remainingCents,
    })),
  }
  const view = render(<MemoryRouter><Margin forecast={forecast} savings={102000} asOf="2026-12-17" today="2026-12-17" /></MemoryRouter>)
  expect(screen.getByText("Margine previsto a fine mese")).toBeVisible()
  expect(screen.getByText(/640,00/)).toBeVisible()
  await userEvent.click(screen.getByRole("button", { name: /Come si calcola/ }))
  expect(screen.getByText(/9.000,00/)).toBeVisible()
  expect(screen.getByRole("link", { name: /ottobre/i })).toHaveAttribute("href", "/movimenti?from=2026-10-18&to=2026-10-31&kind=withdrawal")
  view.rerender(<MemoryRouter><Margin forecast={null} savings={102000} asOf="2026-12-17" today="2026-12-17" /></MemoryRouter>)
  expect(screen.getByText(/tre mesi completi/)).toBeVisible()
  expect(screen.queryByText(/Margine previsto/)).toBeNull()
  view.rerender(<MemoryRouter><Margin forecast={forecast} savings={102000} asOf="2026-11-30" today="2026-12-17" /></MemoryRouter>)
  expect(screen.getByText("Risultato di fine mese")).toBeVisible()
  expect(screen.getByText(/1.020,00/)).toBeVisible()
})
