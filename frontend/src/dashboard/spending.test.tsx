import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter } from "react-router"
import { expect, it } from "vitest"

import { Spending } from "./spending"

it("sorts by absolute change and keeps a category's history and merchants explorable", async () => {
  const data = {
    flows: ["2026-02", "2026-03"].map(month => ({ month, incomeCents: 50000, expenseCents: 13000, savingsCents: 37000, rate: 74 })),
    daily: [], forecast: null,
    categories: [
      { id: "1", name: "Casa", count: 1, cents: 10000, typicalCents: 9000, history: [9000, 10000] },
      { id: "3", name: "Viaggi", count: 2, cents: 3000, typicalCents: 5000, history: [5000, 3000] },
    ],
    merchants: [{ id: "8", name: "Trenitalia", cents: 3000, count: 2 }],
    largest: [{ id: "56", description: "Frecciarossa", destination: "Trenitalia", date: "2026-03-10", cents: 2000 }],
  }
  render(<MemoryRouter><Spending data={data} /></MemoryRouter>)
  const names = () => screen.getAllByRole("link", { name: /Casa|Viaggi/ })
  expect(names()[0]).toHaveTextContent("Casa")
  await userEvent.click(screen.getByRole("button", { name: "Variazione" }))
  expect(names()[0]).toHaveTextContent("Viaggi")
  await userEvent.click(screen.getByText("Storico di Viaggi"))
  expect(screen.getByRole("link", { name: /Febbraio 2026/ })).toHaveAttribute("href", "/movimenti?month=2026-02&kind=withdrawal&category=3")
  await userEvent.click(screen.getByRole("button", { name: "Chiudi" }))
  expect(screen.getByRole("link", { name: /2 movimenti/ })).toHaveAttribute("href", "/movimenti?month=2026-03&kind=withdrawal&merchant=8")
  expect(screen.getByRole("link", { name: /Frecciarossa/ })).toHaveAttribute("href", "/movimenti?month=2026-03&journal=56")
})
