import { expect, it } from "vitest"

import { formatCents, monthBounds } from "./format"

it("formats cents using the Italian locale", () => {
  expect(formatCents(123456)).toBe("1.234,56 €")
})

it("builds explicit ISO month boundaries", () => {
  expect(monthBounds("2024-02")).toEqual({ from: "2024-02-01", to: "2024-02-29" })
  expect(monthBounds("2026-02")).toEqual({ from: "2026-02-01", to: "2026-02-28" })
})
