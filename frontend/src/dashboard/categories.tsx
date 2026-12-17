import { Bus, CupSoda, HeartPulse, House, Lightbulb, PackageOpen, Popcorn, ShoppingBag, ShoppingCart, Tag } from "lucide-react"

import { signed } from "./format"
import type { Category } from "./models"

export function categoryLink(month: string, id: string) {
  return `/movimenti?month=${month}&kind=withdrawal&category=${encodeURIComponent(id || "none")}`
}

export function change(c: Category) {
  return c.cents - (c.typicalCents ?? 0)
}

export function Delta({ value }: { value: number }) {
  return <span className={value === 0 ? "muted" : value > 0 ? "negative" : "positive"}>{signed(value)}</span>
}

const symbols = [
  [/aliment|supermercat|spesa/i, ShoppingCart, "mint"],
  [/casa|affitto/i, House, "sand"],
  [/ristor|bar |cena/i, CupSoda, "peach"],
  [/trasport|auto|viagg/i, Bus, "blue"],
  [/tempo libero|svago/i, Popcorn, "lilac"],
  [/shopping|abbigliamento/i, ShoppingBag, "peach"],
  [/salute|medic/i, HeartPulse, "blue"],
  [/utenze|bollett/i, Lightbulb, "sand"],
  [/senza categoria/i, PackageOpen, "sand"],
] as const

export function CategoryIcon({ name }: { name: string }) {
  const match = symbols.find(([pattern]) => pattern.test(name))
  const Icon = match?.[1] ?? Tag
  return <span className={"symbol " + (match?.[2] ?? "mint")}><Icon size={18} aria-hidden="true" /></span>
}
