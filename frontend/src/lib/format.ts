const integerFormatter = new Intl.NumberFormat("it-IT", {
  maximumFractionDigits: 0,
  useGrouping: true,
})

export function formatCents(cents: number): string {
  if (!Number.isSafeInteger(cents)) throw new Error("Importo non valido")
  const sign = cents < 0 ? "-" : ""
  const absolute = Math.abs(cents)
  const euros = Math.floor(absolute / 100)
  const decimals = String(absolute % 100).padStart(2, "0")
  return `${sign}${integerFormatter.format(euros)},${decimals}\u00a0€`
}

export function monthBounds(month: string): { from: string; to: string } {
  if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(month)) throw new Error("Mese non valido")
  const [year, monthNumber] = month.split("-").map(Number)
  if (year === undefined || monthNumber === undefined) throw new Error("Mese non valido")
  const lastDay = new Date(Date.UTC(year, monthNumber, 0)).getUTCDate()
  return { from: `${month}-01`, to: `${month}-${String(lastDay).padStart(2, "0")}` }
}

export function todayInRome(now = new Date()): string {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Europe/Rome",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(now)
  const get = (type: Intl.DateTimeFormatPartTypes) => parts.find((part) => part.type === type)?.value ?? ""
  return `${get("year")}-${get("month")}-${get("day")}`
}
