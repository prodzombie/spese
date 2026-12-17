import { expect, test } from "@playwright/test"

for (const width of [320, 360, 390]) {
  test(`four phone views at ${width}px`, async ({ page }, testInfo) => {
    await page.setViewportSize({ width, height: 740 })
    await page.goto("/")
    const nav = page.getByRole("navigation", { name: "Principale" })
    await expect(nav.getByRole("link")).toHaveCount(4)
    for (const [label, heading] of [["Oggi","Ritmo di spesa"],["Spese","Per categoria"],["Patrimonio","Conti"],["Movimenti","Filtri"]] as const) {
      const link = nav.getByRole("link", { name: label })
      const box = await link.boundingBox()
      expect(box!.height).toBeGreaterThanOrEqual(44)
      expect(box!.y).toBeGreaterThan(600)
      await link.tap()
      await expect(page.getByRole("heading", { name: label, exact: true })).toBeVisible()
      await expect(page.getByText(heading, { exact: true })).toBeVisible()
      await page.evaluate(async () => { await document.fonts.ready })
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width)
      if (label === "Oggi") {
        await expect(page.getByRole("link", { name: /Uscite/ })).toBeInViewport()
      }
      if (width === 390 || width === 320) {
        await page.screenshot({path: `../tmp/screenshots/${testInfo.project.name}-${width}-${label}.png`, scale: "css"})
      }
      await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight))
      await expect(nav).toBeInViewport()
    }
    await page.getByRole("button", { name: "Filtri" }).tap()
    await expect(page.getByRole("dialog")).toBeVisible()
    await expect(page.getByRole("button", { name: "Applica filtri" })).toBeInViewport()
  })
}
