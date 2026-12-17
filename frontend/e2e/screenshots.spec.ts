import { expect, test } from "@playwright/test"

test("capture the four desktop views", async ({ page }) => {
  await page.goto("/")
  const menu = page.getByRole("navigation", { name: "Principale" })
  for (const [label, heading] of [["Oggi","Ritmo di spesa"],["Spese","Per categoria"],["Patrimonio","Conti"],["Movimenti","Filtri"]] as const) {
    await menu.getByRole("link", { name: label }).click()
    await expect(page.getByText(heading, { exact: true })).toBeVisible()
    await page.evaluate(async () => { await document.fonts.ready })
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(1440)
    await page.screenshot({path: "../tmp/screenshots/desktop-" + label + ".png", fullPage: true})
  }
})
