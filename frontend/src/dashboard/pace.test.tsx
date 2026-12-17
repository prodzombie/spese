import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter } from "react-router"
import { expect, it } from "vitest"

import { Pace } from "./pace"

it("traces cumulative figures to their date range without counting future days", async () => {
  const daily = [
    { day: 1, spentCents: 5000, typicalCents: 4000 },
    { day: 2, spentCents: 9000, typicalCents: 7000 },
    { day: 3, spentCents: null, typicalCents: 11500 },
  ]
  render(<MemoryRouter><Pace month="2026-03" daily={daily} /></MemoryRouter>)
  expect(screen.getByText(/20,00.*in più/)).toBeVisible()
  await userEvent.click(screen.getByText("Dati giornalieri"))
  expect(screen.getByRole("link", { name: /90,00/ })).toHaveAttribute("href", "/movimenti?from=2026-03-01&to=2026-03-02&kind=withdrawal")
  expect(screen.getByText(/115,00/)).toBeVisible()
  expect(screen.getAllByRole("link")).toHaveLength(2)
})
