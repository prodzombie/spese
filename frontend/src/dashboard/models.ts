export interface Flow {
  month: string
  incomeCents: number
  expenseCents: number
  savingsCents: number
  rate: number | null
}

export interface Total {
  id: string
  name: string
  cents: number
  count: number
}

export interface Category extends Total {
  typicalCents: number | null
  history: (number | null)[]
}

export interface Account {
  id: string
  name: string
  cents: number
  liability: boolean
}

export interface Balance {
  netCents: number
  asOf: string
  assetsCents: number
  liabilitiesCents: number
  accounts: Account[]
}
