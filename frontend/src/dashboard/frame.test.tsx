import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter } from "react-router"
import { expect, it, vi } from "vitest"

import { Frame } from "./frame"

const report = {
  meta: { today: "2026-03-15", asOf: "2026-02-28", fireflyUrl: "https://example.test", updatedAt: "2026-03-15T10:52:00Z", stale: true, excludedCurrencies: ["CHF"] },
  data: { message: "Saldo" },
}

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/?month=2026-02"]}>
    <Frame<{ message: string }> view="overview">{({ data }) => <p>{data.message}</p>}</Frame>
  </MemoryRouter></QueryClientProvider>)
}

it("keeps the month across pages, marks stale figures and refreshes the selected period", async () => {
  const mock = vi.spyOn(globalThis, "fetch").mockImplementation(() => Promise.resolve(Response.json(report)))
  mount()
  expect(await screen.findByText("Saldo")).toBeVisible()
  expect(screen.getByText(/Dati non aggiornati/)).toBeVisible()
  expect(screen.getByText(/CHF/)).toBeVisible()
  expect(screen.getByRole("link", { name: "Patrimonio" })).toHaveAttribute("href", "/patrimonio?month=2026-02")
  expect(screen.getByRole("link", { name: /Firefly III/ })).toHaveAttribute("href", "https://example.test")
  expect(screen.queryByText("Nuovo movimento")).toBeNull()
  await userEvent.click(screen.getByRole("button", { name: "Aggiorna dati" }))
  expect(mock.mock.calls.at(-1)?.[0]).toBe("/api/v1/dashboard/overview?month=2026-02&refresh=1")
  await userEvent.click(screen.getByRole("button", { name: "Mese precedente" }))
  await waitFor(() => expect(mock.mock.calls.at(-1)?.[0]).toBe("/api/v1/dashboard/overview?month=2026-01"))
})

it("hides previous figures on a failed refresh and recovers on retry", async () => {
  const mock = vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(Response.json(report))
    .mockResolvedValueOnce(Response.json({ message: "Firefly non disponibile" }, { status: 503 }))
    .mockResolvedValueOnce(Response.json(report))
  mount()
  expect(screen.getByLabelText("Caricamento dati")).toBeInTheDocument()
  await screen.findByText("Saldo")
  await userEvent.click(screen.getByRole("button", { name: "Aggiorna dati" }))
  expect(await screen.findByRole("alert")).toHaveTextContent("Firefly non disponibile")
  expect(screen.queryByText("Saldo")).toBeNull()
  await userEvent.click(screen.getByRole("button", { name: "Riprova" }))
  expect(await screen.findByText("Saldo")).toBeVisible()
  expect(mock).toHaveBeenCalledTimes(3)
})

it("lets readers clear rejected filters", async () => {
  vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(Response.json({ message: "Intervallo non valido" }, { status: 400 }))
  mount()
  expect(await screen.findByRole("alert")).toHaveTextContent("Intervallo non valido")
  expect(screen.getByRole("link", { name: /Azzera filtri/ })).toHaveAttribute("href", "/")
})
