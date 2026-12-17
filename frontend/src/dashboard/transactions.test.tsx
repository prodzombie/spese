import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter, useLocation } from "react-router"
import { expect, it } from "vitest"

import { Transactions, type TransactionsData } from "./transactions"

const data: TransactionsData = {
  accounts: { a: "Conto" }, categories: { "8": "Ristoranti" }, merchants: { b: "Bar" },
  flow: { month: "2026-03", incomeCents: 0, expenseCents: 5000, savingsCents: -5000, rate: null },
  rows: [{ id: "11", date: "2026-03-16", description: "Pranzo", categoryId: "8", groupId: "33", source: "Conto", destination: "Bar", cents: 1000, kind: "withdrawal" }],
  page: 1, pages: 2, total: 31,
}

function Location() {
  return <output>{useLocation().search}</output>
}

it("opens a journal, then applies filters via a bottom sheet without losing the period", async () => {
  render(<MemoryRouter initialEntries={["/movimenti?month=2026-03&kind=withdrawal"]}>
    <Transactions data={data} asOf="2026-03-17" today="2026-03-17" fireflyUrl="https://money.example/firefly" />
    <Location />
  </MemoryRouter>)
  expect(screen.getByText(/50,00/)).toBeVisible()
  expect(screen.getByRole("link", { name: /Successiva/ })).toHaveAttribute("href", "/movimenti?month=2026-03&kind=withdrawal&page=2")
  await userEvent.click(screen.getByRole("button", { name: /Pranzo/ }))
  const dialog = within(screen.getByRole("dialog"))
  expect(dialog.getByRole("link", { name: /Apri in Firefly/ })).toHaveAttribute("href", "https://money.example/firefly/transactions/show/33")
  await userEvent.click(dialog.getByRole("button", { name: "Chiudi" }))
  await userEvent.click(screen.getByRole("button", { name: /Filtri/ }))
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Categoria" }), "8")
  await userEvent.click(screen.getByRole("button", { name: "Applica filtri" }))
  expect(screen.queryByRole("dialog")).toBeNull()
  expect(screen.getByRole("status")).toHaveTextContent("category=8")
  expect(screen.getByRole("status")).toHaveTextContent("kind=withdrawal")
  expect(screen.getByRole("status")).toHaveTextContent("from=2026-03-01")
  await userEvent.type(screen.getByRole("searchbox"), "pranzo{Enter}")
  expect(screen.getByRole("status")).toHaveTextContent("q=pranzo")
  expect(screen.getByRole("status")).toHaveTextContent("category=8")
})

it("clears only the date range and pagination", async () => {
  render(<MemoryRouter initialEntries={["/movimenti?from=2026-02-01&to=2026-03-17&account=a&q=bar&page=2"]}>
    <Transactions data={data} asOf="2026-03-17" today="2026-03-17" fireflyUrl="" />
    <Location />
  </MemoryRouter>)
  await userEvent.click(screen.getByRole("button", { name: /2026-02-01/ }))
  expect(screen.getByRole("status")).toHaveTextContent("?account=a&q=bar&month=2026-03")
})
