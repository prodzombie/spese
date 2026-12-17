import { useLayoutEffect } from "react"
import { Navigate, NavigationType, Route, Routes, useLocation, useNavigationType } from "react-router"

import { Frame } from "./dashboard/frame"
import { Overview, type OverviewData } from "./dashboard/overview"
import { Spending, type SpendingData } from "./dashboard/spending"
import { Transactions, type TransactionsData } from "./dashboard/transactions"
import { Wealth, type WealthData } from "./dashboard/wealth"

export function App() {
  const { pathname, search } = useLocation()
  const action = useNavigationType()
  useLayoutEffect(() => {
    if (action !== NavigationType.Pop) window.scrollTo(0, 0)
  }, [action, pathname, search])

  return (
    <Routes>
      <Route index element={
        <Frame<OverviewData> view="overview">{({ data, meta }) =>
          <Overview data={data} asOf={meta.asOf} today={meta.today} />
        }</Frame>
      } />
      <Route path="spese" element={
        <Frame<SpendingData> view="spending">{({ data }) => <Spending data={data} />}</Frame>
      } />
      <Route path="patrimonio" element={
        <Frame<WealthData> view="wealth">{({ data }) => <Wealth data={data} />}</Frame>
      } />
      <Route path="movimenti" element={
        <Frame<TransactionsData> view="transactions">{({ data, meta }) =>
          <Transactions data={data} asOf={meta.asOf} today={meta.today} fireflyUrl={meta.fireflyUrl} />
        }</Frame>
      } />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
