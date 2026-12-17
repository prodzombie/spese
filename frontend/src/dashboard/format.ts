import { formatCents } from "@/lib/format"

export function signed(value: number) {
  return (value > 0 ? "+" : "") + formatCents(value)
}

export function monthName(month: string, short = false) {
  const date = new Date(month.slice(0, 7) + "-01T12:00:00Z")
  const text = date.toLocaleDateString("it-IT", {
    timeZone: "UTC", month: short ? "short" : "long", year: short ? undefined : "numeric",
  })
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function axis(cents: number) {
  return (cents / 100).toLocaleString("it-IT", { maximumFractionDigits: 0 }) + " €"
}

export function through(month: string, day: number) {
  return `/movimenti?from=${month}-01&to=${month}-${String(day).padStart(2, "0")}&kind=withdrawal`
}

export function dateName(date: string) {
  return new Date(date + "T12:00:00Z").toLocaleDateString("it-IT", { day: "numeric", month: "short", timeZone: "UTC" })
}
